# Copyright BauWatch Technology B.V. 2026
# SPDX-License-Identifier: MPL-2.0

terraform {
  required_version = ">= 1.8"

  required_providers {
    consistent-hash = {
      source = "hashicorp.com/bauwatch/consistent-hash"
    }
  }
}

provider "consistent-hash" {}

output "key" {
  value = provider::consistent-hash::consistenthash(["1", "2", "3"], "test", 1, 1)
}
