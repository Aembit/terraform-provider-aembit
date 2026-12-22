package provider

import (
	"fmt"
	"strings"
)

const (
	// qaStackLabel is the legacy QA stack subdomain label normalized to qaGatewaySubdomain.
	qaStackLabel = "qa"
	// qaGatewaySubdomain is the canonical QA MCP Identity Gateway subdomain label.
	qaGatewaySubdomain = "qa2"
	// qaEngDomainLabel is the second-level engineering domain label for QA stacks.
	qaEngDomainLabel = "aembit-eng"
	// mcpGatewayLabel is the hosted MCP Identity Gateway DNS label.
	mcpGatewayLabel = "mcpgateway"
)

// isQALabel reports whether label matches the case-insensitive QA stack pattern (^qa\d*$).
func isQALabel(label string) bool {
	if len(label) < len(qaStackLabel) {
		return false
	}
	if !strings.EqualFold(label[:len(qaStackLabel)], qaStackLabel) {
		return false
	}
	for i := len(qaStackLabel); i < len(label); i++ {
		if label[i] < '0' || label[i] > '9' {
			return false
		}
	}
	return true
}

// normalizeQAGatewaySubdomain maps the bare "qa" label to "qa2" while preserving other labels.
func normalizeQAGatewaySubdomain(label string) string {
	if strings.EqualFold(label, qaStackLabel) {
		return qaGatewaySubdomain
	}
	return label
}

// isQAStackDomain reports whether stackDomain matches the QA stack domain pattern (^qa\d*\.aembit-eng\.com$).
func isQAStackDomain(stackDomain string) bool {
	clean := strings.TrimSpace(stackDomain)
	parts := strings.Split(clean, ".")
	return len(parts) == 3 &&
		isQALabel(parts[0]) &&
		strings.EqualFold(parts[1], qaEngDomainLabel) &&
		strings.EqualFold(parts[2], "com")
}

// stripHTTPScheme removes a leading http or https scheme (case-insensitive) from input.
func stripHTTPScheme(input string) string {
	if idx := strings.Index(input, "://"); idx >= 0 {
		scheme := strings.ToLower(input[:idx])
		if scheme == "https" || scheme == "http" {
			return input[idx+3:]
		}
	}
	return input
}

// joinNonEmpty joins non-empty string segments with sep.
func joinNonEmpty(sep string, segments ...string) string {
	nonEmpty := make([]string, 0, len(segments))
	for _, s := range segments {
		if s != "" {
			nonEmpty = append(nonEmpty, s)
		}
	}
	return strings.Join(nonEmpty, sep)
}

// normalizeQAMCPGatewayHost normalizes QA MCP Identity Gateway hostnames to the canonical
// mcpgateway.<qa2|qaN>.aembit-eng.com layout, mirroring the Admin UI helper.
func normalizeQAMCPGatewayHost(host string) string {
	cleanInput := strings.TrimSpace(host)
	if cleanInput == "" {
		return ""
	}

	withoutScheme := stripHTTPScheme(cleanInput)
	candidateHost := withoutScheme
	if slashIdx := strings.IndexByte(withoutScheme, '/'); slashIdx >= 0 {
		candidateHost = withoutScheme[:slashIdx]
	}
	candidateHost = strings.TrimSpace(candidateHost)
	parts := strings.Split(candidateHost, ".")

	if len(parts) == 5 &&
		parts[0] != "" &&
		isQALabel(parts[1]) &&
		strings.EqualFold(parts[2], mcpGatewayLabel) &&
		strings.EqualFold(parts[3], qaEngDomainLabel) &&
		strings.EqualFold(parts[4], "com") {
		return fmt.Sprintf(
			"%s.%s.%s.%s.%s",
			parts[0],
			mcpGatewayLabel,
			normalizeQAGatewaySubdomain(parts[1]),
			parts[3],
			parts[4],
		)
	}

	if len(parts) == 4 &&
		isQALabel(parts[0]) &&
		strings.EqualFold(parts[1], mcpGatewayLabel) &&
		strings.EqualFold(parts[2], qaEngDomainLabel) &&
		strings.EqualFold(parts[3], "com") {
		return fmt.Sprintf(
			"%s.%s.%s.%s",
			mcpGatewayLabel,
			normalizeQAGatewaySubdomain(parts[0]),
			parts[2],
			parts[3],
		)
	}

	if len(parts) == 5 &&
		parts[0] != "" &&
		strings.EqualFold(parts[1], mcpGatewayLabel) &&
		strings.EqualFold(parts[2], qaStackLabel) &&
		strings.EqualFold(parts[3], qaEngDomainLabel) &&
		strings.EqualFold(parts[4], "com") {
		return fmt.Sprintf(
			"%s.%s.%s.%s.%s",
			parts[0],
			mcpGatewayLabel,
			qaGatewaySubdomain,
			parts[3],
			parts[4],
		)
	}

	if len(parts) == 4 &&
		strings.EqualFold(parts[0], mcpGatewayLabel) &&
		strings.EqualFold(parts[1], qaStackLabel) &&
		strings.EqualFold(parts[2], qaEngDomainLabel) &&
		strings.EqualFold(parts[3], "com") {
		return fmt.Sprintf(
			"%s.%s.%s.%s",
			mcpGatewayLabel,
			qaGatewaySubdomain,
			parts[2],
			parts[3],
		)
	}

	return cleanInput
}

// formatMCPGatewayHost builds the hosted MCP Identity Gateway hostname for a given stackDomain
// and tenant, matching the Admin UI's formatMcpGatewayHost rules.
func formatMCPGatewayHost(stackDomain, tenant string) string {
	cleanStackDomain := strings.TrimSpace(stackDomain)
	if cleanStackDomain == "" {
		return mcpGatewayLabel + "."
	}

	lowerStackDomain := strings.ToLower(cleanStackDomain)
	if strings.HasPrefix(lowerStackDomain, mcpGatewayLabel+".") ||
		strings.Contains(lowerStackDomain, "."+mcpGatewayLabel+".") {
		return normalizeQAMCPGatewayHost(cleanStackDomain)
	}

	cleanTenant := strings.TrimSpace(tenant)
	parts := strings.Split(cleanStackDomain, ".")
	if len(parts) <= 2 {
		return joinNonEmpty(".", cleanTenant, mcpGatewayLabel, cleanStackDomain)
	}

	if isQAStackDomain(cleanStackDomain) {
		return joinNonEmpty(
			".",
			cleanTenant,
			mcpGatewayLabel,
			normalizeQAGatewaySubdomain(parts[0]),
			strings.Join(parts[1:], "."),
		)
	}

	return joinNonEmpty(
		".",
		cleanTenant,
		parts[0],
		mcpGatewayLabel,
		strings.Join(parts[1:], "."),
	)
}

// formatMCPConnectorURL builds the hosted Aembit MCP Connector URL for an MCP Server Workload:
// https://<gateway-host>/mcp/<server-workload-id>. Returns an empty string when stackDomain or
// serverWorkloadID is empty.
func formatMCPConnectorURL(stackDomain, tenant, serverWorkloadID string) string {
	cleanStackDomain := strings.TrimSpace(stackDomain)
	cleanWorkloadID := strings.TrimSpace(serverWorkloadID)
	if cleanStackDomain == "" || cleanWorkloadID == "" {
		return ""
	}
	gatewayHost := formatMCPGatewayHost(cleanStackDomain, tenant)
	return fmt.Sprintf("https://%s/mcp/%s", gatewayHost, cleanWorkloadID)
}
