resource "warpstream_tableflow_cluster" "test" {
  name = "vcn_test"
  tier = "dev"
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
    credentials = {
      sasl_mechanism    = "plain"
      sasl_username_env = "SOURCE_CLUSTER_USERNAME"
      sasl_password_env = "SOURCE_CLUSTER_PASSWORD"
      use_tls           = true
    }
  })
}
