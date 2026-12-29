package tests

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/api"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/utils"
)

const tableFlowTableResourceName = "warpstream_tableflow_table.test"

func testTableFlowTable(vcNameSuffix, attributeTopic, yamlTopic string, paused bool) string {
	return testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-a", 9092) + fmt.Sprintf(`
resource "warpstream_tableflow_cluster_defaults" "test" {
  virtual_cluster_id     = warpstream_tableflow_cluster.test.id
  destination_bucket_url = "s3://my-bucket?region=us-east-1"

  depends_on = [warpstream_pipeline.test]
}

resource "warpstream_tableflow_table" "test" {
  virtual_cluster_id  = warpstream_tableflow_cluster.test.id
  source_cluster_name = warpstream_tableflow_source_cluster.test.name
  source_topic        = "%s"
  configuration_yaml = yamlencode({
    source_cluster_name = "source-a"
    source_topic        = "%s"
    source_format       = "json"
    schema_mode         = "inline"
    paused              = %t
    input_schema = jsonencode({
      type       = "object"
      properties = { order_id = { type = "string" } }
    })
    schema = {
      fields = [
        { name = "order_id", type = "string" },
      ]
    }
  })

  depends_on = [warpstream_tableflow_cluster_defaults.test]
}`, attributeTopic, yamlTopic, paused)
}

func testExpectTableFlowTableAction(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(tableFlowTableResourceName, action),
		},
	}
}

func TestAccTableFlowTableResource(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create
			{
				Config: testTableFlowTable(vcNameSuffix, "orders", "orders", false),
				Check:  utils.TestCheckResourceAttrEndsWith(tableFlowTableResourceName, "id", "/source-a/orders"),
			},
			// The API returns what was written, so there is nothing to change
			{
				Config: testTableFlowTable(vcNameSuffix, "orders", "orders", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Update in place
			{
				Config:           testTableFlowTable(vcNameSuffix, "orders", "orders", true),
				ConfigPlanChecks: testExpectTableFlowTableAction(plancheck.ResourceActionUpdate),
			},
			// Import
			{
				ResourceName:      tableFlowTableResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The YAML returned by the API is equivalent but formatted differently.
				ImportStateVerifyIgnore: []string{"configuration_yaml"},
			},
			// Changing the topic replaces the table
			{
				Config:           testTableFlowTable(vcNameSuffix, "payments", "payments", true),
				ConfigPlanChecks: testExpectTableFlowTableAction(plancheck.ResourceActionReplace),
				Check:            utils.TestCheckResourceAttrEndsWith(tableFlowTableResourceName, "id", "/source-a/payments"),
			},
		},
	})
}

func TestAccTableFlowTableResourceDeletePlan(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testTableFlowTable(vcNameSuffix, "orders", "orders", false),
			},
			// Delete it outside of Terraform => it should be planned for creation
			{
				PreConfig: func() {
					client, err := api.NewClientDefault()
					require.NoError(t, err)

					virtualCluster, err := client.FindVirtualCluster(fmt.Sprintf("vcn_dl_test_%s", vcNameSuffix))
					require.NoError(t, err)

					tableUUID, found, err := client.FindTableFlowTableUUID(context.Background(), virtualCluster.ID, "source-a", "orders")
					require.NoError(t, err)
					require.True(t, found)

					_, err = client.DeleteTableFlowTable(context.Background(), api.HTTPDeleteDLTableRequest{
						VirtualClusterID: virtualCluster.ID,
						TableUUID:        tableUUID,
					})
					require.NoError(t, err)
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				RefreshState:       true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tableFlowTableResourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccTableFlowTableResourceTopicMismatch(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testTableFlowTable(vcNameSuffix, "orders", "payments", false),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must\s+match\s+the\s+source_topic`),
			},
		},
	})
}
