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

const tableFlowSchemaRegistryResourceName = "warpstream_tableflow_schema_registry.test"

func testTableFlowSchemaRegistry(vcNameSuffix, attributeName, yamlName, url string) string {
	return testTableFlowResource(vcNameSuffix) + fmt.Sprintf(`
resource "warpstream_pipeline" "test" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id
  name               = "test_pipeline"
  state              = "running"
  type               = "tableflow"
  configuration_yaml = "source_clusters: []"

  # The schema registry resource also writes to the pipeline configuration.
  lifecycle {
    ignore_changes = [configuration_yaml]
  }
}

resource "warpstream_tableflow_schema_registry" "test" {
  virtual_cluster_id   = warpstream_tableflow_cluster.test.id
  schema_registry_name = "%s"
  configuration_yaml = yamlencode({
    name = "%s"
    url  = "%s"
    credentials = {
      username_env = "SR_USERNAME"
      password_env = "SR_PASSWORD"
    }
  })

  depends_on = [warpstream_pipeline.test]
}`, attributeName, yamlName, url)
}

func testExpectTableFlowSchemaRegistryAction(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(tableFlowSchemaRegistryResourceName, action),
			// Ensures that the pipeline does not try to revert the changes made by the schema registry.
			plancheck.ExpectResourceAction("warpstream_pipeline.test", plancheck.ResourceActionNoop),
		},
	}
}

func TestAccTableFlowSchemaRegistryResource(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create
			{
				Config: testTableFlowSchemaRegistry(vcNameSuffix, "sr-a", "sr-a", "http://localhost:8081"),
				Check: resource.ComposeAggregateTestCheckFunc(
					utils.TestCheckResourceAttrStartsWith(tableFlowSchemaRegistryResourceName, "id", "vci_dl_"),
					utils.TestCheckResourceAttrEndsWith(tableFlowSchemaRegistryResourceName, "id", "/sr-a"),
					resource.TestCheckResourceAttr(tableFlowSchemaRegistryResourceName, "schema_registry_name", "sr-a"),
				),
			},
			// The API returns what was written, so there is nothing to change
			{
				Config: testTableFlowSchemaRegistry(vcNameSuffix, "sr-a", "sr-a", "http://localhost:8081"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Update in place
			{
				Config:           testTableFlowSchemaRegistry(vcNameSuffix, "sr-a", "sr-a", "http://localhost:8082"),
				ConfigPlanChecks: testExpectTableFlowSchemaRegistryAction(plancheck.ResourceActionUpdate),
				Check: utils.TestCheckResourceAttrMatchesRegex(
					tableFlowSchemaRegistryResourceName, "configuration_yaml", "http://localhost:8082",
				),
			},
			// Import
			{
				ResourceName:      tableFlowSchemaRegistryResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The YAML returned by the API is equivalent but formatted differently.
				ImportStateVerifyIgnore: []string{"configuration_yaml"},
			},
			// Changing the name replaces the schema registry
			{
				Config:           testTableFlowSchemaRegistry(vcNameSuffix, "sr-b", "sr-b", "http://localhost:8082"),
				ConfigPlanChecks: testExpectTableFlowSchemaRegistryAction(plancheck.ResourceActionReplace),
				Check:            utils.TestCheckResourceAttrEndsWith(tableFlowSchemaRegistryResourceName, "id", "/sr-b"),
			},
		},
	})
}

func TestAccTableFlowSchemaRegistryResourceDeletePlan(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testTableFlowSchemaRegistry(vcNameSuffix, "sr-a", "sr-a", "http://localhost:8081"),
			},
			// Delete it outside of Terraform => it should be planned for creation
			{
				PreConfig: func() {
					client, err := api.NewClientDefault()
					require.NoError(t, err)

					virtualCluster, err := client.FindVirtualCluster(fmt.Sprintf("vcn_dl_test_%s", vcNameSuffix))
					require.NoError(t, err)

					_, err = client.DeleteTableFlowSchemaRegistry(context.Background(), api.HTTPDeleteDLSchemaRegistryRequest{
						VirtualClusterID:   virtualCluster.ID,
						SchemaRegistryName: "sr-a",
					})
					require.NoError(t, err)
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				RefreshState:       true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tableFlowSchemaRegistryResourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccTableFlowSchemaRegistryResourceNameMismatch(t *testing.T) {
	vcNameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testTableFlowSchemaRegistry(vcNameSuffix, "sr-a", "sr-b", "http://localhost:8081"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must\s+match\s+the\s+schema_registry_name`),
			},
		},
	})
}
