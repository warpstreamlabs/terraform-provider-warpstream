resource "warpstream_tableflow_cluster" "test" {
  name = "vcn_test"
  tier = "dev"
}

resource "warpstream_tableflow_cluster_defaults" "example" {
  virtual_cluster_id = warpstream_tableflow_cluster.test.id

  destination_bucket_url = "s3://my-bucket?region=us-east-1"

  bigquery_project_id = "my-project"
  bigquery_dataset_id = "my_dataset"
}
