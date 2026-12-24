package provider

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	qstypes "github.com/aws/aws-sdk-go-v2/service/quicksight/types"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestQuicksightLimitsProfileResource_Schema(t *testing.T) {
	res := NewQuicksightLimitsProfileResource()

	req := resource.SchemaRequest{}
	resp := &resource.SchemaResponse{}
	res.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Errorf("Schema validation failed: %v", resp.Diagnostics.Errors())
	}

	requiredAttrs := []string{"profile_name"}
	for _, attr := range requiredAttrs {
		a, exists := resp.Schema.Attributes[attr]
		if !exists {
			t.Errorf("Required attribute %s missing from schema", attr)
			continue
		}
		if !a.IsRequired() {
			t.Errorf("Attribute %s should be required", attr)
		}
	}

	computedAttrs := []string{"profile_id", "arn", "aws_account_id"}
	for _, attr := range computedAttrs {
		a, exists := resp.Schema.Attributes[attr]
		if !exists {
			t.Errorf("Computed attribute %s missing from schema", attr)
			continue
		}
		if stringAttr, ok := a.(rschema.StringAttribute); ok {
			if !stringAttr.IsComputed() {
				t.Errorf("Attribute %s should be computed", attr)
			}
		}
	}

	if _, exists := resp.Schema.Blocks["resource_limit"]; !exists {
		t.Error("Block resource_limit missing from schema")
	}
}

func TestQuicksightLimitsProfileResource_Metadata(t *testing.T) {
	res := NewQuicksightLimitsProfileResource()

	req := resource.MetadataRequest{ProviderTypeName: "specifai"}
	resp := &resource.MetadataResponse{}
	res.Metadata(context.Background(), req, resp)

	expected := "specifai_quicksight_limits_profile"
	if resp.TypeName != expected {
		t.Errorf("TypeName = %s, expected %s", resp.TypeName, expected)
	}
}

func TestQuicksightLimitsProfileAssignmentResource_Schema(t *testing.T) {
	res := NewQuicksightLimitsProfileAssignmentResource()

	req := resource.SchemaRequest{}
	resp := &resource.SchemaResponse{}
	res.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Errorf("Schema validation failed: %v", resp.Diagnostics.Errors())
	}

	requiredAttrs := []string{"profile_arn", "principal_arn"}
	for _, attr := range requiredAttrs {
		if _, exists := resp.Schema.Attributes[attr]; !exists {
			t.Errorf("Required attribute %s missing from schema", attr)
		}
	}
}

func TestQuicksightLimitsProfileAssignmentResource_Metadata(t *testing.T) {
	res := NewQuicksightLimitsProfileAssignmentResource()

	req := resource.MetadataRequest{ProviderTypeName: "specifai"}
	resp := &resource.MetadataResponse{}
	res.Metadata(context.Background(), req, resp)

	expected := "specifai_quicksight_limits_profile_assignment"
	if resp.TypeName != expected {
		t.Errorf("TypeName = %s, expected %s", resp.TypeName, expected)
	}
}

func TestQuicksightLimitsProfileDataSource_Schema(t *testing.T) {
	ds := NewQuicksightLimitsProfileDataSource()

	req := datasource.SchemaRequest{}
	resp := &datasource.SchemaResponse{}
	ds.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Errorf("Schema validation failed: %v", resp.Diagnostics.Errors())
	}

	if _, exists := resp.Schema.Attributes["profile_id"]; !exists {
		t.Error("Required attribute profile_id missing from schema")
	}

	computedAttrs := []string{"profile_name", "description", "arn", "aws_account_id"}
	for _, attr := range computedAttrs {
		if _, exists := resp.Schema.Attributes[attr]; !exists {
			t.Errorf("Computed attribute %s missing from schema", attr)
		}
	}

	if _, exists := resp.Schema.Blocks["resource_limit"]; !exists {
		t.Error("Block resource_limit missing from schema")
	}
}

func TestQuicksightLimitsProfileDataSource_Metadata(t *testing.T) {
	ds := NewQuicksightLimitsProfileDataSource()

	req := datasource.MetadataRequest{ProviderTypeName: "specifai"}
	resp := &datasource.MetadataResponse{}
	ds.Metadata(context.Background(), req, resp)

	expected := "specifai_quicksight_limits_profile"
	if resp.TypeName != expected {
		t.Errorf("TypeName = %s, expected %s", resp.TypeName, expected)
	}
}

