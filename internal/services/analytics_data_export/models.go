// Copyright (c) Microsoft Corporation.
// Licensed under the MIT license.

package analytics_data_export

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// AnalyticsDataExportModel represents the model for Analytics Data Export.
type AnalyticsDataExportModel struct {
	Exports []AnalyticsDataModel `tfsdk:"exports"`
}

// AnalyticsDataResourceModel represents the model for the analytics data export resource.
type AnalyticsDataResourceModel struct {
	ID               types.String   `tfsdk:"id"`
	Source           types.String   `tfsdk:"source"`
	Environments     []types.String `tfsdk:"environments"`
	Status           types.List     `tfsdk:"status"`
	Sink             SinkModel      `tfsdk:"sink"`
	PackageName      types.String   `tfsdk:"package_name"`
	Scenarios        types.List     `tfsdk:"scenarios"`
	ResourceProvider types.String   `tfsdk:"resource_provider"`
	AiType           types.String   `tfsdk:"ai_type"`
}

// AnalyticsDataModel represents the model for individual Analytics Data entry.
type AnalyticsDataModel struct {
	ID               types.String   `tfsdk:"id"`
	Source           types.String   `tfsdk:"source"`
	Environments     []types.String `tfsdk:"environments"`
	Status           []StatusModel  `tfsdk:"status"`
	Sink             SinkModel      `tfsdk:"sink"`
	PackageName      types.String   `tfsdk:"package_name"`
	Scenarios        []types.String `tfsdk:"scenarios"`
	ResourceProvider types.String   `tfsdk:"resource_provider"`
	AiType           types.String   `tfsdk:"ai_type"`
}

// StatusModel represents the model for Status entry.
type StatusModel struct {
	Name      types.String `tfsdk:"name"`
	State     types.String `tfsdk:"state"`
	LastRunOn types.String `tfsdk:"last_run_on"`
	Message   types.String `tfsdk:"message"`
}

// SinkModel represents the model for Sink configuration.
type SinkModel struct {
	ID                types.String `tfsdk:"id"`
	Type              types.String `tfsdk:"type"`
	SubscriptionId    types.String `tfsdk:"subscription_id"`
	ResourceGroupName types.String `tfsdk:"resource_group_name"`
	ResourceName      types.String `tfsdk:"resource_name"`
	Key               types.String `tfsdk:"key"`
}

// convertDtoToModel converts an AnalyticsDataDto to AnalyticsDataModel.
func convertDtoToModel(dto *AnalyticsDataDto) *AnalyticsDataModel {
	if dto == nil {
		return nil
	}

	// Map environments to just the environment IDs
	environments := make([]types.String, 0, len(dto.Environments))
	for _, env := range dto.Environments {
		environments = append(environments, types.StringValue(env.EnvironmentId))
	}

	// Map status
	status := make([]StatusModel, 0, len(dto.Status))
	for _, s := range dto.Status {
		message := types.StringNull()
		if s.Message != nil {
			message = types.StringValue(*s.Message)
		}
		status = append(status, StatusModel{
			Name:      types.StringValue(s.Name),
			State:     types.StringValue(s.State),
			LastRunOn: types.StringValue(s.LastRunOn),
			Message:   message,
		})
	}

	// Map scenarios
	scenarios := make([]types.String, 0, len(dto.Scenarios))
	for _, s := range dto.Scenarios {
		scenarios = append(scenarios, types.StringValue(s))
	}

	return &AnalyticsDataModel{
		ID:           types.StringValue(dto.ID),
		Source:       types.StringValue(dto.Source),
		Environments: environments,
		Status:       status,
		Sink: SinkModel{
			ID:                types.StringValue(dto.Sink.ID),
			Type:              types.StringValue(dto.Sink.Type),
			SubscriptionId:    types.StringValue(dto.Sink.SubscriptionId),
			ResourceGroupName: types.StringValue(dto.Sink.ResourceGroupName),
			ResourceName:      types.StringValue(dto.Sink.ResourceName),
			Key:               types.StringValue(dto.Sink.Key),
		},
		PackageName:      types.StringValue(dto.PackageName),
		Scenarios:        scenarios,
		ResourceProvider: types.StringValue(dto.ResourceProvider),
		AiType:           types.StringValue(dto.AiType),
	}
}

var statusObjectType = map[string]attr.Type{
	"name":        types.StringType,
	"state":       types.StringType,
	"last_run_on": types.StringType,
	"message":     types.StringType,
}

// convertDtoToResourceModel converts an AnalyticsDataDto to AnalyticsDataResourceModel.
func convertDtoToResourceModel(ctx context.Context, dto *AnalyticsDataDto) *AnalyticsDataResourceModel {
	if dto == nil {
		return nil
	}

	environments := make([]types.String, 0, len(dto.Environments))
	for _, env := range dto.Environments {
		environments = append(environments, types.StringValue(env.EnvironmentId))
	}

	statusElements := make([]attr.Value, 0, len(dto.Status))
	for _, s := range dto.Status {
		message := types.StringNull()
		if s.Message != nil {
			message = types.StringValue(*s.Message)
		}

		statusObj, _ := types.ObjectValue(statusObjectType, map[string]attr.Value{
			"name":        types.StringValue(s.Name),
			"state":       types.StringValue(s.State),
			"last_run_on": types.StringValue(s.LastRunOn),
			"message":     message,
		})
		statusElements = append(statusElements, statusObj)
	}

	statusList, _ := types.ListValue(types.ObjectType{AttrTypes: statusObjectType}, statusElements)

	scenarioElements := make([]attr.Value, 0, len(dto.Scenarios))
	for _, s := range dto.Scenarios {
		scenarioElements = append(scenarioElements, types.StringValue(s))
	}
	scenariosList, _ := types.ListValue(types.StringType, scenarioElements)

	subId := dto.Sink.SubscriptionId
	rgName := dto.Sink.ResourceGroupName
	if dto.Sink.ID != "" && (subId == "" || rgName == "") {
		parts := strings.Split(dto.Sink.ID, "/")
		if len(parts) >= 5 && strings.ToLower(parts[1]) == "subscriptions" {
			if subId == "" {
				subId = parts[2]
			}
			if rgName == "" && strings.ToLower(parts[3]) == "resourcegroups" {
				rgName = parts[4]
			}
		}
	}

	return &AnalyticsDataResourceModel{
		ID:           types.StringValue(dto.ID),
		Source:       types.StringValue(dto.Source),
		Environments: environments,
		Status:       statusList,
		Sink: SinkModel{
			ID:                types.StringValue(dto.Sink.ID),
			Type:              types.StringValue(dto.Sink.Type),
			SubscriptionId:    types.StringValue(subId),
			ResourceGroupName: types.StringValue(rgName),
			ResourceName:      types.StringValue(dto.Sink.ResourceName),
			Key:               types.StringValue(dto.Sink.Key),
		},
		PackageName:      types.StringValue(dto.PackageName),
		Scenarios:        scenariosList,
		ResourceProvider: types.StringValue(dto.ResourceProvider),
		AiType:           types.StringValue(dto.AiType),
	}
}
