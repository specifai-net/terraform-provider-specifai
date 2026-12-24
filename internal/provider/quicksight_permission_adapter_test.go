package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// buildPermissionState builds a tfsdk.State by using the adapter's own toState,
// which is the canonical way these resources write state.
func buildPermissionState(t *testing.T, adapter permissionAdapter, res resource.Resource, idValue, principal string, actions []string) tfsdk.State {
	t.Helper()
	ctx := context.Background()

	schemaResp := &resource.SchemaResponse{}
	res.Schema(ctx, resource.SchemaRequest{}, schemaResp)

	actionsSet, diags := types.SetValueFrom(ctx, types.StringType, actions)
	if diags.HasError() {
		t.Fatalf("failed to build actions set: %v", diags.Errors())
	}

	pm := permissionModel{
		ResourceId:   idValue,
		AwsAccountId: types.StringNull(),
		Principal:    types.StringValue(principal),
		Actions:      actionsSet,
	}

	state := tfsdk.State{Schema: schemaResp.Schema}
	diags = adapter.toState(ctx, pm, &state)
	if diags.HasError() {
		t.Fatalf("toState failed: %v", diags.Errors())
	}
	return state
}

func buildPermissionPlan(t *testing.T, adapter permissionAdapter, res resource.Resource, idValue, principal string, actions []string) tfsdk.Plan {
	t.Helper()
	state := buildPermissionState(t, adapter, res, idValue, principal, actions)
	return tfsdk.Plan(state)
}

// --- agent adapter ---

func TestAgentPermissionAdapter_FromState(t *testing.T) {
	ctx := context.Background()
	adapter := agentPermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightAgentPermissionResource(), "agent-123", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	m, diags := adapter.fromState(ctx, state)
	if diags.HasError() {
		t.Fatalf("fromState: %v", diags.Errors())
	}
	if m.ResourceId != "agent-123" {
		t.Errorf("expected ResourceId 'agent-123', got '%s'", m.ResourceId)
	}
	if m.Principal.ValueString() != "arn:aws:qs:::user/test" {
		t.Errorf("expected principal 'arn:aws:qs:::user/test', got '%s'", m.Principal.ValueString())
	}
}

func TestAgentPermissionAdapter_FromPlan(t *testing.T) {
	ctx := context.Background()
	adapter := agentPermissionAdapter()
	plan := buildPermissionPlan(t, adapter, NewQuicksightAgentPermissionResource(), "agent-456", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	m, diags := adapter.fromPlan(ctx, plan)
	if diags.HasError() {
		t.Fatalf("fromPlan: %v", diags.Errors())
	}
	if m.ResourceId != "agent-456" {
		t.Errorf("expected ResourceId 'agent-456', got '%s'", m.ResourceId)
	}
}

func TestAgentPermissionAdapter_RoundTrip(t *testing.T) {
	ctx := context.Background()
	adapter := agentPermissionAdapter()
	original := buildPermissionState(t, adapter, NewQuicksightAgentPermissionResource(), "agent-789", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	m, diags := adapter.fromState(ctx, original)
	if diags.HasError() {
		t.Fatalf("fromState: %v", diags.Errors())
	}

	out := tfsdk.State{Schema: original.Schema}
	diags = adapter.toState(ctx, m, &out)
	if diags.HasError() {
		t.Fatalf("toState: %v", diags.Errors())
	}

	var result quicksightAgentPermissionResourceModel
	if diags = out.Get(ctx, &result); diags.HasError() {
		t.Fatalf("Get: %v", diags.Errors())
	}
	if result.AgentId.ValueString() != "agent-789" {
		t.Errorf("expected agent_id 'agent-789', got '%s'", result.AgentId.ValueString())
	}
}

// --- topic adapter ---

func TestTopicPermissionAdapter_FromState_UsesTopicId(t *testing.T) {
	ctx := context.Background()
	adapter := topicPermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightTopicPermissionResource(), "topic-abc", "arn:aws:qs:::user/test", []string{"quicksight:DescribeTopic"})

	m, diags := adapter.fromState(ctx, state)
	if diags.HasError() {
		t.Fatalf("fromState: %v", diags.Errors())
	}
	if m.ResourceId != "topic-abc" {
		t.Errorf("expected ResourceId 'topic-abc', got '%s'", m.ResourceId)
	}
}

func TestTopicPermissionAdapter_ToState_WritesTopicId(t *testing.T) {
	ctx := context.Background()
	adapter := topicPermissionAdapter()

	schemaResp := &resource.SchemaResponse{}
	NewQuicksightTopicPermissionResource().Schema(ctx, resource.SchemaRequest{}, schemaResp)

	actionsSet, _ := types.SetValueFrom(ctx, types.StringType, []string{"quicksight:DescribeTopic"})
	pm := permissionModel{
		ResourceId:   "topic-xyz",
		AwsAccountId: types.StringNull(),
		Principal:    types.StringValue("arn:aws:qs:::user/test"),
		Actions:      actionsSet,
	}

	out := tfsdk.State{Schema: schemaResp.Schema}
	diags := adapter.toState(ctx, pm, &out)
	if diags.HasError() {
		t.Fatalf("toState: %v", diags.Errors())
	}

	var result quicksightTopicPermissionResourceModel
	if diags = out.Get(ctx, &result); diags.HasError() {
		t.Fatalf("Get: %v", diags.Errors())
	}
	if result.TopicId.ValueString() != "topic-xyz" {
		t.Errorf("expected topic_id 'topic-xyz', got '%s'", result.TopicId.ValueString())
	}
}

// --- space adapter ---

func TestSpacePermissionAdapter_FromState_UsesSpaceId(t *testing.T) {
	ctx := context.Background()
	adapter := spacePermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightSpacePermissionResource(), "space-def", "arn:aws:qs:::user/test", []string{"quicksight:DescribeSpace"})

	m, diags := adapter.fromState(ctx, state)
	if diags.HasError() {
		t.Fatalf("fromState: %v", diags.Errors())
	}
	if m.ResourceId != "space-def" {
		t.Errorf("expected ResourceId 'space-def', got '%s'", m.ResourceId)
	}
}

