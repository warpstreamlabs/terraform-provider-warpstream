resource "warpstream_tableflow_cluster" "test" {
  name = "vcn_test"
  tier = "dev"
}

resource "warpstream_tableflow_schema_registry" "example" {
  name               = "my-schema-registry"
  virtual_cluster_id = warpstream_tableflow_cluster.test.id

  configuration_yaml = yamlencode({
    name = "my-schema-registry"
    url  = "https://schema-registry.example.com:9094"
    credentials = {
      username_env = "SCHEMA_REGISTRY_USERNAME"
      password_env = "SCHEMA_REGISTRY_PASSWORD"
    }
  })
}
