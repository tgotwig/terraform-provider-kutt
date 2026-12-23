package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestProviderSchemasValidate(t *testing.T) {
	ctx := context.Background()
	instance := New("test")()
	var providerSchema provider.SchemaResponse
	instance.Schema(ctx, provider.SchemaRequest{}, &providerSchema)
	if diags := providerSchema.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("provider schema is invalid: %v", diags)
	}

	for _, factory := range instance.Resources(ctx) {
		resourceInstance := factory()
		var metadata resource.MetadataResponse
		resourceInstance.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "kutt"}, &metadata)
		var response resource.SchemaResponse
		resourceInstance.Schema(ctx, resource.SchemaRequest{}, &response)
		if diags := response.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Errorf("resource %s schema is invalid: %v", metadata.TypeName, diags)
		}
	}

	for _, factory := range instance.DataSources(ctx) {
		dataSourceInstance := factory()
		var metadata datasource.MetadataResponse
		dataSourceInstance.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "kutt"}, &metadata)
		var response datasource.SchemaResponse
		dataSourceInstance.Schema(ctx, datasource.SchemaRequest{}, &response)
		if diags := response.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Errorf("data source %s schema is invalid: %v", metadata.TypeName, diags)
		}
	}
}

func TestRemovalPlanModifiers(t *testing.T) {
	ctx := context.Background()
	request := planmodifier.StringRequest{
		PlanValue:  types.StringNull(),
		StateValue: types.StringValue("30 days"),
	}
	var expirationResponse stringplanmodifier.RequiresReplaceIfFuncResponse
	expirationRemovedRequiresReplacement(ctx, request, &expirationResponse)
	if !expirationResponse.RequiresReplace {
		t.Fatal("removing an expiration should replace the link")
	}

	request.PlanValue = types.StringValue("60 days")
	expirationResponse = stringplanmodifier.RequiresReplaceIfFuncResponse{}
	expirationRemovedRequiresReplacement(ctx, request, &expirationResponse)
	if expirationResponse.RequiresReplace {
		t.Fatal("changing an expiration duration should update the link, not replace it")
	}
}

func TestLinkUpdateNeededForImportedCustomEndpoint(t *testing.T) {
	state := linkResourceModel{
		ID:          types.StringValue("link-id"),
		Target:      types.StringValue("https://example.com"),
		Address:     types.StringValue("existing-path"),
		Link:        types.StringValue("https://kutt.example/existing-path"),
		CreatedAt:   types.StringValue("created"),
		UpdatedAt:   types.StringValue("updated"),
		VisitCount:  types.Int64Value(4),
		Description: types.StringNull(),
		ExpireIn:    types.StringNull(),
		Password:    types.StringNull(),
		Domain:      types.StringNull(),
	}
	plan := state
	plan.CustomEndpoint = types.StringValue("existing-path")

	if linkUpdateNeeded(plan, state) {
		t.Fatal("matching imported target and short path should not call the Kutt API")
	}

	plan.ID = types.StringUnknown()
	plan.Address = types.StringUnknown()
	plan.Link = types.StringUnknown()
	plan.CreatedAt = types.StringUnknown()
	plan.UpdatedAt = types.StringUnknown()
	plan.VisitCount = types.Int64Unknown()
	preserveComputedLinkState(&plan, state)
	if !plan.ID.Equal(state.ID) || !plan.Address.Equal(state.Address) || !plan.Link.Equal(state.Link) ||
		!plan.CreatedAt.Equal(state.CreatedAt) || !plan.UpdatedAt.Equal(state.UpdatedAt) || !plan.VisitCount.Equal(state.VisitCount) {
		t.Fatal("no-op update should preserve computed link state")
	}
}

func TestLinkUpdateNeededForChangedTargetOrShortPath(t *testing.T) {
	state := linkResourceModel{
		Target:         types.StringValue("https://example.com"),
		Address:        types.StringValue("existing-path"),
		CustomEndpoint: types.StringNull(),
		ExpireIn:       types.StringNull(),
		Password:       types.StringNull(),
		Domain:         types.StringNull(),
		Description:    types.StringNull(),
	}

	changedTarget := state
	changedTarget.Target = types.StringValue("https://other.example")
	if !linkUpdateNeeded(changedTarget, state) {
		t.Fatal("a changed target should call the Kutt API")
	}

	changedPath := state
	changedPath.CustomEndpoint = types.StringValue("new-path")
	if !linkUpdateNeeded(changedPath, state) {
		t.Fatal("a changed short path should call the Kutt API")
	}
}

func TestCanonicalLinkTargetAndDomain(t *testing.T) {
	if !targetsEquivalentToKutt("example.com", "http://example.com") {
		t.Fatal("Kutt's default http protocol should be recognized")
	}
	if !targetsEquivalentToKutt("https://example.com", "https://example.com") {
		t.Fatal("an explicit target scheme should be preserved")
	}
	for _, hostname := range []string{"links.example.com", "example.net"} {
		if !canonicalDomainHostname(hostname) {
			t.Errorf("%q should be accepted as a canonical hostname", hostname)
		}
	}
	for _, hostname := range []string{"https://links.example.com", "www.example.com", "Links.example.com", "links.example.com/path"} {
		if canonicalDomainHostname(hostname) {
			t.Errorf("%q should not be accepted as a canonical hostname", hostname)
		}
	}
}
