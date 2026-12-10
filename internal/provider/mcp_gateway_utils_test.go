package provider

import (
	"context"
	"testing"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

// TestFormatMCPConnectorURL verifies hosted MCP Connector URL formatting across
// regional, dedicated, dev, QA (including legacy qa -> qa2 normalization),
// two-part, pre-formatted mcpgateway, and empty/invalid inputs.
func TestFormatMCPConnectorURL(t *testing.T) {
	t.Parallel()

	const id = "550e8400-e29b-41d4-a716-446655440000"
	tests := []struct {
		name, stackDomain, tenant, workloadID, want string
	}{
		{"regional prod", "useast2.aembit.io", "a12345", id, "https://a12345.useast2.mcpgateway.aembit.io/mcp/" + id},
		{"dedicated stack", "useast2.starbucks-aembit.com", "a12345", id, "https://a12345.useast2.mcpgateway.starbucks-aembit.com/mcp/" + id},
		{"dev stack", "devbroadangle.aembit-eng.com", "a12345", id, "https://a12345.devbroadangle.mcpgateway.aembit-eng.com/mcp/" + id},
		{"qa2 stack", "qa2.aembit-eng.com", "a12345", id, "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/" + id},
		{"qa normalized to qa2", "qa.aembit-eng.com", "a12345", id, "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/" + id},
		{"uppercase qa with spaces", "  QA12.AEMBIT-ENG.COM  ", "a12345", id, "https://a12345.mcpgateway.QA12.AEMBIT-ENG.COM/mcp/" + id},
		{"two-part local", "aembit.local", "d2ef43", "sw-123", "https://d2ef43.mcpgateway.aembit.local/mcp/sw-123"},
		{"two-part without tenant", "aembit.local", "", "sw-123", "https://mcpgateway.aembit.local/mcp/sw-123"},
		{"regional without tenant", "useast2.aembit.io", "", "sw-123", "https://useast2.mcpgateway.aembit.io/mcp/sw-123"},
		{"preformatted mcpgateway prefix", "mcpgateway.aembit.io", "t1", "sw-123", "https://mcpgateway.aembit.io/mcp/sw-123"},
		{"preformatted regional", "t1.useast2.mcpgateway.aembit.io", "t1", "sw-123", "https://t1.useast2.mcpgateway.aembit.io/mcp/sw-123"},
		{"preformatted tenant qa2 swap", "a12345.qa2.mcpgateway.aembit-eng.com", "a12345", "sw-123", "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"preformatted tenant qa swap", "a12345.qa.mcpgateway.aembit-eng.com", "a12345", "sw-123", "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"preformatted url with scheme", "https://a12345.qa2.mcpgateway.aembit-eng.com/mcp", "a12345", "sw-123", "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"preformatted no-tenant qa2 swap", "qa2.mcpgateway.aembit-eng.com", "", "sw-123", "https://mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"preformatted tenant mcpgateway qa", "a12345.mcpgateway.qa.aembit-eng.com", "a12345", "sw-123", "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"preformatted no-tenant mcpgateway qa", "mcpgateway.qa.aembit-eng.com", "", "sw-123", "https://mcpgateway.qa2.aembit-eng.com/mcp/sw-123"},
		{"empty stackDomain", "", "a12345", "sw-123", ""},
		{"empty workloadID", "useast2.aembit.io", "a12345", "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, formatMCPConnectorURL(tc.stackDomain, tc.tenant, tc.workloadID))
		})
	}
}

// TestConvertServerWorkloadDTOToModel_MCPConnectorURL verifies that aembit_mcp_connector_url
// is populated for MCP Server Workloads and null for non-MCP Server Workloads.
func TestConvertServerWorkloadDTOToModel_MCPConnectorURL(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	planModel := &models.ServerWorkloadResourceModel{Tags: types.MapNull(types.StringType)}
	const id = "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name, appProtocol, externalID, tenant, stackDomain string
		want                                               types.String
	}{
		{"MCP regional", "MCP", id, "a12345", "useast2.aembit.io", types.StringValue("https://a12345.useast2.mcpgateway.aembit.io/mcp/" + id)},
		{"MCP qa normalized", "MCP", id, "a12345", "qa.aembit-eng.com", types.StringValue("https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/" + id)},
		{"MCP empty ID", "MCP", "", "a12345", "useast2.aembit.io", types.StringNull()},
		{"HTTP returns null", "HTTP", id, "a12345", "useast2.aembit.io", types.StringNull()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dto := aembit.ServerWorkloadExternalDTO{
				EntityDTO:       aembit.EntityDTO{ExternalID: tc.externalID, Name: "Test Workload"},
				ServiceEndpoint: aembit.WorkloadServiceEndpointDTO{AppProtocol: tc.appProtocol, Host: "mcp.example.com", Port: 443},
			}
			got := convertServerWorkloadDTOToModel(ctx, dto, planModel, tc.tenant, tc.stackDomain)
			assert.Equal(t, tc.want, got.ServiceEndpoint.MCPConnectorURL)
		})
	}
}
