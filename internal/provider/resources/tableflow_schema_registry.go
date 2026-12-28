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
	_ resource.Resource                   = &tableFlowSchemaRegistryResource{}
	_ resource.ResourceWithConfigure      = &tableFlowSchemaRegistryResource{}
	_ resource.ResourceWithImportState    = &tableFlowSchemaRegistryResource{}
	_ resource.ResourceWithValidateConfig = &tableFlowSchemaRegistryResource{}
)

type tableFlowSchemaRegistryResource struct {
	client *api.Client
}

func NewTableFlowSchemaRegistryResource() resource.Resource {
	return &tableFlowSchemaRegistryResource{}
}

func (r *tableFlowSchemaRegistryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tableflow_schema_registry"
}

func (r *tableFlowSchemaRegistryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *tableFlowSchemaRegistryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: `
This resource allows you to create, update and delete a schema registry configuration in a TableFlow cluster.

The WarpStream provider must be authenticated with an application key to consume this resource.
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Schema registry ID. Format is 'virtual_cluster_id/name'.",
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
			"schema_registry_name": schema.StringAttribute{
				Description: "The name of the schema registry, unique within the Tableflow cluster. Changing it deletes the schema registry and recreates it.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"configuration_yaml": schema.StringAttribute{
				Description: "The YAML configuration of the schema registry (see https://docs.warpstream.com/warpstream/tableflow/tableflow#configure-schema-registries). The `name` in the YAML must match the `schema_registry_name` attribute.",
				Required:    true,
				CustomType:  utils.YamlType{},
			},
		},
	}
}

func (r *tableFlowSchemaRegistryResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config models.TableFlowSchemaRegistry
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.SchemaRegistryName.IsUnknown() || config.ConfigurationYAML.IsUnknown() {
		return
	}

	if err := validateSchemaRegistryNameMatchesYAML(config.SchemaRegistryName.ValueString(), config.ConfigurationYAML.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("configuration_yaml"), "Invalid Schema Registry Configuration", err.Error())
	}
}

func validateSchemaRegistryNameMatchesYAML(schemaRegistryName string, configurationYAML string) error {
	var parsedSchemaRegistryBlock struct {
		Name string `yaml:"name"`
	}
	if err := yaml.Unmarshal([]byte(configurationYAML), &parsedSchemaRegistryBlock); err != nil {
		return fmt.Errorf("configuration_yaml is invalid: %w", err)
	}
	if parsedSchemaRegistryBlock.Name != schemaRegistryName {
		return fmt.Errorf("the name in configuration_yaml (%q) must match the schema_registry_name attribute (%q)", parsedSchemaRegistryBlock.Name, schemaRegistryName)
	}
	return nil
}

func (r *tableFlowSchemaRegistryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.TableFlowSchemaRegistry
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.CreateTableFlowSchemaRegistry(ctx, api.HTTPCreateDLSchemaRegistryRequest{
		VirtualClusterID: plan.VirtualClusterID.ValueString(),
		NewYAML:          plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating TableFlow Schema Registry",
			fmt.Sprintf("Could not create schema registry %s: %v", plan.SchemaRegistryName, err),
		)
		return
	}

	state := models.TableFlowSchemaRegistry{
		ID:                 types.StringValue(plan.VirtualClusterID.ValueString() + "/" + plan.SchemaRegistryName.ValueString()),
		VirtualClusterID:   plan.VirtualClusterID,
		SchemaRegistryName: plan.SchemaRegistryName,
		ConfigurationYAML:  plan.ConfigurationYAML,
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowSchemaRegistryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.TableFlowSchemaRegistry
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	schemaRegistry, err := r.client.GetTableFlowSchemaRegistry(ctx, api.HTTPGetDLSchemaRegistryRequest{
		VirtualClusterID:   state.VirtualClusterID.ValueString(),
		SchemaRegistryName: state.SchemaRegistryName.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading TableFlow Schema Registry",
			fmt.Sprintf("Could not read schema registry %s: %v", state.SchemaRegistryName, err),
		)
		return
	}

	state.ID = types.StringValue(state.VirtualClusterID.ValueString() + "/" + state.SchemaRegistryName.ValueString())
	state.ConfigurationYAML = utils.StringToYaml(schemaRegistry.YAML)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowSchemaRegistryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.TableFlowSchemaRegistry
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.UpdateTableFlowSchemaRegistry(ctx, api.HTTPUpdateDLSchemaRegistryRequest{
		VirtualClusterID:   plan.VirtualClusterID.ValueString(),
		SchemaRegistryName: plan.SchemaRegistryName.ValueString(),
		NewYAML:            plan.ConfigurationYAML.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Tableflow Schema Registry",
			fmt.Sprintf("Could not update schema registry %s: %v", plan.SchemaRegistryName, err),
		)
		return
	}

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

func (r *tableFlowSchemaRegistryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.TableFlowSchemaRegistry
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeleteTableFlowSchemaRegistry(ctx, api.HTTPDeleteDLSchemaRegistryRequest{
		VirtualClusterID:   state.VirtualClusterID.ValueString(),
		SchemaRegistryName: state.SchemaRegistryName.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			return
		}

		resp.Diagnostics.AddError(
			"Error Deleting TableFlow Schema Registry",
			fmt.Sprintf("Could not delete schema registry %s: %v", state.SchemaRegistryName, err),
		)
		return
	}
}

func (r *tableFlowSchemaRegistryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	virtualClusterID, name, ok := strings.Cut(req.ID, "/")
	if !ok || virtualClusterID == "" || name == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Expected an ID in the format virtual_cluster_id/name")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("virtual_cluster_id"), virtualClusterID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("schema_registry_name"), name)...)
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
