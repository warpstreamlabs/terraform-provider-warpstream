package api

import (
	"context"
	"fmt"
)

type HTTPDLClusterDefaults struct {
	DestinationBucketURL string `json:"destination_bucket_url"`
	BigQueryProjectID    string `json:"bigquery_project_id"`
	BigQueryDatasetID    string `json:"bigquery_dataset_id"`
}

type HTTPGetDLClusterDefaultsRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
}

type HTTPGetDLClusterDefaultsResponse struct {
	ClusterDefaults HTTPDLClusterDefaults `json:"cluster_defaults"`
}

type HTTPUpdateDLClusterDefaultsRequest struct {
	VirtualClusterID   string                `json:"virtual_cluster_id"`
	NewClusterDefaults HTTPDLClusterDefaults `json:"new_cluster_defaults"`
}

type HTTPUpdateDLClusterDefaultsResponse struct{}

func (c *Client) GetTableFlowClusterDefaults(ctx context.Context, req HTTPGetDLClusterDefaultsRequest) (HTTPGetDLClusterDefaultsResponse, error) {
	resp := HTTPGetDLClusterDefaultsResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/get_cluster_defaults", &resp); err != nil {
		return HTTPGetDLClusterDefaultsResponse{}, fmt.Errorf("error getting tableflow cluster defaults: %w", err)
	}
	return resp, nil
}

func (c *Client) UpdateTableFlowClusterDefaults(ctx context.Context, req HTTPUpdateDLClusterDefaultsRequest) (HTTPUpdateDLClusterDefaultsResponse, error) {
	resp := HTTPUpdateDLClusterDefaultsResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/update_cluster_defaults", &resp); err != nil {
		return HTTPUpdateDLClusterDefaultsResponse{}, fmt.Errorf("error updating tableflow cluster defaults: %w", err)
	}
	return resp, nil
}
