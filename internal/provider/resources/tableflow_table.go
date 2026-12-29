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
	_ resource.Resource                   = &tableFlowTableResource{}
	_ resource.ResourceWithConfigure      = &tableFlowTableResource{}
	_ resource.ResourceWithImportState    = &tableFlowTableResource{}
	_ resource.ResourceWithValidateConfig = &tableFlowTableResource{}
)

type tableFlowTableResource struct {
	client *api.Client
}

func NewTableFlowTableResource() resource.Resource {
	return &tableFlowTableResource{}
}

func (r *tableFlowTableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tableflow_table"
}

func (r *tableFlowTableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *tableFlowTableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: `
This resource allows you to create, update and delete a table in a TableFlow cluster.

Destroying this resource, or changing its source cluster or topic, deletes the table.

The WarpStream provider must be authenticated with an application key to consume this resource.
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Table ID. Format is 'virtual_cluster_id/source_cluster_name/source_topic'.",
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
			"source_cluster_name": schema.StringAttribute{
				Description: "The name of the source cluster that the table reads from. Changing it deletes the table and creates a new one.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_topic": schema.StringAttribute{
				Description: "The topic that the table reads from. Changing it deletes the table and creates a new one.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"configuration_yaml": schema.StringAttribute{
				Description: "The YAML configuration of the table (see https://docs.warpstream.com/warpstream/tableflow/tableflow). The `source_cluster_name` and `source_topic` in the YAML must match the attributes.",
				Required:    true,
				CustomType:  utils.YamlType{},
			},
		},
	}
}

func (r *tableFlowTableResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config models.TableFlowTable
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.SourceClusterName.IsUnknown() || config.SourceTopic.IsUnknown() || config.ConfigurationYAML.IsUnknown() {
		return
	}

	if err := validateTableMatchesYAML(config.SourceClusterName.ValueString(), config.SourceTopic.ValueString(), config.ConfigurationYAML.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("configuration_yaml"), "Invalid Table Configuration", err.Error())
	}
}

func validateTableMatchesYAML(sourceClusterName, sourceTopic, configurationYAML string) error {
	var parsedTableBlock struct {
		SourceClusterName string `yaml:"source_cluster_name"`
		SourceTopic       string `yaml:"source_topic"`
	}
	if err := yaml.Unmarshal([]byte(configurationYAML), &parsedTableBlock); err != nil {
		return fmt.Errorf("configuration_yaml is invalid: %w", err)
	}
	if parsedTableBlock.SourceClusterName != sourceClusterName {
		return fmt.Errorf("the source_cluster_name in configuration_yaml (%q) must match the source_cluster_name attribute (%q)", parsedTableBlock.SourceClusterName, sourceClusterName)
	}
	if parsedTableBlock.SourceTopic != sourceTopic {
		return fmt.Errorf("the source_topic in configuration_yaml (%q) must match the source_topic attribute (%q)", parsedTableBlock.SourceTopic, sourceTopic)
	}
	return nil
}

func tableFlowTableID(table models.TableFlowTable) string {
	return table.VirtualClusterID.ValueString() + "/" + table.SourceClusterName.ValueString() + "/" + table.SourceTopic.ValueString()
}

func (r *tableFlowTableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.TableFlowTable
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = types.StringValue(tableFlowTableID(plan))

	_, err := r.client.CreateTableFlowTable(ctx, api.HTTPCreateDLTableRequest{
		VirtualClusterID: plan.VirtualClusterID.ValueString(),
		NewYAML:          plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating TableFlow Table",
			fmt.Sprintf("Could not create table %s: %v", plan.ID, err),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *tableFlowTableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.TableFlowTable
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	table, err := r.client.GetTableFlowTableConfig(ctx, api.HTTPGetDLTableConfigRequest{
		VirtualClusterID:  state.VirtualClusterID.ValueString(),
		SourceClusterName: state.SourceClusterName.ValueString(),
		SourceTopic:       state.SourceTopic.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading TableFlow Table",
			fmt.Sprintf("Could not read table %s: %v", state.ID, err),
		)
		return
	}

	state.ID = types.StringValue(tableFlowTableID(state))
	state.ConfigurationYAML = utils.StringToYaml(table.YAML)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *tableFlowTableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.TableFlowTable
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tableUUID, found, err := r.client.FindTableFlowTableUUID(ctx, plan.VirtualClusterID.ValueString(), plan.SourceClusterName.ValueString(), plan.SourceTopic.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating TableFlow Table",
			fmt.Sprintf("Could not find table %s: %v", plan.ID, err),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError("Error Updating TableFlow Table", tableNotCreatedYetMessage(plan))
		return
	}

	_, err = r.client.UpdateTableFlowTable(ctx, api.HTTPUpdateDLTableRequest{
		VirtualClusterID: plan.VirtualClusterID.ValueString(),
		TableUUID:        tableUUID,
		NewYAML:          plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating TableFlow Table",
			fmt.Sprintf("Could not update table %s: %v", plan.ID, err),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *tableFlowTableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.TableFlowTable
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tableUUID, found, err := r.client.FindTableFlowTableUUID(ctx, state.VirtualClusterID.ValueString(), state.SourceClusterName.ValueString(), state.SourceTopic.ValueString())
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			return
		}

		resp.Diagnostics.AddError(
			"Error Deleting TableFlow Table",
			fmt.Sprintf("Could not find table %s: %v", state.ID, err),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError("Error Deleting TableFlow Table", tableNotCreatedYetMessage(state))
		return
	}

	_, err = r.client.DeleteTableFlowTable(ctx, api.HTTPDeleteDLTableRequest{
		VirtualClusterID: state.VirtualClusterID.ValueString(),
		TableUUID:        tableUUID,
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			return
		}

		resp.Diagnostics.AddError(
			"Error Deleting TableFlow Table",
			fmt.Sprintf("Could not delete table %s: %v", state.ID, err),
		)
		return
	}
}

func tableNotCreatedYetMessage(table models.TableFlowTable) string {
	return fmt.Sprintf("Table %s is in the configuration but has not been created yet. Check that agents are running in the TableFlow cluster, then try again.", table.ID)
}

func (r *tableFlowTableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Expected an ID in the format virtual_cluster_id/source_cluster_name/source_topic")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("virtual_cluster_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_cluster_name"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_topic"), parts[2])...)
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
