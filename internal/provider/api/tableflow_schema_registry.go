package api

import (
	"context"
	"fmt"
)

type HTTPGetDLSchemaRegistryRequest struct {
	VirtualClusterID   string `json:"virtual_cluster_id"`
	SchemaRegistryName string `json:"schema_registry_name"`
}

type HTTPGetDLSchemaRegistryResponse struct {
	YAML string `json:"yaml"`
}

type HTTPCreateDLSchemaRegistryRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
	NewYAML          string `json:"new_yaml"`
}

type HTTPCreateDLSchemaRegistryResponse struct{}

type HTTPUpdateDLSchemaRegistryRequest struct {
	VirtualClusterID   string `json:"virtual_cluster_id"`
	SchemaRegistryName string `json:"schema_registry_name"`
	NewYAML            string `json:"new_yaml"`
}

type HTTPUpdateDLSchemaRegistryResponse struct{}

type HTTPDeleteDLSchemaRegistryRequest struct {
	VirtualClusterID   string `json:"virtual_cluster_id"`
	SchemaRegistryName string `json:"schema_registry_name"`
}

type HTTPDeleteDLSchemaRegistryResponse struct{}

func (c *Client) GetTableFlowSchemaRegistry(ctx context.Context, req HTTPGetDLSchemaRegistryRequest) (HTTPGetDLSchemaRegistryResponse, error) {
	resp := HTTPGetDLSchemaRegistryResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/get_schema_registry", &resp); err != nil {
		return HTTPGetDLSchemaRegistryResponse{}, fmt.Errorf("error getting tableflow schema registry: %w", err)
	}
	return resp, nil
}

func (c *Client) CreateTableFlowSchemaRegistry(ctx context.Context, req HTTPCreateDLSchemaRegistryRequest) (HTTPCreateDLSchemaRegistryResponse, error) {
	resp := HTTPCreateDLSchemaRegistryResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/create_schema_registry", &resp); err != nil {
		return HTTPCreateDLSchemaRegistryResponse{}, fmt.Errorf("error creating tableflow schema registry: %w", err)
	}
	return resp, nil
}

func (c *Client) UpdateTableFlowSchemaRegistry(ctx context.Context, req HTTPUpdateDLSchemaRegistryRequest) (HTTPUpdateDLSchemaRegistryResponse, error) {
	resp := HTTPUpdateDLSchemaRegistryResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/update_schema_registry", &resp); err != nil {
		return HTTPUpdateDLSchemaRegistryResponse{}, fmt.Errorf("error updating tableflow schema registry: %w", err)
	}
	return resp, nil
}

func (c *Client) DeleteTableFlowSchemaRegistry(ctx context.Context, req HTTPDeleteDLSchemaRegistryRequest) (HTTPDeleteDLSchemaRegistryResponse, error) {
	resp := HTTPDeleteDLSchemaRegistryResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/delete_schema_registry", &resp); err != nil {
		return HTTPDeleteDLSchemaRegistryResponse{}, fmt.Errorf("error deleting tableflow schema registry: %w", err)
	}
	return resp, nil
}
