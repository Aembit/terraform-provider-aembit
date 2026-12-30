package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

const (
	testServerWorkloadResource             = "aembit_server_workload.test"
	testServerWorkloadResourceWildcard     = "aembit_server_workload.test_wildcard"
	testServerWorkloadResourceMCPEmptyPath = "aembit_server_workload.test_mcp_empty_url_path"
	testServerWorkloadResourceMCPWithPath  = "aembit_server_workload.test_mcp_with_url_path"
	serverWorkloadEndpointHost             = "service_endpoint.host"
)

// testCheckMCPConnectorURL verifies that an MCP Server Workload's computed aembit_mcp_connector_url
// matches the hosted MCP Identity Gateway URL derived from the client's tenant, stack domain, and ID.
func testCheckMCPConnectorURL(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}
		expected := formatMCPConnectorURL(testClient.StackDomain, testClient.Tenant, rs.Primary.ID)
		actual := rs.Primary.Attributes["service_endpoint.aembit_mcp_connector_url"]
		if actual != expected {
			return fmt.Errorf(
				"%s: expected service_endpoint.aembit_mcp_connector_url=%q, got %q",
				resourceName,
				expected,
				actual,
			)
		}
		return nil
	}
}

func testDeleteServerWorkload(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		var rs *terraform.ResourceState
		var ok bool
		var err error
		if rs, ok = s.RootModule().Resources[resourceName]; !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}
		resourceSetId := getResourceSetId(types.StringValue(rs.Primary.Attributes["resource_set_id"]), testClient)
		if ok, err = testClient.DeleteServerWorkload(context.Background(), rs.Primary.ID, nil, &resourceSetId); !ok {
			return err
		}
		return nil
	}
}

func TestAccServerWorkloadResource(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/server/TestAccServerWorkloadResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/server/TestAccServerWorkloadResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Server Workload Name
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"name",
						"Unit Test 1",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"is_active",
						"false",
					),
					// Verify Service Endpoint.
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						serverWorkloadEndpointHost,
						"unittest.testhost.com",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResourceWildcard,
						serverWorkloadEndpointHost,
						"*.testhost.com",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.port",
						"443",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.app_protocol",
						"HTTP",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.transport_protocol",
						"TCP",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.requested_port",
						"443",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.tls_verification",
						"full",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.authentication_config.method",
						"HTTP Authentication",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.authentication_config.scheme",
						"Bearer",
					),
					// Verify HTTP Headers.
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.%",
						"4",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.x-agent-id",
						"${http.request.headers.x-agent-id}",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResourceWildcard,
						"service_endpoint.http_headers.x-agent-id",
						"${http.request.headers.x-agent-id}",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.host",
						"graph.microsoft.com",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.user-agent",
						"curl/7.64.1",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.accept",
						"*/*",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testServerWorkloadResource, "id"),
					resource.TestCheckResourceAttrSet(
						testServerWorkloadResource,
						"service_endpoint.external_id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testServerWorkloadResource, "id"),
					// Verify aembit_mcp_connector_url is unset for HTTP and populated for MCP workloads.
					resource.TestCheckNoResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.aembit_mcp_connector_url",
					),
					testCheckMCPConnectorURL(testServerWorkloadResourceMCPEmptyPath),
					testCheckMCPConnectorURL(testServerWorkloadResourceMCPWithPath),
				),
			},
			// Test Aembit API Removal causes re-create with non-empty plan
			{
				Config:             string(createFile),
				Check:              testDeleteServerWorkload(testServerWorkloadResource),
				ExpectNonEmptyPlan: true,
			},
			// Recreate the resource from the first test step
			{Config: string(createFile)},
			// ImportState testing
			{ResourceName: testServerWorkloadResource, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"name",
						"Unit Test 1 - Modified",
					),
					resource.TestCheckResourceAttr(testServerWorkloadResource, "is_active", "true"),
					// Verify Service Endpoint updated.
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						serverWorkloadEndpointHost,
						"unittest.testhost2.com",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResourceWildcard,
						serverWorkloadEndpointHost,
						"*.testhost2.com",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.authentication_config.method",
						"HTTP Authentication",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.authentication_config.scheme",
						"Header",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.authentication_config.config",
						"X-Vault-Token",
					),
					// Verify HTTP Headers.
					resource.TestCheckResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.http_headers.%",
						"0",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResourceWildcard,
						"service_endpoint.http_headers.accept",
						"application/json",
					),
					resource.TestCheckResourceAttr(
						testServerWorkloadResourceWildcard,
						"service_endpoint.http_headers.x-agent-id",
						"${http.request.headers.x-user-id}",
					),
					// Verify aembit_mcp_connector_url remains unset for HTTP and populated for MCP workloads after update.
					resource.TestCheckNoResourceAttr(
						testServerWorkloadResource,
						"service_endpoint.aembit_mcp_connector_url",
					),
					testCheckMCPConnectorURL(testServerWorkloadResourceMCPEmptyPath),
					testCheckMCPConnectorURL(testServerWorkloadResourceMCPWithPath),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccServerWorkloadInvalidResource(t *testing.T) {
	t.Parallel()
	mcpInvalidFile, _ := os.ReadFile("../../tests/server/TestAccServerWorkloadInvalidResource.tf")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(mcpInvalidFile),
				ExpectError: regexp.MustCompile("Invalid requested_port for MCP protocol"),
			},
		},
	})
}

