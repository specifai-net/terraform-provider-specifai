package provider

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	qstypes "github.com/aws/aws-sdk-go-v2/service/quicksight/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// makePermissionResource builds a quicksightPermissionResource with a fake describe op,
// wired up with the agent adapter and a fixed accountId.
func makePermissionResource(describe func(ctx context.Context, accountId, id string) ([]qstypes.ResourcePermission, error)) *quicksightPermissionResource {
	adapter := agentPermissionAdapter()
	r := &quicksightPermissionResource{
		tfTypeSuffix: "chatagent_permission",
		adapter:      adapter,
		providerData: &specifaiProviderData{AccountId: "123456789012"},
		ops: &permissionOps{
			typeName: "Agent",
			describe: describe,
			update: func(ctx context.Context, accountId, id string, grant, revoke []qstypes.ResourcePermission) error {
				return nil
			},
		},
	}
	return r
}

func TestPermissionResource_Read_PrincipalFound(t *testing.T) {
	ctx := context.Background()

	r := makePermissionResource(func(ctx context.Context, accountId, id string) ([]qstypes.ResourcePermission, error) {
		return []qstypes.ResourcePermission{
			{Principal: aws.String("arn:aws:qs:::user/other"), Actions: []string{"quicksight:DescribeAgent"}},
			{Principal: aws.String("arn:aws:qs:::user/test"), Actions: []string{"quicksight:DescribeAgent", "quicksight:UpdateAgent"}},
		}, nil
	})

	adapter := agentPermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightAgentPermissionResource(), "agent-123", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	req := resource.ReadRequest{State: state}
	resp := &resource.ReadResponse{State: state}

	r.Read(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned errors: %v", resp.Diagnostics.Errors())
	}

	var result quicksightAgentPermissionResourceModel
	if diags := resp.State.Get(ctx, &result); diags.HasError() {
		t.Fatalf("Get state: %v", diags.Errors())
	}
	if result.AgentId.ValueString() != "agent-123" {
		t.Errorf("expected agent_id 'agent-123', got '%s'", result.AgentId.ValueString())
	}

	var actions []string
	if diags := result.Actions.ElementsAs(ctx, &actions, false); diags.HasError() {
		t.Fatalf("ElementsAs: %v", diags.Errors())
	}
	if len(actions) != 2 {
		t.Errorf("expected 2 actions from API response, got %d", len(actions))
	}
}

func TestPermissionResource_Read_PrincipalNotFound_RemovesResource(t *testing.T) {
	ctx := context.Background()

	r := makePermissionResource(func(ctx context.Context, accountId, id string) ([]qstypes.ResourcePermission, error) {
		return []qstypes.ResourcePermission{
			{Principal: aws.String("arn:aws:qs:::user/someone-else"), Actions: []string{"quicksight:DescribeAgent"}},
		}, nil
	})

	adapter := agentPermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightAgentPermissionResource(), "agent-123", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	req := resource.ReadRequest{State: state}
	resp := &resource.ReadResponse{State: state}

	r.Read(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned errors: %v", resp.Diagnostics.Errors())
	}
	if !resp.State.Raw.IsNull() {
		t.Error("expected state to be removed (null) when principal not found in permissions list")
	}
}

func TestPermissionResource_Read_ResourceNotFound_RemovesResource(t *testing.T) {
	ctx := context.Background()

	r := makePermissionResource(func(ctx context.Context, accountId, id string) ([]qstypes.ResourcePermission, error) {
		return nil, &qstypes.ResourceNotFoundException{Message: aws.String("not found")}
	})

	adapter := agentPermissionAdapter()
	state := buildPermissionState(t, adapter, NewQuicksightAgentPermissionResource(), "agent-123", "arn:aws:qs:::user/test", []string{"quicksight:DescribeAgent"})

	req := resource.ReadRequest{State: state}
	resp := &resource.ReadResponse{State: state}

	r.Read(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned errors: %v", resp.Diagnostics.Errors())
	}
	if !resp.State.Raw.IsNull() {
		t.Error("expected state to be removed (null) when resource not found")
	}
}
