package provider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tgotwig/terraform-provider-kutt/internal/api"
)

var _ resource.Resource = (*domainResource)(nil)
var _ resource.ResourceWithConfigure = (*domainResource)(nil)
var _ resource.ResourceWithImportState = (*domainResource)(nil)

type domainResource struct{ client *api.Client }

type domainResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Address   types.String `tfsdk:"address"`
	Homepage  types.String `tfsdk:"homepage"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func newDomainResource() resource.Resource { return &domainResource{} }

func (r *domainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *domainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":         schema.StringAttribute{Computed: true, Description: "Kutt domain UUID."},
		"address":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "Custom domain hostname, such as links.example.com."},
		"homepage":   schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "Optional URL to redirect the domain homepage to."},
		"created_at": schema.StringAttribute{Computed: true},
		"updated_at": schema.StringAttribute{Computed: true},
	}}
}

func (r *domainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Expected *api.Client, received %T.", req.ProviderData))
		return
	}
	r.client = client
}

func (r *domainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model domainResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !canonicalDomainHostname(model.Address.ValueString()) {
		resp.Diagnostics.AddError("Invalid Kutt domain hostname", "Use a lowercase hostname without a scheme, path, or www prefix, for example links.example.com.")
		return
	}
	if !model.Homepage.IsNull() && (model.Homepage.ValueString() == "" || !kuttTargetProtocol.MatchString(model.Homepage.ValueString()) || strings.HasPrefix(model.Homepage.ValueString(), "//")) {
		resp.Diagnostics.AddError("Invalid Kutt domain homepage", "Use a non-empty URL with an explicit scheme, such as https://example.com.")
		return
	}
	input := map[string]any{"address": model.Address.ValueString()}
	putOptional(input, "homepage", model.Homepage)
	domain, err := r.client.CreateDomain(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Kutt domain", err.Error())
		return
	}
	if domain.ID == "" {
		resp.Diagnostics.AddError("Invalid Kutt response", "The create-domain response did not contain a domain UUID.")
		return
	}
	model.ID = types.StringValue(domain.ID)
	if model.Homepage.IsNull() {
		model.Homepage = types.StringValue(domain.Homepage)
	}
	model.CreatedAt = types.StringValue(domain.CreatedAt)
	model.UpdatedAt = types.StringValue(domain.UpdatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func canonicalDomainHostname(value string) bool {
	if value == "" || value != strings.TrimSpace(value) || value != strings.ToLower(value) || strings.HasPrefix(value, "www.") || strings.ContainsAny(value, ":/?#") {
		return false
	}
	parsed, err := url.Parse("http://" + value)
	return err == nil && parsed.Hostname() == value && parsed.Path == ""
}

func (r *domainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model domainResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	user, err := r.client.GetUser(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kutt domain", err.Error())
		return
	}
	for _, domain := range user.Domains {
		if domain.ID == model.ID.ValueString() {
			model.Address = types.StringValue(domain.Address)
			model.Homepage = types.StringValue(domain.Homepage)
			model.CreatedAt = types.StringValue(domain.CreatedAt)
			model.UpdatedAt = types.StringValue(domain.UpdatedAt)
			resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *domainResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Domain update is not supported", "Kutt does not expose an API to update domains. Terraform replaces the domain when address or homepage changes.")
}

func (r *domainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model domainResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteDomain(ctx, model.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting Kutt domain", err.Error())
	}
}

func (r *domainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
