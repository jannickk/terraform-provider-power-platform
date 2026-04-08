// Copyright (c) Microsoft Corporation.
// Licensed under the MIT license.

package analytics_data_export_test

import (
	"regexp"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
	"github.com/microsoft/terraform-provider-power-platform/internal/helpers"
	"github.com/microsoft/terraform-provider-power-platform/internal/mocks"
)

func TestAccAnalyticsDataExportResource_Basic(t *testing.T) {
	//t.Skip("Skipping test due lack of SP support and need for real AppInsights Sink")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "powerplatform_analytics_data_export" "test" {
					source = "AppInsight"
					environments = ["56746c7c-15ac-e284-bbca-4d0f8fe7ff4c"]
					sink = {
						type                = "AppInsights"
						subscription_id     = "6e18f95c-3a02-48b3-8fc1-f02aae228dd9"
						resource_group_name = "rg-loganalytics"
						resource_name       = "massflows-loganalytics"
						key                 = "00000000-0000-0000-0000-000000000004"
					}
					package_name      = "dd"
					scenarios         = ["Plugin executions excep", "SDK executions excep"]
					resource_provider = "dataverse"
				}
				`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("powerplatform_analytics_data_export.test", "id", regexp.MustCompile(helpers.GuidRegex)),
				),
			},
		},
	})
}

func TestUnitAnalyticsDataExportResource_Validate_Create(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	// 1. Setup Tenant and Gateway mocks
	httpmock.RegisterResponder("GET", "https://api.bap.microsoft.com/providers/Microsoft.BusinessAppPlatform/tenant?api-version=2021-04-01",
		httpmock.NewStringResponder(http.StatusOK, httpmock.File("tests/datasource/Validate_Read/get_tenant.json").String()))
	httpmock.RegisterResponder("GET", `=~^https://.*\.tenant\.api\.powerplatform\.com/gateway/cluster.*`,
		httpmock.NewStringResponder(http.StatusOK, httpmock.File("tests/datasource/Validate_Read/get_gateway_cluster.json").String()))

	// 2. Setup Create (POST) mock
	mockCreateResponse := `{
		"id": "00000000-0000-0000-0000-000000000001",
		"source": "AppInsight",
		"environments": [{ "environmentId": "00000000-0000-0000-0000-000000000002", "organizationId": "00000000-0000-0000-0000-000000000003" }],
		"sink": { "key": "00000000-0000-0000-0000-000000000004", "type": "AppInsights", "id": "/subscriptions/00000000-0000-0000-0000-000000000005/resourceGroups/analytics/providers/microsoft.insights/components/insights", "resourceName": "insights" },
		"status": [],
		"scenarios": ["Plugin executions excep", "SDK executions excep"],
		"packageName": "dd",
		"resourceProvider": "dataverse",
		"aiType": "Local"
	}`
	httpmock.RegisterResponder("POST", "https://na.csanalytics.powerplatform.microsoft.com/api/v2/connections",
		httpmock.NewStringResponder(http.StatusOK, mockCreateResponse))

	// 3. Setup Read (GET) mock
	httpmock.RegisterResponder("GET", "https://na.csanalytics.powerplatform.microsoft.com/api/v2/connections",
		httpmock.NewStringResponder(http.StatusOK, httpmock.File("tests/datasource/Validate_Read/get_analytics_data_exports.json").String()))

	// 4. Setup Delete (DELETE) mock
	httpmock.RegisterResponder("DELETE", "https://na.csanalytics.powerplatform.microsoft.com/api/v2/connections/00000000-0000-0000-0000-000000000001",
		httpmock.NewStringResponder(http.StatusOK, ""))

	resource.UnitTest(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "powerplatform_analytics_data_export" "test" {
					source = "AppInsight"
					environments = ["00000000-0000-0000-0000-000000000002"]
					sink = {
						type                = "AppInsights"
						subscription_id     = "00000000-0000-0000-0000-000000000005"
						resource_group_name = "analytics"
						resource_name       = "insights"
						key                 = "00000000-0000-0000-0000-000000000004"
					}
					package_name      = "dd"
					scenarios         = ["Plugin executions excep", "SDK executions excep"]
					resource_provider = "dataverse"
				}
				`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerplatform_analytics_data_export.test", "id", "00000000-0000-0000-0000-000000000001"),
					resource.TestCheckResourceAttr("powerplatform_analytics_data_export.test", "source", "AppInsight"),
					resource.TestCheckResourceAttr("powerplatform_analytics_data_export.test", "sink.resource_name", "insights"),
					resource.TestCheckResourceAttr("powerplatform_analytics_data_export.test", "environments.0", "00000000-0000-0000-0000-000000000002"),
				),
			},
		},
	})
}
