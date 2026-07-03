// Copyright BauWatch Technology B.V. 2026
// SPDX-License-Identifier: MPL-2.0

package provider_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"

	"github.com/BauWatch/terraform-provider-consistent-hash/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const (
	providerConfig = "provider \"consistent-hash\" {}\n"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"consistent-hash": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func TestConsistentHashFunction_Known(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_8_0),
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testSource([]string{"1,", "2", "3", "4"}, "1", 4, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckOutput("test", "2"),
				),
			},
		},
	})
}

func testSource(buckets []string, key string, partitions int, replication int) string {
	buf := &bytes.Buffer{}
	_ = json.NewEncoder(buf).Encode(buckets)

	return providerConfig + `
        output "test" {
				value = provider::consistent-hash::consistenthash(` + fmt.Sprintf("%s, %s, %d, %d", buf.String(), strconv.Quote(key), partitions, replication) + `)
        }
        `
}