const testDynamicHeaderValue = "${http.request.headers.x-agent-id}"

func TestConvertServerWorkloadModelToDTO_SetsDynamicValueTypeForTemplateHeaders(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	testCases := []struct {
		name              string
		value             string
		expectedValueType string
	}{
		{name: "full template is dynamic", value: testDynamicHeaderValue, expectedValueType: httpHeaderValueTypeDynamic},
		{name: "template with prefix is dynamic", value: "agent-${http.request.headers['x-agent-id']}", expectedValueType: httpHeaderValueTypeDynamic},
		{name: "marker only is dynamic", value: "${", expectedValueType: httpHeaderValueTypeDynamic},
		{name: "empty template is dynamic", value: "${}", expectedValueType: httpHeaderValueTypeDynamic},
		{name: "unclosed template is dynamic", value: "price ${5", expectedValueType: httpHeaderValueTypeDynamic},
		{name: "dollar without brace is literal", value: "price $5", expectedValueType: ""},
		{name: "braces without dollar is literal", value: "{value}", expectedValueType: ""},
		{name: "plain value is literal", value: "*/*", expectedValueType: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			model := models.ServerWorkloadResourceModel{
				Name: types.StringValue("Unit Test"),
				Tags: types.MapNull(types.StringType),
				ServiceEndpoint: &models.ServiceEndpointModel{
					HTTPHeaders: types.MapValueMust(types.StringType, map[string]attr.Value{
						"x-test": types.StringValue(tc.value),
					}),
				},
			}

			dto := convertServerWorkloadModelToDTO(ctx, model, nil, nil)

			assert.Equal(t, []aembit.ServerWorkloadHTTPHeader{
				{Key: "x-test", Value: tc.value, ValueType: tc.expectedValueType},
			}, dto.ServiceEndpoint.HTTPHeaders)
		})
	}
}

func TestConvertServerWorkloadDTOToModel_KeepsLiteralAndDynamicHeadersInMap(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dto := aembit.ServerWorkloadExternalDTO{
		ServiceEndpoint: aembit.WorkloadServiceEndpointDTO{HTTPHeaders: []aembit.ServerWorkloadHTTPHeader{
			{Key: "accept", Value: "*/*", ValueType: "literal"},
			{Key: "x-agent-id", Value: testDynamicHeaderValue, ValueType: httpHeaderValueTypeDynamic},
		}},
	}
	prior := &models.ServerWorkloadResourceModel{Tags: types.MapNull(types.StringType)}

	model := convertServerWorkloadDTOToModel(ctx, dto, prior, "tenant", "stack")

	expected := types.MapValueMust(types.StringType, map[string]attr.Value{
		"accept":     types.StringValue("*/*"),
		"x-agent-id": types.StringValue(testDynamicHeaderValue),
	})
	assert.True(t, expected.Equal(model.ServiceEndpoint.HTTPHeaders),
		"expected %v, got %v", expected, model.ServiceEndpoint.HTTPHeaders)
}
