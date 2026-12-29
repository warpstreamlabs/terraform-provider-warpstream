package api

import (
	"context"
	"fmt"
)

type HTTPGetDLTableConfigRequest struct {
	VirtualClusterID  string `json:"virtual_cluster_id"`
	SourceClusterName string `json:"source_cluster_name"`
	SourceTopic       string `json:"source_topic"`
}

type HTTPGetDLTableConfigResponse struct {
	YAML string `json:"yaml"`
}

type HTTPCreateDLTableRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
	NewYAML          string `json:"new_yaml"`
}

type HTTPCreateDLTableResponse struct{}

type HTTPUpdateDLTableRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
	TableUUID        string `json:"table_uuid"`
	NewYAML          string `json:"new_yaml"`
}

type HTTPUpdateDLTableResponse struct{}

type HTTPDeleteDLTableRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
	TableUUID        string `json:"table_uuid"`
}

type HTTPDeleteDLTableResponse struct{}

type HTTPListDLTablesRequest struct {
	VirtualClusterID string `json:"virtual_cluster_id"`
}

type HTTPListDLTablesResponse struct {
	Tables []HTTPDLTable `json:"tables"`
}

type HTTPDLTable struct {
	TableUUID         string `json:"table_uuid"`
	SourceClusterName string `json:"source_cluster_name"`
	SourceTopic       string `json:"source_stream_name"`
}

func (c *Client) GetTableFlowTableConfig(ctx context.Context, req HTTPGetDLTableConfigRequest) (HTTPGetDLTableConfigResponse, error) {
	resp := HTTPGetDLTableConfigResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/get_table_config", &resp); err != nil {
		return HTTPGetDLTableConfigResponse{}, fmt.Errorf("error getting tableflow table config: %w", err)
	}
	return resp, nil
}

func (c *Client) CreateTableFlowTable(ctx context.Context, req HTTPCreateDLTableRequest) (HTTPCreateDLTableResponse, error) {
	resp := HTTPCreateDLTableResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/create_table", &resp); err != nil {
		return HTTPCreateDLTableResponse{}, fmt.Errorf("error creating tableflow table: %w", err)
	}
	return resp, nil
}

func (c *Client) UpdateTableFlowTable(ctx context.Context, req HTTPUpdateDLTableRequest) (HTTPUpdateDLTableResponse, error) {
	resp := HTTPUpdateDLTableResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/update_table", &resp); err != nil {
		return HTTPUpdateDLTableResponse{}, fmt.Errorf("error updating tableflow table: %w", err)
	}
	return resp, nil
}

func (c *Client) DeleteTableFlowTable(ctx context.Context, req HTTPDeleteDLTableRequest) (HTTPDeleteDLTableResponse, error) {
	resp := HTTPDeleteDLTableResponse{}
	if err := c.doJSONHTTP(ctx, req, "tableflow/delete_table", &resp); err != nil {
		return HTTPDeleteDLTableResponse{}, fmt.Errorf("error deleting tableflow table: %w", err)
	}
	return resp, nil
}

func (c *Client) FindTableFlowTableUUID(ctx context.Context, virtualClusterID, sourceClusterName, sourceTopic string) (string, bool, error) {
	resp := HTTPListDLTablesResponse{}
	if err := c.doJSONHTTP(ctx, HTTPListDLTablesRequest{VirtualClusterID: virtualClusterID}, "tableflow/list_tables", &resp); err != nil {
		return "", false, fmt.Errorf("error listing tableflow tables: %w", err)
	}
	for _, table := range resp.Tables {
		if table.SourceClusterName == sourceClusterName && table.SourceTopic == sourceTopic {
			return table.TableUUID, true, nil
		}
	}
	return "", false, nil
}
