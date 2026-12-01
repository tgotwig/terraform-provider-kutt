package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tgotwig/terraform-provider-kutt/internal/api"
)

var _ datasource.DataSource = (*userDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*userDataSource)(nil)

type userDataSource struct{ client *api.Client }

type userDataSourceModel struct {
	Email   types.String `tfsdk:"email"`
	Domains types.List   `tfsdk:"domains"`
}

func newUserDataSource() datasource.DataSource { return &userDataSource{} }

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"email":   schema.StringAttribute{Computed: true, Description: "Email address associated with the configured API key."},
		"domains": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Custom domain hostnames registered to the user."},
	}}
}

func (d *userDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *userDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	user, err := d.client.GetUser(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kutt user", err.Error())
		return
	}
	domains := make([]string, 0, len(user.Domains))
	for _, domain := range user.Domains {
		domains = append(domains, domain.Address)
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, domains)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model := userDataSourceModel{Email: types.StringValue(user.Email), Domains: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
