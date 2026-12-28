package provider

import (
	"context"
	"errors"
	"fmt"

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
	_ resource.Resource              = &quicksightLimitsProfileAssignmentResource{}
	_ resource.ResourceWithConfigure = &quicksightLimitsProfileAssignmentResource{}
)

func NewQuicksightLimitsProfileAssignmentResource() resource.Resource {
	return &quicksightLimitsProfileAssignmentResource{}
}

type quicksightLimitsProfileAssignmentResource struct {
	providerData *specifaiProviderData
}

type quicksightLimitsProfileAssignmentResourceModel struct {
	AwsAccountId types.String `tfsdk:"aws_account_id"`
	ProfileArn   types.String `tfsdk:"profile_arn"`
	PrincipalArn types.String `tfsdk:"principal_arn"`
}

func (r *quicksightLimitsProfileAssignmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_quicksight_limits_profile_assignment"
}

func (r *quicksightLimitsProfileAssignmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"aws_account_id": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"profile_arn": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"principal_arn": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *quicksightLimitsProfileAssignmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *quicksightLimitsProfileAssignmentResource) resolveAccountId(configured types.String) string {
	if configured.ValueString() != "" {
		return configured.ValueString()
	}
	return r.providerData.AccountId
}

func (r *quicksightLimitsProfileAssignmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var config quicksightLimitsProfileAssignmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(config.AwsAccountId)
	tflog.Trace(ctx, fmt.Sprintf("BatchPutPolicyAssignmentByPolicy (Create): %s -> %s", config.PrincipalArn.ValueString(), config.ProfileArn.ValueString()))
	_, err := r.providerData.Quicksight.BatchPutPolicyAssignmentByPolicy(ctx, &quicksight.BatchPutPolicyAssignmentByPolicyInput{
		AccountId: aws.String(accountId),
		PolicyArn: aws.String(config.ProfileArn.ValueString()),
		Assignments: []qstypes.PutAssignmentEntry{
			{PrincipalArn: aws.String(config.PrincipalArn.ValueString())},
		},
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create limits profile assignment", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func (r *quicksightLimitsProfileAssignmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state quicksightLimitsProfileAssignmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(state.AwsAccountId)
	out, err := r.providerData.Quicksight.GetPolicyAssignment(ctx, &quicksight.GetPolicyAssignmentInput{
		AccountId:    aws.String(accountId),
		PrincipalArn: aws.String(state.PrincipalArn.ValueString()),
		PolicyType:   qstypes.PolicyTypeLimitsProfile,
	})
	if err != nil {
		var notFoundErr *qstypes.ResourceNotFoundException
		if errors.As(err, &notFoundErr) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read limits profile assignment", err.Error())
		return
	}

	// If the principal has no assignment or a different profile assigned, remove from state
	if out.PolicyArn == nil || *out.PolicyArn != state.ProfileArn.ValueString() {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *quicksightLimitsProfileAssignmentResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
	// All attributes have RequiresReplace so Update is never called
}

func (r *quicksightLimitsProfileAssignmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state quicksightLimitsProfileAssignmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := r.resolveAccountId(state.AwsAccountId)
	tflog.Trace(ctx, fmt.Sprintf("BatchDeletePolicyAssignmentByPolicy (Delete): %s -> %s", state.PrincipalArn.ValueString(), state.ProfileArn.ValueString()))
	_, err := r.providerData.Quicksight.BatchDeletePolicyAssignmentByPolicy(ctx, &quicksight.BatchDeletePolicyAssignmentByPolicyInput{
		AccountId:     aws.String(accountId),
		PolicyArn:     aws.String(state.ProfileArn.ValueString()),
		PrincipalArns: []string{state.PrincipalArn.ValueString()},
	})
	if err != nil {
		var notFoundErr *qstypes.ResourceNotFoundException
		if !errors.As(err, &notFoundErr) {
			resp.Diagnostics.AddError("Failed to delete limits profile assignment", err.Error())
		}
	}
}
