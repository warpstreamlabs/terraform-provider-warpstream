package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/utils"
)

type TableFlowSchemaRegistry struct {
	ID                 types.String    `tfsdk:"id"`
	VirtualClusterID   types.String    `tfsdk:"virtual_cluster_id"`
	SchemaRegistryName types.String    `tfsdk:"schema_registry_name"`
	ConfigurationYAML  utils.YamlValue `tfsdk:"configuration_yaml"`
}
