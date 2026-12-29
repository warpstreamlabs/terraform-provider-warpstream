package tests

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const tableFlowClusterDefaultsResourceName = "warpstream_tableflow_cluster_defaults.test"

func testTableFlowClusterDefaults(vcNameSuffix, attributes string) string {
	return testTableFlowResource(vcNameSuffix) + fmt.Sprintf(`
resource "warpstream_pipeline" "test" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id
  name               = "test_pipeline"
  state              = "running"
  type               = "tableflow"
  configuration_yaml = "source_clusters: []"

  # The cluster defaults resource also writes to the pipeline configuration.
  lifecycle {
    ignore_changes = [configuration_yaml]
  }
}

resource "warpstream_tableflow_cluster_defaults" "test" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id
  %s

  depends_on = [warpstream_pipeline.test]
}`, attributes)
}

func TestAccTableFlowClusterDefaultsResource(t *testing.T) {
	const (
		bucket   = `destination_bucket_url = "s3://my-bucket?region=us-east-1"`
		bigQuery = `
  bigquery_project_id = "my-project"
  bigquery_dataset_id = "my_dataset"`
	)
	suffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(tableFlowClusterDefaultsResourceName, plancheck.ResourceActionUpdate),
			// Ensures that the pipeline does not try to revert the changes made by the cluster defaults.
			plancheck.ExpectResourceAction("warpstream_pipeline.test", plancheck.ResourceActionNoop),
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with only some of the defaults
			{
				Config: testTableFlowClusterDefaults(suffix, bigQuery),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(tableFlowClusterDefaultsResourceName, "id", "warpstream_tableflow_cluster.test", "id"),
					resource.TestCheckResourceAttr(tableFlowClusterDefaultsResourceName, "bigquery_project_id", "my-project"),
					resource.TestCheckNoResourceAttr(tableFlowClusterDefaultsResourceName, "destination_bucket_url"),
				),
			},
			// Set the bucket
			{
				Config:           testTableFlowClusterDefaults(suffix, bucket+bigQuery),
				ConfigPlanChecks: update,
				Check:            resource.TestCheckResourceAttr(tableFlowClusterDefaultsResourceName, "destination_bucket_url", "s3://my-bucket?region=us-east-1"),
			},
			// Import
			{
				ResourceName:      tableFlowClusterDefaultsResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Removing the BigQuery defaults unsets them. The refresh after the apply fails the test if they are still set.
			{
				Config:           testTableFlowClusterDefaults(suffix, bucket),
				ConfigPlanChecks: update,
				Check:            resource.TestCheckNoResourceAttr(tableFlowClusterDefaultsResourceName, "bigquery_project_id"),
			},
			// The bucket cannot be changed
			{
				Config:      testTableFlowClusterDefaults(suffix, `destination_bucket_url = "s3://other-bucket?region=us-east-1"`),
				ExpectError: regexp.MustCompile(`cannot\s+be\s+changed`),
			},
		},
	})
}

func TestAccTableFlowClusterDefaultsResourceInvalidBucketURL(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testTableFlowClusterDefaults(suffix, `destination_bucket_url = "s3://my-bucket/?region=us-east-1"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`trailing\s+slash`),
			},
		},
	})
}
