package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tgotwig/terraform-provider-kutt/internal/api"
)

var _ provider.Provider = (*kuttProvider)(nil)

type kuttProvider struct {
	version string
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	APIKey   types.String `tfsdk:"api_key"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &kuttProvider{version: version} }
}

func (p *kuttProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "kutt"
	resp.Version = p.version
}

func (p *kuttProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Kutt instance URL. The provider appends /api/v2 unless that path is already present.",
			},
			"api_key": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "Kutt API key sent in the X-API-KEY header.",
			},
		},
	}
}

func (p *kuttProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Endpoint.IsUnknown() || config.APIKey.IsUnknown() {
		resp.Diagnostics.AddError("Unknown provider configuration", "The Kutt endpoint and API key must be known during provider configuration.")
		return
	}
	endpoint := config.Endpoint.ValueString()
	if config.Endpoint.IsNull() {
		endpoint = "https://kutt.to"
	}
	client, err := api.NewClient(endpoint, config.APIKey.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid Kutt provider configuration", err.Error())
		return
	}
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *kuttProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newLinkResource, newDomainResource}
}

func (p *kuttProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newUserDataSource, newLinkStatsDataSource}
}
