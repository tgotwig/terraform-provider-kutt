package provider

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tgotwig/terraform-provider-kutt/internal/api"
)

var _ resource.Resource = (*linkResource)(nil)
var _ resource.ResourceWithConfigure = (*linkResource)(nil)
var _ resource.ResourceWithImportState = (*linkResource)(nil)

type linkResource struct{ client *api.Client }

type linkResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Target         types.String `tfsdk:"target"`
	CustomEndpoint types.String `tfsdk:"custom_endpoint"`
	Address        types.String `tfsdk:"address"`
	Description    types.String `tfsdk:"description"`
	ExpireIn       types.String `tfsdk:"expire_in"`
	Password       types.String `tfsdk:"password"`
	Domain         types.String `tfsdk:"domain"`
	Link           types.String `tfsdk:"link"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
	VisitCount     types.Int64  `tfsdk:"visit_count"`
}

func newLinkResource() resource.Resource { return &linkResource{} }

func (r *linkResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_link"
}

func (r *linkResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":     schema.StringAttribute{Computed: true, Description: "Kutt link UUID."},
		"target": schema.StringAttribute{Required: true, Description: "Destination URL."},
		"custom_endpoint": schema.StringAttribute{
			Optional:      true,
			Description:   "Part of the short link after the domain, for example docs in https://kutt.it/docs. Omit to let Kutt generate one. Removing an existing custom endpoint replaces the link.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(stringRemovedRequiresReplacement, "Replaces the link when its custom endpoint is removed.", "Replaces the link when its custom endpoint is removed because Kutt cannot clear a custom endpoint through its API.")},
		},
		"address": schema.StringAttribute{Computed: true, Description: "Short-link path generated or assigned by Kutt."},
		"description": schema.StringAttribute{
			Optional:      true,
			Description:   "Optional link description. Removing an existing description replaces the link because Kutt cannot clear it through the API.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(stringRemovedRequiresReplacement, "Replaces the link when its description is removed.", "Replaces the link when its description is removed because Kutt cannot clear a description through its API.")},
		},
		"expire_in": schema.StringAttribute{
			Optional:      true,
			Description:   "Expiration duration accepted by Kutt, for example 2 hours or 7 days. Removing an existing expiration replaces the link because Kutt cannot clear it through the API.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(expirationRemovedRequiresReplacement, "Replaces the link when its expiration is removed.", "Replaces the link when its expiration is removed because Kutt cannot clear an expiration through its API.")},
		},
		"password":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Optional password protecting the link."},
		"domain":      schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "Custom domain already registered to this Kutt user. Changing it replaces the link."},
		"link":        schema.StringAttribute{Computed: true, Description: "Full shortened URL."},
		"created_at":  schema.StringAttribute{Computed: true},
		"updated_at":  schema.StringAttribute{Computed: true},
		"visit_count": schema.Int64Attribute{Computed: true},
	}}
}

func expirationRemovedRequiresReplacement(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = (req.PlanValue.IsNull() || req.PlanValue.ValueString() == "") && !req.StateValue.IsNull()
}

func stringRemovedRequiresReplacement(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = (req.PlanValue.IsNull() || req.PlanValue.ValueString() == "") && !req.StateValue.IsNull()
}

func (r *linkResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *linkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model linkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input := map[string]any{"target": model.Target.ValueString()}
	putOptional(input, "customurl", model.CustomEndpoint)
	putOptional(input, "description", model.Description)
	putOptional(input, "expire_in", model.ExpireIn)
	putOptional(input, "password", model.Password)
	putOptional(input, "domain", model.Domain)
	link, err := r.client.CreateLink(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Kutt link", err.Error())
		return
	}
	if link.ID == "" {
		resp.Diagnostics.AddError("Invalid Kutt response", "The create-link response did not contain a link UUID.")
		return
	}
	modelFromAPI(&model, link)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *linkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model linkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	link, err := r.client.GetLink(ctx, model.ID.ValueString())
	if errors.Is(err, api.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kutt link", err.Error())
		return
	}
	modelFromAPI(&model, link)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *linkResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state linkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !linkUpdateNeeded(plan, state) {
		preserveComputedLinkState(&plan, state)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	input := map[string]any{"target": plan.Target.ValueString()}
	putOptional(input, "address", plan.CustomEndpoint)
	putOptional(input, "description", plan.Description)
	if !plan.ExpireIn.Equal(state.ExpireIn) {
		if plan.ExpireIn.IsNull() || plan.ExpireIn.ValueString() == "" {
			resp.Diagnostics.AddError("Cannot clear link expiration", "Kutt does not support removing an expiration from an existing link. Replace the resource to remove its expiration.")
			return
		}
		putOptional(input, "expire_in", plan.ExpireIn)
	}
	if !plan.Password.Equal(state.Password) {
		if plan.Password.IsNull() || plan.Password.ValueString() == "" {
			input["password"] = ""
		} else {
			input["password"] = plan.Password.ValueString()
		}
	}
	link, err := r.client.UpdateLink(ctx, state.ID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Kutt link", err.Error())
		return
	}
	modelFromAPI(&plan, link)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func linkUpdateNeeded(plan, state linkResourceModel) bool {
	if plan.Target.IsNull() || plan.Target.IsUnknown() || state.Target.IsNull() || state.Target.IsUnknown() ||
		!targetsEquivalentToKutt(plan.Target.ValueString(), state.Target.ValueString()) {
		return true
	}
	if plan.CustomEndpoint.IsUnknown() || plan.Description.IsUnknown() {
		return true
	}
	if !plan.CustomEndpoint.IsNull() && plan.CustomEndpoint.ValueString() != "" &&
		(state.Address.IsNull() || state.Address.IsUnknown() || plan.CustomEndpoint.ValueString() != state.Address.ValueString()) {
		return true
	}
	if !plan.Description.IsNull() && plan.Description.ValueString() != "" &&
		(state.Description.IsNull() || state.Description.IsUnknown() || plan.Description.ValueString() != state.Description.ValueString()) {
		return true
	}
	return !plan.ExpireIn.Equal(state.ExpireIn) || !plan.Password.Equal(state.Password)
}

func preserveComputedLinkState(plan *linkResourceModel, state linkResourceModel) {
	plan.ID = state.ID
	plan.Address = state.Address
	plan.Link = state.Link
	plan.CreatedAt = state.CreatedAt
	plan.UpdatedAt = state.UpdatedAt
	plan.VisitCount = state.VisitCount
}

func (r *linkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model linkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteLink(ctx, model.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting Kutt link", err.Error())
	}
}

func (r *linkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func putOptional(input map[string]any, key string, value types.String) {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		input[key] = value.ValueString()
	}
}

func modelFromAPI(model *linkResourceModel, link api.Link) {
	model.ID = types.StringValue(link.ID)
	model.Address = types.StringValue(link.Address)
	if !model.CustomEndpoint.IsNull() && model.CustomEndpoint.ValueString() != "" && strings.TrimSpace(model.CustomEndpoint.ValueString()) != link.Address {
		model.CustomEndpoint = types.StringValue(link.Address)
	}
	if model.Target.IsNull() || !targetsEquivalentToKutt(model.Target.ValueString(), link.Target) {
		model.Target = types.StringValue(link.Target)
	}
	if link.Description == "" && (model.Description.IsNull() || strings.TrimSpace(model.Description.ValueString()) != "") {
		model.Description = types.StringNull()
	} else if link.Description != "" && (model.Description.IsNull() || strings.TrimSpace(model.Description.ValueString()) != link.Description) {
		model.Description = types.StringValue(link.Description)
	}
	if link.Domain == "" {
		model.Domain = types.StringNull()
	} else if model.Domain.IsNull() || !strings.EqualFold(model.Domain.ValueString(), link.Domain) {
		model.Domain = types.StringValue(link.Domain)
	}
	model.Link = types.StringValue(link.Link)
	model.CreatedAt = types.StringValue(link.CreatedAt)
	model.UpdatedAt = types.StringValue(link.UpdatedAt)
	model.VisitCount = types.Int64Value(link.VisitCount)
	if !link.Password && (model.Password.IsNull() || model.Password.ValueString() != "") {
		model.Password = types.StringNull()
	}
}

var kuttTargetProtocol = regexp.MustCompile(`^\w+:|^//`)

func targetsEquivalentToKutt(configured, remote string) bool {
	configured = strings.TrimSpace(configured)
	return configured == remote || (!kuttTargetProtocol.MatchString(configured) && "http://"+configured == remote)
}
