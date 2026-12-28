package provider

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/quicksight"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ datasource.DataSource = &quicksightLimitsProfileDataSource{}
var _ datasource.DataSourceWithConfigure = &quicksightLimitsProfileDataSource{}

func NewQuicksightLimitsProfileDataSource() datasource.DataSource {
	return &quicksightLimitsProfileDataSource{}
}

type quicksightLimitsProfileDataSource struct {
	providerData *specifaiProviderData
}

type quicksightLimitsProfileDataSourceModel struct {
	ProfileId      types.String         `tfsdk:"profile_id"`
	AwsAccountId   types.String         `tfsdk:"aws_account_id"`
	ProfileName    types.String         `tfsdk:"profile_name"`
	Description    types.String         `tfsdk:"description"`
	ResourceLimits []resourceLimitModel `tfsdk:"resource_limit"`
	Arn            types.String         `tfsdk:"arn"`
}

func (d *quicksightLimitsProfileDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_quicksight_limits_profile"
}

func (d *quicksightLimitsProfileDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"profile_id": schema.StringAttribute{
				Required: true,
			},
			"aws_account_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"profile_name": schema.StringAttribute{
				Computed: true,
			},
			"description": schema.StringAttribute{
				Computed: true,
			},
			"arn": schema.StringAttribute{
				Computed: true,
			},
		},
		Blocks: map[string]schema.Block{
			"resource_limit": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"resource_type": schema.StringAttribute{
							Computed: true,
						},
						"max_value": schema.Int64Attribute{
							Computed: true,
						},
						"unit": schema.StringAttribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (d *quicksightLimitsProfileDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	providerData, ok := req.ProviderData.(specifaiProviderData)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected specifaiProviderData, got: %T", req.ProviderData))
		return
	}
	d.providerData = &providerData
}

func (d *quicksightLimitsProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config quicksightLimitsProfileDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId := d.providerData.AccountId
	if config.AwsAccountId.ValueString() != "" {
		accountId = config.AwsAccountId.ValueString()
	}

	tflog.Debug(ctx, fmt.Sprintf("DescribeLimitsProfile: %s", config.ProfileId.ValueString()))
	out, err := d.providerData.Quicksight.DescribeLimitsProfile(ctx, &quicksight.DescribeLimitsProfileInput{
		AccountId: aws.String(accountId),
		ProfileId: aws.String(config.ProfileId.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read limits profile", err.Error())
		return
	}

	p := out.Profile
	config.ProfileId = types.StringValue(*p.ProfileId)
	config.Arn = types.StringValue(*p.Arn)
	config.AwsAccountId = types.StringValue(accountId)
	config.ProfileName = types.StringValue(*p.ProfileName)
	if p.Description != nil {
		config.Description = types.StringValue(*p.Description)
	}
	config.ResourceLimits = fromSDKResourceLimits(p.ResourceLimits)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