func TestSpacePermissionAdapter_ToState_WritesSpaceId(t *testing.T) {
	ctx := context.Background()
	adapter := spacePermissionAdapter()

	schemaResp := &resource.SchemaResponse{}
	NewQuicksightSpacePermissionResource().Schema(ctx, resource.SchemaRequest{}, schemaResp)

	actionsSet, _ := types.SetValueFrom(ctx, types.StringType, []string{"quicksight:DescribeSpace"})
	pm := permissionModel{
		ResourceId:   "space-ghi",
		AwsAccountId: types.StringNull(),
		Principal:    types.StringValue("arn:aws:qs:::user/test"),
		Actions:      actionsSet,
	}

	out := tfsdk.State{Schema: schemaResp.Schema}
	diags := adapter.toState(ctx, pm, &out)
	if diags.HasError() {
		t.Fatalf("toState: %v", diags.Errors())
	}

	var result quicksightSpacePermissionResourceModel
	if diags = out.Get(ctx, &result); diags.HasError() {
		t.Fatalf("Get: %v", diags.Errors())
	}
	if result.SpaceId.ValueString() != "space-ghi" {
		t.Errorf("expected space_id 'space-ghi', got '%s'", result.SpaceId.ValueString())
	}
}

// --- cross-contamination guard ---

func TestPermissionAdapters_DoNotCrossContaminate(t *testing.T) {
	// Each adapter must read its own field name. A copy-paste bug where
	// agentPermissionAdapter reads topic_id instead of agent_id would be caught here.
	ctx := context.Background()

	agentAdapter := agentPermissionAdapter()
	agentState := buildPermissionState(t, agentAdapter, NewQuicksightAgentPermissionResource(), "agent-only", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})
	agentModel, diags := agentAdapter.fromState(ctx, agentState)
	if diags.HasError() {
		t.Fatalf("agent fromState: %v", diags.Errors())
	}

	topicAdapter := topicPermissionAdapter()
	topicState := buildPermissionState(t, topicAdapter, NewQuicksightTopicPermissionResource(), "topic-only", "arn:aws:qs:::user/test", []string{"quicksight:DescribeTopic"})
	topicModel, diags := topicAdapter.fromState(ctx, topicState)
	if diags.HasError() {
		t.Fatalf("topic fromState: %v", diags.Errors())
	}

	spaceAdapter := spacePermissionAdapter()
	spaceState := buildPermissionState(t, spaceAdapter, NewQuicksightSpacePermissionResource(), "space-only", "arn:aws:qs:::user/test", []string{"quicksight:DescribeSpace"})
	spaceModel, diags := spaceAdapter.fromState(ctx, spaceState)
	if diags.HasError() {
		t.Fatalf("space fromState: %v", diags.Errors())
	}

	if agentModel.ResourceId != "agent-only" {
		t.Errorf("agent adapter got wrong ResourceId: %s", agentModel.ResourceId)
	}
	if topicModel.ResourceId != "topic-only" {
		t.Errorf("topic adapter got wrong ResourceId: %s", topicModel.ResourceId)
	}
	if spaceModel.ResourceId != "space-only" {
		t.Errorf("space adapter got wrong ResourceId: %s", spaceModel.ResourceId)
	}

	// Also verify each schema exposes the correct id attribute name.
	checkAttr := func(res resource.Resource, name string) {
		t.Helper()
		resp := &resource.SchemaResponse{}
		res.Schema(ctx, resource.SchemaRequest{}, resp)
		if _, ok := resp.Schema.Attributes[name].(rschema.StringAttribute); !ok {
			t.Errorf("expected StringAttribute %q in schema of %T", name, res)
		}
	}
	checkAttr(NewQuicksightAgentPermissionResource(), "agent_id")
	checkAttr(NewQuicksightTopicPermissionResource(), "topic_id")
	checkAttr(NewQuicksightSpacePermissionResource(), "space_id")
}
