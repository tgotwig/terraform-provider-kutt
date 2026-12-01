package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tgotwig/terraform-provider-kutt/internal/api"
)

var _ datasource.DataSource = (*linkStatsDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*linkStatsDataSource)(nil)

type linkStatsDataSource struct{ client *api.Client }

type linkStatsDataSourceModel struct {
	LinkID      types.String `tfsdk:"link_id"`
	Address     types.String `tfsdk:"address"`
	Link        types.String `tfsdk:"link"`
	Target      types.String `tfsdk:"target"`
	Description types.String `tfsdk:"description"`
	VisitCount  types.Int64  `tfsdk:"visit_count"`
	StatsJSON   types.String `tfsdk:"stats_json"`
}

func newLinkStatsDataSource() datasource.DataSource { return &linkStatsDataSource{} }

func (d *linkStatsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_link_stats"
}

func (d *linkStatsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"link_id":     schema.StringAttribute{Required: true, Description: "UUID of the Kutt link."},
		"address":     schema.StringAttribute{Computed: true, Description: "Short-link path."},
		"link":        schema.StringAttribute{Computed: true, Description: "Full shortened URL."},
		"target":      schema.StringAttribute{Computed: true, Description: "Destination URL."},
		"description": schema.StringAttribute{Computed: true},
		"visit_count": schema.Int64Attribute{Computed: true},
		"stats_json":  schema.StringAttribute{Computed: true, Description: "Complete Kutt statistics response as JSON."},
	}}
}

func (d *linkStatsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Expected *api.Client, received %T.", req.ProviderData))
		return
	}
	d.client = client
}

func (d *linkStatsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config linkStatsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	link, raw, err := d.client.GetStats(ctx, config.LinkID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kutt link statistics", err.Error())
		return
	}
	model := linkStatsDataSourceModel{
		LinkID: config.LinkID, Address: types.StringValue(link.Address), Link: types.StringValue(link.Link),
		Target: types.StringValue(link.Target), Description: types.StringValue(link.Description),
		VisitCount: types.Int64Value(link.VisitCount), StatsJSON: types.StringValue(string(raw)),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
