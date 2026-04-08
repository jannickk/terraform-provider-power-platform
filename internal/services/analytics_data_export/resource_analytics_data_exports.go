// Copyright (c) Microsoft Corporation.
// Licensed under the MIT license.

package analytics_data_export

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/microsoft/terraform-provider-power-platform/internal/api"
	"github.com/microsoft/terraform-provider-power-platform/internal/helpers"
	"github.com/microsoft/terraform-provider-power-platform/internal/services/tenant"
)

var (
	_ resource.Resource                = &AnalyticsExportResource{}
	_ resource.ResourceWithConfigure   = &AnalyticsExportResource{}
	_ resource.ResourceWithImportState = &AnalyticsExportResource{}
)

type AnalyticsExportResource struct {
	helpers.TypeInfo
	analyticsExportClient Client
}

func NewAnalyticsExportResource() resource.Resource {
	return &AnalyticsExportResource{
		TypeInfo: helpers.TypeInfo{
			TypeName: "analytics_data_export",
		},
	}
}

func (r *AnalyticsExportResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	r.ProviderTypeName = req.ProviderTypeName

	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	resp.TypeName = r.FullTypeName()
	tflog.Debug(ctx, fmt.Sprintf("METADATA: %s", resp.TypeName))
}

func (r *AnalyticsExportResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an Analytics Data Export connection. See [documentation](https://learn.microsoft.com/en-us/power-platform/admin/set-up-export-application-insights) for more details.\n\n" +
			"**Note:** This resource is available as **preview**\n\n" +
			"**Known Limitations:** This resource is not supported for with service principal authentication.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the analytics data export",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"source": schema.StringAttribute{
				MarkdownDescription: "The source for the analytics data export (e.g., 'Dataverse', 'PowerApps', 'PowerAutomate')",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environments": schema.ListAttribute{
				MarkdownDescription: "The list of environment IDs configured for analytics data export",
				Required:            true,
				ElementType:         types.StringType,
			},
			"status": schema.ListNestedAttribute{
				MarkdownDescription: "The status information for the analytics data export",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "The name of the status entry",
							Computed:            true,
						},
						"state": schema.StringAttribute{
							MarkdownDescription: "The current state of the analytics component",
							Computed:            true,
						},
						"last_run_on": schema.StringAttribute{
							MarkdownDescription: "The timestamp of the last execution",
							Computed:            true,
						},
						"message": schema.StringAttribute{
							MarkdownDescription: "Any message associated with the status",
							Computed:            true,
						},
					},
				},
			},
			"sink": schema.SingleNestedAttribute{
				MarkdownDescription: "The sink configuration for analytics data",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						MarkdownDescription: "The resource ID of the sink",
						Computed:            true,
					},
					"type": schema.StringAttribute{
						MarkdownDescription: "The type of the sink",
						Optional:            true,
						Computed:            true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"subscription_id": schema.StringAttribute{
						MarkdownDescription: "The Azure subscription ID",
						Optional:            true,
						Computed:            true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"resource_group_name": schema.StringAttribute{
						MarkdownDescription: "The Azure resource group name",
						Optional:            true,
						Computed:            true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"resource_name": schema.StringAttribute{
						MarkdownDescription: "The name of the sink resource",
						Required:            true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"key": schema.StringAttribute{
						MarkdownDescription: "The key for accessing the sink",
						Optional:            true,
						Computed:            true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
							stringplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			"package_name": schema.StringAttribute{
				MarkdownDescription: "The package name for the analytics data",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"scenarios": schema.ListAttribute{
				MarkdownDescription: "The list of scenarios covered by this analytics export",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			"resource_provider": schema.StringAttribute{
				MarkdownDescription: "The resource provider for the analytics data",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ai_type": schema.StringAttribute{
				MarkdownDescription: "The AI type for the analytics data",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *AnalyticsExportResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*api.ProviderClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected ProviderData Type",
			fmt.Sprintf("Expected *api.ProviderClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.analyticsExportClient = NewAnalyticsExportClient(client.Api, tenant.NewTenantClient(client.Api))
}

func (r *AnalyticsExportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	var plan AnalyticsDataResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create Create Dto
	environments := make([]EnvironmentDto, len(plan.Environments))
	for i, env := range plan.Environments {
		environments[i] = EnvironmentDto{
			EnvironmentId: env.ValueString(),
		}
	}

	var scenarios []string
	if !plan.Scenarios.IsNull() && !plan.Scenarios.IsUnknown() {
		scenarios = make([]string, len(plan.Scenarios.Elements()))
		for i, sc := range plan.Scenarios.Elements() {
			scenarios[i] = sc.(types.String).ValueString()
		}
	}

	createDto := AnalyticsDataCreateDto{
		Source:           plan.Source.ValueString(),
		Environments:     environments,
		Sink: SinkDto{
			Type:              plan.Sink.Type.ValueString(),
			SubscriptionId:    plan.Sink.SubscriptionId.ValueString(),
			ResourceGroupName: plan.Sink.ResourceGroupName.ValueString(),
			ResourceName:      plan.Sink.ResourceName.ValueString(),
			Key:               plan.Sink.Key.ValueString(),
		},
		PackageName:      plan.PackageName.ValueString(),
		Scenarios:        scenarios,
		ResourceProvider: plan.ResourceProvider.ValueString(),
	}

	createdExport, err := r.analyticsExportClient.CreateAnalyticsDataExport(ctx, createDto)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Analytics Data Export", err.Error())
		return
	}

	createdModel := convertDtoToResourceModel(ctx, createdExport)
	diags = resp.State.Set(ctx, createdModel)
	resp.Diagnostics.Append(diags...)
}

func (r *AnalyticsExportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	var state AnalyticsDataResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	exports, err := r.analyticsExportClient.GetAnalyticsDataExport(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Analytics Data Exports", err.Error())
		return
	}

	var foundExport *AnalyticsDataDto
	for _, exp := range exports {
		if exp.ID == state.ID.ValueString() {
			val := exp
			foundExport = &val
			break
		}
	}

	if foundExport == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := convertDtoToResourceModel(ctx, foundExport)
	diags = resp.State.Set(ctx, model)
	resp.Diagnostics.Append(diags...)
}

func (r *AnalyticsExportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update not supported", "In-place update is not supported for this resource. All changes should require replacement.")
}

func (r *AnalyticsExportResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	var state AnalyticsDataResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.analyticsExportClient.DeleteAnalyticsDataExport(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting Analytics Data Export", err.Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *AnalyticsExportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctx, exitContext := helpers.EnterRequestContext(ctx, r.TypeInfo, req)
	defer exitContext()

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
