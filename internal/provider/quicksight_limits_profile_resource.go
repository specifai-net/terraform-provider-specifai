package provider

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/quicksight"
	qstypes "github.com/aws/aws-sdk-go-v2/service/quicksight/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource              = &quicksightLimitsProfileResource{}
	_ resource.ResourceWithConfigure = &quicksightLimitsProfileResource{}
)

func NewQuicksightLimitsProfileResource() resource.Resource {
	return &quicksightLimitsProfileResource{}
}

type quicksightLimitsProfileResource struct {
	providerData *specifaiProviderData
}

type quicksightLimitsProfileResourceModel struct {
	ProfileId      types.String         `tfsdk:"profile_id"`
	AwsAccountId   types.String         `tfsdk:"aws_account_id"`
	ProfileName    types.String         `tfsdk:"profile_name"`
	Description    types.String         `tfsdk:"description"`
	ResourceLimits []resourceLimitModel `tfsdk:"resource_limit"`
	Arn            types.String         `tfsdk:"arn"`
}

type resourceLimitModel struct {
	ResourceType types.String `tfsdk:"resource_type"`
	MaxValue     types.Int64  `tfsdk:"max_value"`
	Unit         types.String `tfsdk:"unit"`
}

func (r *quicksightLimitsProfileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_quicksight_limits_profile"
}

func (r *quicksightLimitsProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"profile_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"aws_account_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"profile_name": schema.StringAttribute{
				Required: true,
			},
			"description": schema.StringAttribute{
				Optional: true,
			},
			"arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"resource_limit": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"resource_type": schema.StringAttribute{
							Required: true,
						},
						"max_value": schema.Int64Attribute{
							Required: true,
						},
						"unit": schema.StringAttribute{
							Required: true,
						},
					},
				},
			},
		},
	}
}

func (r *quicksightLimitsProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	providerData, ok := req.ProviderData.(specifaiProviderData)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected specifaiProviderData, got: %T", req.ProviderData))
		return
	}
	r.providerData = &providerData
}

func (r *quicksightLimitsProfileResource) resolveAccountId(configured types.String) string {
	if configured.ValueString() != "" {
		return configured.ValueString()
	}
	return r.providerData.AccountId
}

func toSDKResourceLimits(limits []resourceLimitModel) map[string]qstypes.ProfileLimitValue {
	result := make(map[string]qstypes.ProfileLimitValue, len(limits))
	for _, l := range limits {
		result[l.ResourceType.ValueString()] = qstypes.ProfileLimitValue{
			MaxValue: aws.Int64(l.MaxValue.ValueInt64()),
			Unit:     qstypes.LimitUnit(l.Unit.ValueString()),
		}
	}
	return result
}

func fromSDKResourceLimits(limits map[string]qstypes.ProfileLimitValue) []resourceLimitModel {
	result := make([]resourceLimitModel, 0, len(limits))
	for k, v := range limits {
		result = append(result, resourceLimitModel{
			ResourceType: types.StringValue(k),
			MaxValue:     types.Int64Value(*v.MaxValue),
			Unit:         types.StringValue(string(v.Unit)),
		})
	}
	slices.SortFunc(result, func(a, b resourceLimitModel) int {
		if a.ResourceType.ValueString() < b.ResourceType.ValueString() {
			return -1
		}
		if a.ResourceType.ValueString() > b.ResourceType.ValueString() {
			return 1
		}
		return 0
	})
	return result
}

func (r *quicksightLimitsProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var config quicksightLimitsProfileResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(config.AwsAccountId)
	input := &quicksight.CreateLimitsProfileInput{
		AccountId:      aws.String(accountId),
		ClientToken:    aws.String(fmt.Sprintf("tf-%s", config.ProfileName.ValueString())),
		ProfileName:    aws.String(config.ProfileName.ValueString()),
		ResourceLimits: toSDKResourceLimits(config.ResourceLimits),
	}
	if !config.Description.IsNull() {
		input.Description = aws.String(config.Description.ValueString())
	}

	tflog.Trace(ctx, fmt.Sprintf("CreateLimitsProfile: %s", config.ProfileName.ValueString()))
	out, err := r.providerData.Quicksight.CreateLimitsProfile(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create limits profile", err.Error())
		return
	}

	config.ProfileId = types.StringValue(*out.ProfileId)
	config.Arn = types.StringValue(*out.Arn)
	config.AwsAccountId = types.StringValue(accountId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func (r *quicksightLimitsProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state quicksightLimitsProfileResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(state.AwsAccountId)
	out, err := r.providerData.Quicksight.DescribeLimitsProfile(ctx, &quicksight.DescribeLimitsProfileInput{
		AccountId: aws.String(accountId),
		ProfileId: aws.String(state.ProfileId.ValueString()),
	})
	if err != nil {
		var notFoundErr *qstypes.ResourceNotFoundException
		if errors.As(err, &notFoundErr) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read limits profile", err.Error())
		return
	}

	applyProfileToModel(out.Profile, accountId, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *quicksightLimitsProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var config quicksightLimitsProfileResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state quicksightLimitsProfileResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(state.AwsAccountId)
	input := &quicksight.UpdateLimitsProfileInput{
		AccountId:      aws.String(accountId),
		ProfileId:      aws.String(state.ProfileId.ValueString()),
		ProfileName:    aws.String(config.ProfileName.ValueString()),
		ResourceLimits: toSDKResourceLimits(config.ResourceLimits),
	}
	if !config.Description.IsNull() {
		input.Description = aws.String(config.Description.ValueString())
	}

	tflog.Trace(ctx, fmt.Sprintf("UpdateLimitsProfile: %s", state.ProfileId.ValueString()))
	_, err := r.providerData.Quicksight.UpdateLimitsProfile(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update limits profile", err.Error())
		return
	}

	config.ProfileId = state.ProfileId
	config.Arn = state.Arn
	config.AwsAccountId = state.AwsAccountId
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func (r *quicksightLimitsProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state quicksightLimitsProfileResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(state.AwsAccountId)
	tflog.Trace(ctx, fmt.Sprintf("DeleteLimitsProfile: %s", state.ProfileId.ValueString()))
	_, err := r.providerData.Quicksight.DeleteLimitsProfile(ctx, &quicksight.DeleteLimitsProfileInput{
		AccountId: aws.String(accountId),
		ProfileId: aws.String(state.ProfileId.ValueString()),
	})
	if err != nil {
		var notFoundErr *qstypes.ResourceNotFoundException
		if !errors.As(err, &notFoundErr) {
			resp.Diagnostics.AddError("Failed to delete limits profile", err.Error())
		}
	}
}

func applyProfileToModel(profile *qstypes.LimitsProfile, accountId string, state *quicksightLimitsProfileResourceModel) {
	state.ProfileId = types.StringValue(*profile.ProfileId)
	state.Arn = types.StringValue(*profile.Arn)
	state.AwsAccountId = types.StringValue(accountId)
	state.ProfileName = types.StringValue(*profile.ProfileName)
	if profile.Description != nil {
		state.Description = types.StringValue(*profile.Description)
	}
	state.ResourceLimits = fromSDKResourceLimits(profile.ResourceLimits)
}
