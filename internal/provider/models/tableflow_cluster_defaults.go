package models

import "github.com/hashicorp/terraform-plugin-framework/types"

type TableFlowClusterDefaults struct {
	ID                   types.String `tfsdk:"id"`
	VirtualClusterID     types.String `tfsdk:"virtual_cluster_id"`
	DestinationBucketURL types.String `tfsdk:"destination_bucket_url"`
	BigQueryProjectID    types.String `tfsdk:"bigquery_project_id"`
	BigQueryDatasetID    types.String `tfsdk:"bigquery_dataset_id"`
}
