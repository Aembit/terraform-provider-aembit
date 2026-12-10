package provider

import (
	"context"
	"testing"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

// TestIsQAStackDomain verifies QA stack domain detection across standard, QA, and empty inputs.
func TestIsQAStackDomain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		stackDomain string
		expected    bool
	}{
		{name: "bare qa", stackDomain: "qa.aembit-eng.com", expected: true},
		{name: "numbered qa2", stackDomain: "qa2.aembit-eng.com", expected: true},
		{name: "uppercase with whitespace", stackDomain: "  QA12.AEMBIT-ENG.COM  ", expected: true},
		{name: "regional prod", stackDomain: "useast2.aembit.io", expected: false},
		{name: "dev stack", stackDomain: "devbroadangle.aembit-eng.com", expected: false},
		{name: "local domain", stackDomain: "aembit.local", expected: false},
		{name: "empty", stackDomain: "", expected: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, isQAStackDomain(tc.stackDomain))
		})
	}
}

// TestNormalizeQAMCPGatewayHost verifies QA MCP gateway host normalization rules.
func TestNormalizeQAMCPGatewayHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		host     string
		expected string
	}{
		{
			name:     "tenant qa2 mcpgateway swapped",
			host:     "a12345.qa2.mcpgateway.aembit-eng.com",
			expected: "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "tenant qa mcpgateway swapped and normalized",
			host:     "a12345.qa.mcpgateway.aembit-eng.com",
			expected: "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "https URL with path stripped and normalized",
			host:     "https://a12345.qa2.mcpgateway.aembit-eng.com/mcp",
			expected: "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "no tenant qa2 mcpgateway",
			host:     "qa2.mcpgateway.aembit-eng.com",
			expected: "mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "no tenant qa mcpgateway",
			host:     "qa.mcpgateway.aembit-eng.com",
			expected: "mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "tenant mcpgateway qa normalized to qa2",
			host:     "a12345.mcpgateway.qa.aembit-eng.com",
			expected: "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "no tenant mcpgateway qa normalized to qa2",
			host:     "mcpgateway.qa.aembit-eng.com",
			expected: "mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:     "custom host untouched",
			host:     "https://custom-gw.aembit.io/mcp",
			expected: "https://custom-gw.aembit.io/mcp",
		},
		{
			name:     "empty",
			host:     "",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, normalizeQAMCPGatewayHost(tc.host))
		})
	}
}

// TestFormatMCPGatewayHost verifies hosted MCP Identity Gateway hostname formatting.
func TestFormatMCPGatewayHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		stackDomain string
		tenant      string
		expected    string
	}{
		{
			name:        "regional prod stack",
			stackDomain: "useast2.aembit.io",
			tenant:      "a12345",
			expected:    "a12345.useast2.mcpgateway.aembit.io",
		},
		{
			name:        "dedicated customer stack",
			stackDomain: "useast2.starbucks-aembit.com",
			tenant:      "a12345",
			expected:    "a12345.useast2.mcpgateway.starbucks-aembit.com",
		},
		{
			name:        "dev engineering stack",
			stackDomain: "devbroadangle.aembit-eng.com",
			tenant:      "a12345",
			expected:    "a12345.devbroadangle.mcpgateway.aembit-eng.com",
		},
		{
			name:        "qa2 stack",
			stackDomain: "qa2.aembit-eng.com",
			tenant:      "a12345",
			expected:    "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:        "qa stack normalized to qa2",
			stackDomain: "qa.aembit-eng.com",
			tenant:      "a12345",
			expected:    "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:        "two-part local domain with tenant",
			stackDomain: "aembit.local",
			tenant:      "d2ef43",
			expected:    "d2ef43.mcpgateway.aembit.local",
		},
		{
			name:        "two-part local domain without tenant",
			stackDomain: "aembit.local",
			tenant:      "",
			expected:    "mcpgateway.aembit.local",
		},
		{
			name:        "regional stack without tenant",
			stackDomain: "useast2.aembit.io",
			tenant:      "",
			expected:    "useast2.mcpgateway.aembit.io",
		},
		{
			name:        "already starts with mcpgateway",
			stackDomain: "mcpgateway.aembit.io",
			tenant:      "t1",
			expected:    "mcpgateway.aembit.io",
		},
		{
			name:        "already includes .mcpgateway.",
			stackDomain: "t1.useast2.mcpgateway.aembit.io",
			tenant:      "t1",
			expected:    "t1.useast2.mcpgateway.aembit.io",
		},
		{
			name:        "already includes qa2 mcpgateway",
			stackDomain: "a12345.qa2.mcpgateway.aembit-eng.com",
			tenant:      "a12345",
			expected:    "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:        "already includes mcpgateway.qa.",
			stackDomain: "a12345.mcpgateway.qa.aembit-eng.com",
			tenant:      "a12345",
			expected:    "a12345.mcpgateway.qa2.aembit-eng.com",
		},
		{
			name:        "empty stackDomain",
			stackDomain: "",
			tenant:      "a12345",
			expected:    "mcpgateway.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, formatMCPGatewayHost(tc.stackDomain, tc.tenant))
		})
	}
}

