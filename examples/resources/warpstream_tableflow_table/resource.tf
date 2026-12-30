resource "warpstream_tableflow_cluster" "test" {
  name = "vcn_test"
  tier = "dev"
}

resource "warpstream_tableflow_cluster_defaults" "example" {
  virtual_cluster_id     = warpstream_tableflow_cluster.test.id
  destination_bucket_url = "s3://my-bucket?region=us-east-1"
}

resource "warpstream_tableflow_source_cluster" "example" {
  name               = "my-source-cluster"
  virtual_cluster_id = warpstream_tableflow_cluster.test.id

  configuration_yaml = yamlencode({
    name = "my-source-cluster"
    bootstrap_brokers = [
      {
        hostname = "kafka.example.com"
        port     = 9092
      }
    ]
  })
}

resource "warpstream_tableflow_table" "example" {
  virtual_cluster_id  = warpstream_tableflow_cluster.test.id
  source_cluster_name = warpstream_tableflow_source_cluster.example.name
  source_topic        = "my-topic"

  configuration_yaml = yamlencode({
    source_cluster_name = warpstream_tableflow_source_cluster.example.name
    source_topic        = "my-topic"
    source_format       = "json"
    schema_mode         = "inline"
    input_schema = jsonencode({
      type = "object"
      properties = {
        field_1 = { type = "string" }
        field_2 = { type = "number" }
      }
    })
    schema = {
      fields = [
        { name = "field_1", type = "string" },
        { name = "field_2", type = "double" },
      ]
    }
  })

  # Destroying this resource deletes the table.
  lifecycle {
    prevent_destroy = true
  }
}
