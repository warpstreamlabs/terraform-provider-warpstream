package resources

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &tableFlowClusterDefaultsResource{}
	_ resource.ResourceWithConfigure   = &tableFlowClusterDefaultsResource{}
	_ resource.ResourceWithImportState = &tableFlowClusterDefaultsResource{}
)

type tableFlowClusterDefaultsResource struct {
	client *api.Client
}

func NewTableFlowClusterDefaultsResource() resource.Resource {
	return &tableFlowClusterDefaultsResource{}
}

func (r *tableFlowClusterDefaultsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tableflow_cluster_defaults"
}

func (r *tableFlowClusterDefaultsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *tableFlowClusterDefaultsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: `
This resource allows you to manage the default settings that applies to all the tables of a TableFlow cluster.

There is a single set of defaults per cluster. All the tables that do not have an override for these settings will get those defaults. Defaults that are omitted are unset on the cluster. Destroying the resource will not delete the defaults: they will remain the same on the cluster.

The WarpStream provider must be authenticated with an application key to consume this resource.
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Cluster defaults ID. Same as 'virtual_cluster_id'.",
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
			"destination_bucket_url": schema.StringAttribute{
				Description: "The URL of the bucket where tables are stored by default. It cannot be changed or removed once set.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"bigquery_project_id": schema.StringAttribute{
				Description: "The default BigQuery project ID.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"bigquery_dataset_id": schema.StringAttribute{
				Description: "The default BigQuery dataset ID.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
		},
	}
}

func (r *tableFlowClusterDefaultsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.TableFlowClusterDefaults
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The defaults always exist on the cluster, so creating this resource means updating them.
	if err := r.updateClusterDefaults(ctx, plan); err != nil {
		resp.Diagnostics.AddError(
			"Error Creating TableFlow Cluster Defaults",
			fmt.Sprintf("Could not set the cluster defaults of %s: %v", plan.VirtualClusterID, err),
		)
		return
	}

	plan.ID = plan.VirtualClusterID

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowClusterDefaultsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.TableFlowClusterDefaults
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	clusterDefaultsResp, err := r.client.GetTableFlowClusterDefaults(ctx, api.HTTPGetDLClusterDefaultsRequest{
		VirtualClusterID: state.VirtualClusterID.ValueString(),
	})
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading TableFlow Cluster Defaults",
			fmt.Sprintf("Could not read the cluster defaults of %s: %v", state.VirtualClusterID, err),
		)
		return
	}

	state.ID = state.VirtualClusterID
	state.DestinationBucketURL = nullIfEmpty(clusterDefaultsResp.ClusterDefaults.DestinationBucketURL)
	state.BigQueryProjectID = nullIfEmpty(clusterDefaultsResp.ClusterDefaults.BigQueryProjectID)
	state.BigQueryDatasetID = nullIfEmpty(clusterDefaultsResp.ClusterDefaults.BigQueryDatasetID)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowClusterDefaultsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.TableFlowClusterDefaults
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.updateClusterDefaults(ctx, plan); err != nil {
		resp.Diagnostics.AddError(
			"Error Updating TableFlow Cluster Defaults",
			fmt.Sprintf("Could not update the cluster defaults of %s: %v", plan.VirtualClusterID, err),
		)
		return
	}

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *tableFlowClusterDefaultsResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"TableFlow Cluster Defaults Not Deleted",
		"The cluster defaults were removed from the Terraform state, but they are still set on the cluster.",
	)
}

func (r *tableFlowClusterDefaultsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("virtual_cluster_id"), req, resp)
}

func (r *tableFlowClusterDefaultsResource) updateClusterDefaults(ctx context.Context, plan models.TableFlowClusterDefaults) error {
	_, err := r.client.UpdateTableFlowClusterDefaults(ctx, api.HTTPUpdateDLClusterDefaultsRequest{
		VirtualClusterID: plan.VirtualClusterID.ValueString(),
		NewClusterDefaults: api.HTTPDLClusterDefaults{
			DestinationBucketURL: plan.DestinationBucketURL.ValueString(),
			BigQueryProjectID:    plan.BigQueryProjectID.ValueString(),
			BigQueryDatasetID:    plan.BigQueryDatasetID.ValueString(),
		},
	})
	return err
}

func nullIfEmpty(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}
