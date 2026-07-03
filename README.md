# Terraform ConsistentHash provider

_This template repository is built on the [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework). The template repository built on the [Terraform Plugin SDK](https://github.com/hashicorp/terraform-plugin-sdk) can be found at [terraform-provider-scaffolding](https://github.com/hashicorp/terraform-provider-scaffolding). See [Which SDK Should I Use?](https://developer.hashicorp.com/terraform/plugin/framework-benefits) in the Terraform documentation for additional information._

This repository contains a Terraform Provider for a Consistent Hash implementation to evenly distribute keys amongst buckets.

- Examples (`examples/`) and generated documentation (`docs/`),

```tf
terraform {
  required_version = ">= 1.8"

  required_providers {
    consistent-hash = {
      source  = "hashicorp.com/bauwatch/consistent-hash"
      version = "*"
    }
  }
}

provider "consistent-hash" {}

output "key" {
  value = provider::consistent-hash::consistenthash(["1", "2", "3"], "test", 1, 1)
}
```
