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

const tableFlowSourceClusterResourceName = "warpstream_tableflow_source_cluster.test"

func testTableFlowSourceCluster(vcNameSuffix, attributeName, yamlName string, port int) string {
	return testTableFlowResource(vcNameSuffix) + fmt.Sprintf(`
resource "warpstream_pipeline" "test" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id
  name               = "test_pipeline"
  state              = "running"
  type               = "tableflow"
  configuration_yaml = "source_clusters: []"

  # The source cluster resource also writes to the pipeline configuration.
  lifecycle {
    ignore_changes = [configuration_yaml]
  }
}

resource "warpstream_tableflow_source_cluster" "test" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id
  name               = "%s"
  configuration_yaml = yamlencode({
    name = "%s"
    bootstrap_brokers = [
      {
        hostname = "localhost"
        port     = %d
      }
    ]
    credentials = {
      sasl_mechanism    = "plain"
      sasl_username_env = "SOURCE_CLUSTER_USERNAME"
      sasl_password_env = "SOURCE_CLUSTER_PASSWORD"
      use_tls           = true
    }
  })

  depends_on = [warpstream_pipeline.test]
}`, attributeName, yamlName, port)
}

func testExpectTableFlowSourceClusterAction(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(tableFlowSourceClusterResourceName, action),
			// Ensures that the pipeline does not try to revert the changes made by the source cluster.
			plancheck.ExpectResourceAction("warpstream_pipeline.test", plancheck.ResourceActionNoop),
		},
	}
}

func TestAccTableFlowSourceClusterResource(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create
			{
				Config: testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-a", 9092),
				Check: resource.ComposeAggregateTestCheckFunc(
					utils.TestCheckResourceAttrStartsWith(tableFlowSourceClusterResourceName, "id", "vci_dl_"),
					utils.TestCheckResourceAttrEndsWith(tableFlowSourceClusterResourceName, "id", "/source-a"),
					resource.TestCheckResourceAttr(tableFlowSourceClusterResourceName, "name", "source-a"),
				),
			},
			// The API returns what was written, so there is nothing to change
			{
				Config: testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-a", 9092),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Update in place
			{
				Config:           testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-a", 9093),
				ConfigPlanChecks: testExpectTableFlowSourceClusterAction(plancheck.ResourceActionUpdate),
				Check: utils.TestCheckResourceAttrMatchesRegex(
					tableFlowSourceClusterResourceName, "configuration_yaml", "9093",
				),
			},
			// Import
			{
				ResourceName:      tableFlowSourceClusterResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The YAML returned by the API is equivalent but formatted differently.
				ImportStateVerifyIgnore: []string{"configuration_yaml"},
			},
			// Changing the name replaces the source cluster
			{
				Config:           testTableFlowSourceCluster(vcNameSuffix, "source-b", "source-b", 9093),
				ConfigPlanChecks: testExpectTableFlowSourceClusterAction(plancheck.ResourceActionReplace),
				Check:            utils.TestCheckResourceAttrEndsWith(tableFlowSourceClusterResourceName, "id", "/source-b"),
			},
		},
	})
}

func TestAccTableFlowSourceClusterResourceDeletePlan(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-a", 9092),
			},
			// Delete it outside of Terraform => it should be planned for creation
			{
				PreConfig: func() {
					client, err := api.NewClientDefault()
					require.NoError(t, err)

					virtualCluster, err := client.FindVirtualCluster(fmt.Sprintf("vcn_dl_test_%s", vcNameSuffix))
					require.NoError(t, err)

					_, err = client.DeleteTableFlowSourceCluster(context.Background(), api.HTTPDeleteDLSourceClusterRequest{
						VirtualClusterID:  virtualCluster.ID,
						SourceClusterName: "source-a",
					})
					require.NoError(t, err)
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				RefreshState:       true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tableFlowSourceClusterResourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccTableFlowSourceClusterResourceNameMismatch(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testTableFlowSourceCluster(vcNameSuffix, "source-a", "source-b", 9092),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must\s+match\s+the\s+name`),
			},
		},
	})
}