// TestFormatMCPConnectorURL verifies full hosted MCP Connector URL formatting.
func TestFormatMCPConnectorURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		stackDomain      string
		tenant           string
		serverWorkloadID string
		expected         string
	}{
		{
			name:             "regional prod stack",
			stackDomain:      "useast2.aembit.io",
			tenant:           "a12345",
			serverWorkloadID: "550e8400-e29b-41d4-a716-446655440000",
			expected:         "https://a12345.useast2.mcpgateway.aembit.io/mcp/550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:             "qa2 stack",
			stackDomain:      "qa2.aembit-eng.com",
			tenant:           "a12345",
			serverWorkloadID: "550e8400-e29b-41d4-a716-446655440000",
			expected:         "https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:             "two-part local domain",
			stackDomain:      "aembit.local",
			tenant:           "d2ef43",
			serverWorkloadID: "sw-123",
			expected:         "https://d2ef43.mcpgateway.aembit.local/mcp/sw-123",
		},
		{
			name:             "empty stackDomain",
			stackDomain:      "",
			tenant:           "a12345",
			serverWorkloadID: "sw-123",
			expected:         "",
		},
		{
			name:             "empty serverWorkloadID",
			stackDomain:      "useast2.aembit.io",
			tenant:           "a12345",
			serverWorkloadID: "",
			expected:         "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(
				t,
				tc.expected,
				formatMCPConnectorURL(tc.stackDomain, tc.tenant, tc.serverWorkloadID),
			)
		})
	}
}

// TestConvertServerWorkloadDTOToModel_MCPConnectorURL verifies that aembit_mcp_connector_url
// is populated for MCP Server Workloads and null for non-MCP Server Workloads.
func TestConvertServerWorkloadDTOToModel_MCPConnectorURL(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	planModel := &models.ServerWorkloadResourceModel{
		Tags: types.MapNull(types.StringType),
	}

	tests := []struct {
		name        string
		appProtocol string
		externalID  string
		tenant      string
		stackDomain string
		expected    types.String
	}{
		{
			name:        "MCP workload populates connector URL",
			appProtocol: "MCP",
			externalID:  "550e8400-e29b-41d4-a716-446655440000",
			tenant:      "a12345",
			stackDomain: "useast2.aembit.io",
			expected:    types.StringValue("https://a12345.useast2.mcpgateway.aembit.io/mcp/550e8400-e29b-41d4-a716-446655440000"),
		},
		{
			name:        "MCP workload on QA stack normalizes qa to qa2",
			appProtocol: "MCP",
			externalID:  "550e8400-e29b-41d4-a716-446655440000",
			tenant:      "a12345",
			stackDomain: "qa.aembit-eng.com",
			expected:    types.StringValue("https://a12345.mcpgateway.qa2.aembit-eng.com/mcp/550e8400-e29b-41d4-a716-446655440000"),
		},
		{
			name:        "MCP workload with empty external ID returns null",
			appProtocol: "MCP",
			externalID:  "",
			tenant:      "a12345",
			stackDomain: "useast2.aembit.io",
			expected:    types.StringNull(),
		},
		{
			name:        "HTTP workload returns null",
			appProtocol: "HTTP",
			externalID:  "550e8400-e29b-41d4-a716-446655440000",
			tenant:      "a12345",
			stackDomain: "useast2.aembit.io",
			expected:    types.StringNull(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dto := aembit.ServerWorkloadExternalDTO{
				EntityDTO: aembit.EntityDTO{
					ExternalID: tc.externalID,
					Name:       "Test Workload",
				},
				ServiceEndpoint: aembit.WorkloadServiceEndpointDTO{
					AppProtocol: tc.appProtocol,
					Host:        "mcp.example.com",
					Port:        443,
				},
			}
			got := convertServerWorkloadDTOToModel(ctx, dto, planModel, tc.tenant, tc.stackDomain)
			assert.Equal(t, tc.expected, got.ServiceEndpoint.MCPConnectorURL)
		})
	}
}
