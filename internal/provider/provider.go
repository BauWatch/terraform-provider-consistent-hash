// Copyright BauWatch Technology B.V. 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure ScaffoldingProvider satisfies various provider interfaces.
var (
	_ provider.Provider              = &ConsistentHashProvider{}
	_ provider.ProviderWithFunctions = &ConsistentHashProvider{}
)

// ConsistentHashProvider defines the provider implementation.
type ConsistentHashProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// ConsistentHashProviderModel describes the provider data model.
type ConsistentHashProviderModel struct {
}

func (p *ConsistentHashProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "consistenthash"
	resp.Version = p.version
}

func (p *ConsistentHashProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

func (p *ConsistentHashProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data ConsistentHashProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
}

func (p *ConsistentHashProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{}
}

func (p *ConsistentHashProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}

func (p *ConsistentHashProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{
		NewConsistentHashFunction,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ConsistentHashProvider{
			version: version,
		}
	}
}
