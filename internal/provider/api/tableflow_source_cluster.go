package api

import (
	"context"
	"fmt"
)

type HTTPGetDLSourceClusterRequest struct {
	VirtualClusterID  string `json:"virtual_cluster_id"`
	SourceClusterName string `json:"source_cluster_name"`
}

type HTTPGetDLSourceClusterResponse struct {
	YAML string `json:"yaml"`
}

type HTTPCreateDLSourceClusterRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
	NewYAML          string `json:"new_yaml"`
}

type HTTPCreateDLSourceClusterResponse struct{}

type HTTPUpdateDLSourceClusterRequest struct {
	VirtualClusterID  string `json:"virtual_cluster_id"`
	SourceClusterName string `json:"source_cluster_name"`
	NewYAML           string `json:"new_yaml"`
}

type HTTPUpdateDLSourceClusterResponse struct{}

type HTTPDeleteDLSourceClusterRequest struct {
	VirtualClusterID  string `json:"virtual_cluster_id"`
	SourceClusterName string `json:"source_cluster_name"`
}

type HTTPDeleteDLSourceClusterResponse struct{}

func (c *Client) GetTableFlowSourceCluster(ctx context.Context, req HTTPGetDLSourceClusterRequest) (HTTPGetDLSourceClusterResponse, error) {
	resp := HTTPGetDLSourceClusterResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/get_source_cluster", &resp); err != nil {
		return HTTPGetDLSourceClusterResponse{}, fmt.Errorf("error getting tableflow source cluster: %w", err)
	}
	return resp, nil
}

func (c *Client) CreateTableFlowSourceCluster(ctx context.Context, req HTTPCreateDLSourceClusterRequest) (HTTPCreateDLSourceClusterResponse, error) {
	resp := HTTPCreateDLSourceClusterResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/create_source_cluster", &resp); err != nil {
		return HTTPCreateDLSourceClusterResponse{}, fmt.Errorf("error creating tableflow source cluster: %w", err)
	}
	return resp, nil
}

func (c *Client) UpdateTableFlowSourceCluster(ctx context.Context, req HTTPUpdateDLSourceClusterRequest) (HTTPUpdateDLSourceClusterResponse, error) {
	resp := HTTPUpdateDLSourceClusterResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/update_source_cluster", &resp); err != nil {
		return HTTPUpdateDLSourceClusterResponse{}, fmt.Errorf("error updating tableflow source cluster: %w", err)
	}
	return resp, nil
}

func (c *Client) DeleteTableFlowSourceCluster(ctx context.Context, req HTTPDeleteDLSourceClusterRequest) (HTTPDeleteDLSourceClusterResponse, error) {
	resp := HTTPDeleteDLSourceClusterResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/delete_source_cluster", &resp); err != nil {
		return HTTPDeleteDLSourceClusterResponse{}, fmt.Errorf("error deleting tableflow source cluster: %w", err)
	}
	return resp, nil
}
