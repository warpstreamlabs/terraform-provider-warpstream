package resources

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/api"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/models"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/utils"
	"gopkg.in/yaml.v3"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                   = &tableFlowSourceClusterResource{}
	_ resource.ResourceWithConfigure      = &tableFlowSourceClusterResource{}
	_ resource.ResourceWithImportState    = &tableFlowSourceClusterResource{}
	_ resource.ResourceWithValidateConfig = &tableFlowSourceClusterResource{}
)

type tableFlowSourceClusterResource struct {
	client *api.Client
}

func NewTableFlowSourceClusterResource() resource.Resource {
	return &tableFlowSourceClusterResource{}
}

func (r *tableFlowSourceClusterResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tableflow_source_cluster"
}

func (r *tableFlowSourceClusterResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*api.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *tableFlowSourceClusterResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: `
This resource allows you to create, update and delete a source cluster configuration in a TableFlow cluster.

The WarpStream provider must be authenticated with an application key to consume this resource.
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Source cluster ID. Format is 'virtual_cluster_id/name'.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"virtual_cluster_id": schema.StringAttribute{
				Description: "The ID of the Tableflow virtual cluster.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{utils.StartsWithAndAlphanumeric("vci_")},
			},
			"name": schema.StringAttribute{
				Description: "The name of the source cluster, unique within the Tableflow cluster. Changing it deletes the source cluster and recreates it.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"configuration_yaml": schema.StringAttribute{
				Description: "The YAML configuration of the source cluster (see https://docs.warpstream.com/warpstream/tableflow/tableflow#configure-source-clusters). The `name` in the YAML must match the `name` attribute.",
				Required:    true,
				CustomType:  utils.YamlType{},
			},
		},
	}
}

func (r *tableFlowSourceClusterResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config models.TableFlowSourceCluster
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.SourceClusterName.IsUnknown() || config.ConfigurationYAML.IsUnknown() {
		return
	}

	if err := validateSourceClusterNameMatchesYAML(config.SourceClusterName.ValueString(), config.ConfigurationYAML.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("configuration_yaml"), "Invalid Source Cluster Configuration", err.Error())
	}
}

func validateSourceClusterNameMatchesYAML(sourceClusterName string, configurationYAML string) error {
	var parsedSourceClusterBlock struct {
		Name string `yaml:"name"`
	}
	if err := yaml.Unmarshal([]byte(configurationYAML), &parsedSourceClusterBlock); err != nil {
		return fmt.Errorf("configuration_yaml is invalid: %w", err)
	}
	if parsedSourceClusterBlock.Name != sourceClusterName {
		return fmt.Errorf("the name in configuration_yaml (%q) must match the name attribute (%q)", parsedSourceClusterBlock.Name, sourceClusterName)
	}
	return nil
}

func (r *tableFlowSourceClusterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.TableFlowSourceCluster
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.CreateTableFlowSourceCluster(ctx, api.HTTPCreateDLSourceClusterRequest{
		VirtualClusterID: plan.VirtualClusterID.ValueString(),
		NewYAML:          plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating TableFlow Source Cluster",
			fmt.Sprintf("Could not create source cluster %s: %v", plan.SourceClusterName, err),
		)
		return
	}

	state := models.TableFlowSourceCluster{
		ID:                types.StringValue(plan.VirtualClusterID.ValueString() + "/" + plan.SourceClusterName.ValueString()),
		VirtualClusterID:  plan.VirtualClusterID,
		SourceClusterName: plan.SourceClusterName,
		ConfigurationYAML: plan.ConfigurationYAML,
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowSourceClusterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.TableFlowSourceCluster
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sourceCluster, err := r.client.GetTableFlowSourceCluster(ctx, api.HTTPGetDLSourceClusterRequest{
		VirtualClusterID:  state.VirtualClusterID.ValueString(),
		SourceClusterName: state.SourceClusterName.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading TableFlow Source Cluster",
			fmt.Sprintf("Could not read source cluster %s: %v", state.SourceClusterName, err),
		)
		return
	}

	state.ID = types.StringValue(state.VirtualClusterID.ValueString() + "/" + state.SourceClusterName.ValueString())
	state.ConfigurationYAML = utils.StringToYaml(sourceCluster.YAML)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowSourceClusterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.TableFlowSourceCluster
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.UpdateTableFlowSourceCluster(ctx, api.HTTPUpdateDLSourceClusterRequest{
		VirtualClusterID:  plan.VirtualClusterID.ValueString(),
		SourceClusterName: plan.SourceClusterName.ValueString(),
		NewYAML:           plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Tableflow Source Cluster",
			fmt.Sprintf("Could not update source cluster %s: %v", plan.SourceClusterName, err),
		)
		return
	}

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

func (r *tableFlowSourceClusterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.TableFlowSourceCluster
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeleteTableFlowSourceCluster(ctx, api.HTTPDeleteDLSourceClusterRequest{
		VirtualClusterID:  state.VirtualClusterID.ValueString(),
		SourceClusterName: state.SourceClusterName.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			return
		}

		resp.Diagnostics.AddError(
			"Error Deleting TableFlow Source Cluster",
			fmt.Sprintf("Could not delete source cluster %s: %v", state.SourceClusterName, err),
		)
		return
	}
}

func (r *tableFlowSourceClusterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	virtualClusterID, name, ok := strings.Cut(req.ID, "/")
	if !ok || virtualClusterID == "" || name == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Expected an ID in the format virtual_cluster_id/name")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("virtual_cluster_id"), virtualClusterID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
