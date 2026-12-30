package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/utils"
)

type TableFlowTable struct {
	ID                types.String    `tfsdk:"id"`
	VirtualClusterID  types.String    `tfsdk:"virtual_cluster_id"`
	SourceClusterName types.String    `tfsdk:"source_cluster_name"`
	SourceTopic       types.String    `tfsdk:"source_topic"`
	ConfigurationYAML utils.YamlValue `tfsdk:"configuration_yaml"`
}