func TestFromSDKResourceLimits_SortedByResourceType(t *testing.T) {
	input := map[string]qstypes.ProfileLimitValue{
		"INDEX_STORAGE": {MaxValue: aws.Int64(10), Unit: qstypes.LimitUnitGb},
		"AGENT_HOURS":   {MaxValue: aws.Int64(2), Unit: qstypes.LimitUnitHours},
	}

	result := fromSDKResourceLimits(input)

	if len(result) != 2 {
		t.Fatalf("expected 2 limits, got %d", len(result))
	}
	if result[0].ResourceType.ValueString() != "AGENT_HOURS" {
		t.Errorf("expected first entry to be AGENT_HOURS, got %s", result[0].ResourceType.ValueString())
	}
	if result[1].ResourceType.ValueString() != "INDEX_STORAGE" {
		t.Errorf("expected second entry to be INDEX_STORAGE, got %s", result[1].ResourceType.ValueString())
	}
	if result[0].MaxValue.ValueInt64() != 2 {
		t.Errorf("expected AGENT_HOURS max_value 2, got %d", result[0].MaxValue.ValueInt64())
	}
	if result[1].MaxValue.ValueInt64() != 10 {
		t.Errorf("expected INDEX_STORAGE max_value 10, got %d", result[1].MaxValue.ValueInt64())
	}
}

func TestFromSDKResourceLimits_StableOnRepeatedCalls(t *testing.T) {
	input := map[string]qstypes.ProfileLimitValue{
		"INDEX_STORAGE": {MaxValue: aws.Int64(10), Unit: qstypes.LimitUnitGb},
		"AGENT_HOURS":   {MaxValue: aws.Int64(2), Unit: qstypes.LimitUnitHours},
	}

	first := fromSDKResourceLimits(input)
	second := fromSDKResourceLimits(input)

	for i := range first {
		if first[i].ResourceType != second[i].ResourceType {
			t.Errorf("ordering not stable between calls at index %d: %s vs %s",
				i, first[i].ResourceType.ValueString(), second[i].ResourceType.ValueString())
		}
	}
}

func TestToSDKResourceLimits(t *testing.T) {
	input := []resourceLimitModel{
		{ResourceType: types.StringValue("AGENT_HOURS"), MaxValue: types.Int64Value(2), Unit: types.StringValue("HOURS")},
		{ResourceType: types.StringValue("INDEX_STORAGE"), MaxValue: types.Int64Value(10), Unit: types.StringValue("GB")},
	}

	result := toSDKResourceLimits(input)

	if len(result) != 2 {
		t.Fatalf("expected 2 limits, got %d", len(result))
	}

	agent, ok := result["AGENT_HOURS"]
	if !ok {
		t.Fatal("expected AGENT_HOURS key in result")
	}
	if *agent.MaxValue != 2 {
		t.Errorf("expected AGENT_HOURS max_value 2, got %d", *agent.MaxValue)
	}
	if agent.Unit != qstypes.LimitUnitHours {
		t.Errorf("expected AGENT_HOURS unit HOURS, got %s", agent.Unit)
	}

	storage, ok := result["INDEX_STORAGE"]
	if !ok {
		t.Fatal("expected INDEX_STORAGE key in result")
	}
	if *storage.MaxValue != 10 {
		t.Errorf("expected INDEX_STORAGE max_value 10, got %d", *storage.MaxValue)
	}
	if storage.Unit != qstypes.LimitUnitGb {
		t.Errorf("expected INDEX_STORAGE unit GB, got %s", storage.Unit)
	}
}

func TestApplyProfileToModel_WithDescription(t *testing.T) {
	profile := &qstypes.LimitsProfile{
		ProfileId:   aws.String("lp-abc123"),
		Arn:         aws.String("arn:aws:quicksight:eu-west-1:123456789012:limits-profile/lp-abc123"),
		ProfileName: aws.String("test-profile"),
		Description: aws.String("a description"),
		ResourceLimits: map[string]qstypes.ProfileLimitValue{
			"AGENT_HOURS": {MaxValue: aws.Int64(2), Unit: qstypes.LimitUnitHours},
		},
	}

	var state quicksightLimitsProfileResourceModel
	applyProfileToModel(profile, "123456789012", &state)

	if state.ProfileId.ValueString() != "lp-abc123" {
		t.Errorf("expected profile_id lp-abc123, got %s", state.ProfileId.ValueString())
	}
	if state.ProfileName.ValueString() != "test-profile" {
		t.Errorf("expected profile_name test-profile, got %s", state.ProfileName.ValueString())
	}
	if state.Description.ValueString() != "a description" {
		t.Errorf("expected description 'a description', got %s", state.Description.ValueString())
	}
	if state.AwsAccountId.ValueString() != "123456789012" {
		t.Errorf("expected aws_account_id 123456789012, got %s", state.AwsAccountId.ValueString())
	}
	if len(state.ResourceLimits) != 1 {
		t.Errorf("expected 1 resource limit, got %d", len(state.ResourceLimits))
	}
}

func TestApplyProfileToModel_NilDescription(t *testing.T) {
	profile := &qstypes.LimitsProfile{
		ProfileId:      aws.String("lp-abc123"),
		Arn:            aws.String("arn:aws:quicksight:eu-west-1:123456789012:limits-profile/lp-abc123"),
		ProfileName:    aws.String("test-profile"),
		Description:    nil,
		ResourceLimits: map[string]qstypes.ProfileLimitValue{},
	}

	var state quicksightLimitsProfileResourceModel
	applyProfileToModel(profile, "123456789012", &state)

	if !state.Description.IsNull() {
		t.Errorf("expected description to be null when API returns nil, got %s", state.Description.ValueString())
	}
}
