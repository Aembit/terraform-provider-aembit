package provider

import (
	"context"
	"testing"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCredentialProviderResourceSchema_OAuthIssuer verifies that the resource schema
// defines an optional issuer attribute with secure URL validation on both
// oauth_authorization_code and mcp_user_based_access_token blocks.
func TestCredentialProviderResourceSchema_OAuthIssuer(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	res := NewCredentialProviderResource()
	schemaResp := &fwresource.SchemaResponse{}
	res.Schema(ctx, fwresource.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	providerTypes := []string{
		"oauth_authorization_code",
		"mcp_user_based_access_token",
	}

	validCases := []struct {
		name  string
		value types.String
	}{
		{
			name:  "valid https issuer",
			value: types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
		},
		{
			name:  "valid https issuer root domain",
			value: types.StringValue("https://auth.example.com"),
		},
		{
			name:  "valid https issuer with port",
			value: types.StringValue("https://auth.example.com:8443/issuer"),
		},
		{
			name:  "omitted null issuer",
			value: types.StringNull(),
		},
		{
			name:  "unknown issuer",
			value: types.StringUnknown(),
		},
	}

	invalidCases := []struct {
		name  string
		value string
	}{
		{name: "explicit empty string issuer", value: ""},
		{name: "insecure http url", value: "http://insecure.example.com"},
		{name: "ftp scheme", value: "ftp://example.com/issuer"},
		{name: "malformed url", value: "not-a-valid-url"},
		{name: "missing scheme", value: "app.pagerduty.com/global/oauth/anonymous"},
		{name: "whitespace only", value: "   "},
		{name: "query string in path", value: "https://auth.example.com/oauth2?tenant=abc"},
		{name: "fragment in path", value: "https://auth.example.com/oauth2#frag"},
		{name: "query string at root", value: "https://auth.example.com?tenant=abc"},
		{name: "fragment at root", value: "https://auth.example.com#frag"},
	}

	for _, providerType := range providerTypes {
		providerType := providerType
		t.Run(providerType, func(t *testing.T) {
			t.Parallel()

			nestedAttr, ok := schemaResp.Schema.Attributes[providerType].(schema.SingleNestedAttribute)
			require.True(t, ok, "expected %s to be SingleNestedAttribute", providerType)

			issuerAttr, ok := nestedAttr.Attributes["issuer"].(schema.StringAttribute)
			require.True(t, ok, "expected %s.issuer to be StringAttribute", providerType)

			assert.True(t, issuerAttr.Optional)
			assert.False(t, issuerAttr.Required)
			assert.False(t, issuerAttr.Computed)
			assert.Nil(t, issuerAttr.Default)
			require.NotEmpty(t, issuerAttr.Validators)

			for _, tc := range validCases {
				tc := tc
				t.Run("Valid_"+tc.name, func(t *testing.T) {
					t.Parallel()
					for _, v := range issuerAttr.Validators {
						resp := &validator.StringResponse{Diagnostics: diag.Diagnostics{}}
						v.ValidateString(ctx, validator.StringRequest{
							Path:        path.Root(providerType).AtName("issuer"),
							ConfigValue: tc.value,
						}, resp)
						require.False(t, resp.Diagnostics.HasError(), "expected %v to be valid, got: %v", tc.value, resp.Diagnostics)
					}
				})
			}

			for _, tc := range invalidCases {
				tc := tc
				t.Run("Invalid_"+tc.name, func(t *testing.T) {
					t.Parallel()
					hasError := false
					for _, v := range issuerAttr.Validators {
						resp := &validator.StringResponse{Diagnostics: diag.Diagnostics{}}
						v.ValidateString(ctx, validator.StringRequest{
							Path:        path.Root(providerType).AtName("issuer"),
							ConfigValue: types.StringValue(tc.value),
						}, resp)
						if resp.Diagnostics.HasError() {
							hasError = true
							require.Len(t, resp.Diagnostics.Errors(), 1)
							assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "must be a valid https url with no query or fragment components")
						}
					}
					assert.True(t, hasError, "expected %q to fail validation", tc.value)
				})
			}
		})
	}
}

// TestCredentialProvidersDataSourceSchema_OAuthIssuer verifies that the data source
// schema exposes a computed-only issuer attribute on both oauth_authorization_code
// and mcp_user_based_access_token blocks.
func TestCredentialProvidersDataSourceSchema_OAuthIssuer(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ds := NewCredentialProvidersDataSource()
	schemaResp := &datasource.SchemaResponse{}
	ds.Schema(ctx, datasource.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	listAttr, ok := schemaResp.Schema.Attributes["credential_providers"].(dsschema.ListNestedAttribute)
	require.True(t, ok)

	for _, providerType := range []string{"oauth_authorization_code", "mcp_user_based_access_token"} {
		providerType := providerType
		t.Run(providerType, func(t *testing.T) {
			t.Parallel()

			nestedAttr, ok := listAttr.NestedObject.Attributes[providerType].(dsschema.SingleNestedAttribute)
			require.True(t, ok, "expected %s to be SingleNestedAttribute", providerType)

			issuerAttr, ok := nestedAttr.Attributes["issuer"].(dsschema.StringAttribute)
			require.True(t, ok, "expected %s.issuer to be StringAttribute", providerType)

			assert.True(t, issuerAttr.Computed)
			assert.False(t, issuerAttr.Optional)
			assert.False(t, issuerAttr.Required)
		})
	}
}

// TestConvertToOAuthAuthorizationCodeDTO_Issuer verifies conversion of the issuer
// attribute from OAuthAuthorizationCode Terraform models to CredentialProviderV2DTO.
func TestConvertToOAuthAuthorizationCodeDTO_Issuer(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		issuer         types.String
		expectedIssuer string
	}{
		{
			name:           "non-empty https issuer",
			issuer:         types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
			expectedIssuer: "https://app.pagerduty.com/global/oauth/anonymous",
		},
		{
			name:           "null issuer",
			issuer:         types.StringNull(),
			expectedIssuer: "",
		},
		{
			name:           "unknown issuer",
			issuer:         types.StringUnknown(),
			expectedIssuer: "",
		},
		{
			name:           "empty string issuer",
			issuer:         types.StringValue(""),
			expectedIssuer: "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			model := models.CredentialProviderResourceModel{
				Tags: types.MapNull(types.StringType),
				OAuthAuthorizationCode: &models.CredentialProviderOAuthAuthorizationCodeModel{
					OAuthDiscoveryUrl:    types.StringValue("https://aembit.io/.well-known/openid-configuration"),
					UserAuthorizationUrl: types.StringValue("https://aembit.io/user-authorize"),
					FinalCallbackUrl:     types.StringValue("https://aembit.io/final-callback"),
					State:                types.StringValue("state"),
					Lifetime:             31536000,
					OAuthCodeModel: models.OAuthCodeModel{
						OAuthAuthorizationUrl: types.StringValue("https://aembit.io/authorize"),
						OAuthTokenUrl:         types.StringValue("https://aembit.io/token"),
						OAuthIntrospectionUrl: types.StringValue("https://aembit.io/introspect"),
						ClientID:              types.StringValue("client-id"),
						ClientSecret:          types.StringValue("client-secret"),
						Scopes:                types.StringValue("scope"),
						IsPkceRequired:        types.BoolValue(true),
						CallBackUrl:           types.StringValue("https://aembit.io/callback"),
						Issuer:                tc.issuer,
					},
				},
			}

			var credential aembit.CredentialProviderV2DTO
			convertToOAuthAuthorizationCodeDTO(&credential, model)

			assert.Equal(t, "oauth-authorization-code", credential.Type)
			assert.Equal(t, tc.expectedIssuer, credential.Issuer)

			fullDTO := convertCredentialProviderModelToV2DTO(
				context.Background(),
				model,
				nil,
				"tenant",
				"stack.example",
				nil,
			)
			assert.Equal(t, tc.expectedIssuer, fullDTO.Issuer)
		})
	}
}

// TestConvertToMcpUserBasedAccessTokenDTO_Issuer verifies conversion of the issuer
// attribute from McpUserBasedAccessToken Terraform models to CredentialProviderV2DTO.
func TestConvertToMcpUserBasedAccessTokenDTO_Issuer(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		issuer         types.String
		expectedIssuer string
	}{
		{
			name:           "non-empty https issuer",
			issuer:         types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
			expectedIssuer: "https://app.pagerduty.com/global/oauth/anonymous",
		},
		{
			name:           "null issuer",
			issuer:         types.StringNull(),
			expectedIssuer: "",
		},
		{
			name:           "unknown issuer",
			issuer:         types.StringUnknown(),
			expectedIssuer: "",
		},
		{
			name:           "empty string issuer",
			issuer:         types.StringValue(""),
			expectedIssuer: "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			model := models.CredentialProviderResourceModel{
				Tags: types.MapNull(types.StringType),
				McpUserBasedAccessToken: &models.CredentialProviderMcpUserBasedAccessTokenModel{
					McpServerUrl:       types.StringValue("https://aembit.io/mcp"),
					Resource:           types.StringValue("resource-id"),
					OAuthRevocationUrl: types.StringValue("https://aembit.io/revoke"),
					OAuthCodeModel: models.OAuthCodeModel{
						OAuthAuthorizationUrl: types.StringValue("https://aembit.io/authorize"),
						OAuthTokenUrl:         types.StringValue("https://aembit.io/token"),
						OAuthIntrospectionUrl: types.StringValue("https://aembit.io/introspect"),
						ClientID:              types.StringValue("client-id"),
						ClientSecret:          types.StringValue("client-secret"),
						Scopes:                types.StringValue("scope"),
						IsPkceRequired:        types.BoolValue(true),
						CallBackUrl:           types.StringValue("https://aembit.io/callback"),
						Issuer:                tc.issuer,
					},
				},
			}

			var credential aembit.CredentialProviderV2DTO
			convertToMcpUserBasedAccessTokenDTO(&credential, model)

			assert.Equal(t, "mcp-user-based-access-token", credential.Type)
			assert.Equal(t, tc.expectedIssuer, credential.Issuer)

			fullDTO := convertCredentialProviderModelToV2DTO(
				context.Background(),
				model,
				nil,
				"tenant",
				"stack.example",
				nil,
			)
			assert.Equal(t, tc.expectedIssuer, fullDTO.Issuer)
		})
	}
}

// TestConvertOAuthCodeDTOToModel_Issuer verifies conversion of the DTO Issuer field
// to the Terraform OAuthCodeModel, including round-trip mapping for both credential types.
func TestConvertOAuthCodeDTOToModel_Issuer(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		dtoIssuer      string
		expectedIssuer types.String
	}{
		{
			name:           "populated https issuer",
			dtoIssuer:      "https://app.pagerduty.com/global/oauth/anonymous",
			expectedIssuer: types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
		},
		{
			name:           "empty issuer maps to null",
			dtoIssuer:      "",
			expectedIssuer: types.StringNull(),
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			baseDTO := aembit.CredentialProviderV2DTO{
				ClientID:         "client-id",
				Scope:            "scope",
				CustomParameters: []aembit.CustomClaimsDTO{},
				AuthorizationUrl: "https://aembit.io/authorize",
				TokenUrl:         "https://aembit.io/token",
				IntrospectionUrl: "https://aembit.io/introspect",
				Issuer:           tc.dtoIssuer,
				CredentialOAuthAuthorizationCodeV2DTO: aembit.CredentialOAuthAuthorizationCodeV2DTO{
					IsPkceRequired: true,
					CallBackUrl:    "https://aembit.io/callback",
				},
			}

			oauthCodeModel := convertOAuthCodeDTOToModel(baseDTO)
			require.NotNil(t, oauthCodeModel)
			assert.Equal(t, tc.expectedIssuer, oauthCodeModel.Issuer)

			oauthAuthCodeDTO := baseDTO
			oauthAuthCodeDTO.Type = "oauth-authorization-code"
			oauthAuthCodeModel := convertCredentialProviderV2DTOToModel(
				context.Background(),
				oauthAuthCodeDTO,
				&models.CredentialProviderResourceModel{Tags: types.MapNull(types.StringType)},
				"tenant",
				"stack.example",
			)
			require.NotNil(t, oauthAuthCodeModel.OAuthAuthorizationCode)
			assert.Equal(t, tc.expectedIssuer, oauthAuthCodeModel.OAuthAuthorizationCode.Issuer)

			mcpDTO := baseDTO
			mcpDTO.Type = "mcp-user-based-access-token"
			mcpDTO.McpServerUrl = "https://aembit.io/mcp"
			mcpModel := convertCredentialProviderV2DTOToModel(
				context.Background(),
				mcpDTO,
				&models.CredentialProviderResourceModel{Tags: types.MapNull(types.StringType)},
				"tenant",
				"stack.example",
			)
			require.NotNil(t, mcpModel.McpUserBasedAccessToken)
			assert.Equal(t, tc.expectedIssuer, mcpModel.McpUserBasedAccessToken.Issuer)
		})
	}
}

// TestCredentialProviderResource_IssuerPlanValidation verifies plan/config-time
// validation via ValidateResourceConfig for both oauth_authorization_code.issuer
// and mcp_user_based_access_token.issuer.
func TestCredentialProviderResource_IssuerPlanValidation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	res := NewCredentialProviderResource()
	schemaResp := &fwresource.SchemaResponse{}
	res.Schema(ctx, fwresource.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	server, err := providerserver.NewProtocol6WithError(New("test", "unittest")())()
	require.NoError(t, err)

	schemaType := schemaResp.Schema.Type().TerraformType(ctx)

	cases := []struct {
		name        string
		buildModel  func(issuer types.String) models.CredentialProviderResourceModel
		issuer      types.String
		expectError bool
	}{
		{
			name: "oauth_authorization_code valid https issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
			expectError: false,
		},
		{
			name: "oauth_authorization_code omitted null issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringNull(),
			expectError: false,
		},
		{
			name: "oauth_authorization_code empty string issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringValue(""),
			expectError: true,
		},
		{
			name: "oauth_authorization_code insecure http issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringValue("http://insecure.example.com"),
			expectError: true,
		},
		{
			name: "oauth_authorization_code query issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringValue("https://auth.example.com/oauth2?tenant=abc"),
			expectError: true,
		},
		{
			name: "oauth_authorization_code fragment issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildOAuthAuthCodePlanModel(issuer)
			},
			issuer:      types.StringValue("https://auth.example.com/oauth2#frag"),
			expectError: true,
		},
		{
			name: "mcp_user_based_access_token valid https issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"),
			expectError: false,
		},
		{
			name: "mcp_user_based_access_token omitted null issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringNull(),
			expectError: false,
		},
		{
			name: "mcp_user_based_access_token empty string issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringValue(""),
			expectError: true,
		},
		{
			name: "mcp_user_based_access_token insecure http issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringValue("http://insecure.example.com"),
			expectError: true,
		},
		{
			name: "mcp_user_based_access_token query issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringValue("https://auth.example.com/oauth2?tenant=abc"),
			expectError: true,
		},
		{
			name: "mcp_user_based_access_token fragment issuer",
			buildModel: func(issuer types.String) models.CredentialProviderResourceModel {
				return buildMcpUserBasedAccessTokenPlanModel(issuer)
			},
			issuer:      types.StringValue("https://auth.example.com/oauth2#frag"),
			expectError: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfgPlan := tfsdk.Plan{Schema: schemaResp.Schema}
			diags := cfgPlan.Set(ctx, tc.buildModel(tc.issuer))
			require.False(t, diags.HasError(), "unexpected plan.Set diagnostics: %v", diags)

			dynVal, dynErr := tfprotov6.NewDynamicValue(schemaType, cfgPlan.Raw)
			require.NoError(t, dynErr)

			valResp, valErr := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "aembit_credential_provider",
				Config:   &dynVal,
			})
			require.NoError(t, valErr)

			var hasError bool
			for _, d := range valResp.Diagnostics {
				if d.Severity == tfprotov6.DiagnosticSeverityError {
					hasError = true
					assert.Contains(t, d.Detail, "must be a valid https url with no query or fragment components")
				}
			}
			assert.Equal(t, tc.expectError, hasError, "diagnostics: %+v", valResp.Diagnostics)
		})
	}
}

// TestCredentialProvidersDataSource_Read_OAuthIssuer verifies that reading the
// credential providers data source maps issuer values cleanly for both
// oauth_authorization_code and mcp_user_based_access_token entries.
func TestCredentialProvidersDataSource_Read_OAuthIssuer(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	listed := []aembit.CredentialProviderV2DTO{
		{
			AccessEntityDTO: aembit.AccessEntityDTO{
				EntityDTO: aembit.EntityDTO{
					ExternalID:  "11111111-1111-1111-1111-111111111111",
					Name:        "OAuth Auth Code With Issuer",
					Description: "With issuer",
					IsActive:    true,
				},
			},
			Type:             "oauth-authorization-code",
			ClientID:         "client-1",
			Scope:            "openid",
			AuthorizationUrl: "https://aembit.io/authorize",
			TokenUrl:         "https://aembit.io/token",
			Issuer:           "https://app.pagerduty.com/global/oauth/anonymous",
			CustomParameters: []aembit.CustomClaimsDTO{},
			CredentialOAuthAuthorizationCodeV2DTO: aembit.CredentialOAuthAuthorizationCodeV2DTO{
				OAuthUrl:       "https://aembit.io/.well-known/openid-configuration",
				IsPkceRequired: true,
				CallBackUrl:    "https://aembit.io/callback1",
			},
		},
		{
			AccessEntityDTO: aembit.AccessEntityDTO{
				EntityDTO: aembit.EntityDTO{
					ExternalID:  "22222222-2222-2222-2222-222222222222",
					Name:        "OAuth Auth Code Without Issuer",
					Description: "Without issuer",
					IsActive:    true,
				},
			},
			Type:             "oauth-authorization-code",
			ClientID:         "client-2",
			Scope:            "openid",
			AuthorizationUrl: "https://aembit.io/authorize",
			TokenUrl:         "https://aembit.io/token",
			Issuer:           "",
			CustomParameters: []aembit.CustomClaimsDTO{},
			CredentialOAuthAuthorizationCodeV2DTO: aembit.CredentialOAuthAuthorizationCodeV2DTO{
				OAuthUrl:       "https://aembit.io/.well-known/openid-configuration",
				IsPkceRequired: true,
				CallBackUrl:    "https://aembit.io/callback2",
			},
		},
		{
			AccessEntityDTO: aembit.AccessEntityDTO{
				EntityDTO: aembit.EntityDTO{
					ExternalID:  "33333333-3333-3333-3333-333333333333",
					Name:        "MCP With Issuer",
					Description: "MCP with issuer",
					IsActive:    true,
				},
			},
			Type:             "mcp-user-based-access-token",
			ClientID:         "client-3",
			Scope:            "openid",
			McpServerUrl:     "https://aembit.io/mcp",
			AuthorizationUrl: "https://aembit.io/authorize",
			TokenUrl:         "https://aembit.io/token",
			Issuer:           "https://app.pagerduty.com/global/oauth/anonymous",
			CustomParameters: []aembit.CustomClaimsDTO{},
			CredentialOAuthAuthorizationCodeV2DTO: aembit.CredentialOAuthAuthorizationCodeV2DTO{
				IsPkceRequired: true,
				CallBackUrl:    "https://aembit.io/callback3",
				Resource:       "res-3",
			},
		},
		{
			AccessEntityDTO: aembit.AccessEntityDTO{
				EntityDTO: aembit.EntityDTO{
					ExternalID:  "44444444-4444-4444-4444-444444444444",
					Name:        "MCP Without Issuer",
					Description: "MCP without issuer",
					IsActive:    true,
				},
			},
			Type:             "mcp-user-based-access-token",
			ClientID:         "client-4",
			Scope:            "openid",
			McpServerUrl:     "https://aembit.io/mcp",
			AuthorizationUrl: "https://aembit.io/authorize",
			TokenUrl:         "https://aembit.io/token",
			Issuer:           "",
			CustomParameters: []aembit.CustomClaimsDTO{},
			CredentialOAuthAuthorizationCodeV2DTO: aembit.CredentialOAuthAuthorizationCodeV2DTO{
				IsPkceRequired: true,
				CallBackUrl:    "https://aembit.io/callback4",
				Resource:       "res-4",
			},
		},
	}

	mockClient, _ := newMockCredentialProviderCloudClient(t, "", listed)
	ds, ok := NewCredentialProvidersDataSource().(*credentialProvidersDataSource)
	require.True(t, ok)
	ds.client = mockClient

	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	cfg := tfsdk.Config{
		Schema: schemaResp.Schema,
		Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
			"resource_set_id":      tftypes.NewValue(tftypes.String, nil),
			"credential_providers": tftypes.NewValue(schemaResp.Schema.Attributes["credential_providers"].GetType().TerraformType(ctx), nil),
		}),
	}
	readResp := datasource.ReadResponse{
		State: tfsdk.State{
			Schema: schemaResp.Schema,
			Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
				"resource_set_id":      tftypes.NewValue(tftypes.String, nil),
				"credential_providers": tftypes.NewValue(schemaResp.Schema.Attributes["credential_providers"].GetType().TerraformType(ctx), nil),
			}),
		},
	}

	ds.Read(ctx, datasource.ReadRequest{Config: cfg}, &readResp)
	require.False(t, readResp.Diagnostics.HasError(), "data source Read diagnostics: %v", readResp.Diagnostics)

	var state models.CredentialProvidersDataSourceModel
	require.False(t, readResp.State.Get(ctx, &state).HasError())
	require.Len(t, state.CredentialProviders, 4)

	require.NotNil(t, state.CredentialProviders[0].OAuthAuthorizationCode)
	assert.Equal(t, types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"), state.CredentialProviders[0].OAuthAuthorizationCode.Issuer)

	require.NotNil(t, state.CredentialProviders[1].OAuthAuthorizationCode)
	assert.True(t, state.CredentialProviders[1].OAuthAuthorizationCode.Issuer.IsNull())

	require.NotNil(t, state.CredentialProviders[2].McpUserBasedAccessToken)
	assert.Equal(t, types.StringValue("https://app.pagerduty.com/global/oauth/anonymous"), state.CredentialProviders[2].McpUserBasedAccessToken.Issuer)

	require.NotNil(t, state.CredentialProviders[3].McpUserBasedAccessToken)
	assert.True(t, state.CredentialProviders[3].McpUserBasedAccessToken.Issuer.IsNull())
}

// buildOAuthAuthCodePlanModel constructs a minimal valid OAuthAuthorizationCode
// CredentialProviderResourceModel for plan-time config validation tests.
func buildOAuthAuthCodePlanModel(issuer types.String) models.CredentialProviderResourceModel {
	return models.CredentialProviderResourceModel{
		Name:     types.StringValue("OAuth Auth Code Validate Config Test"),
		IsActive: types.BoolValue(true),
		Tags:     types.MapNull(types.StringType),
		TagsAll:  types.MapNull(types.StringType),
		OAuthAuthorizationCode: &models.CredentialProviderOAuthAuthorizationCodeModel{
			OAuthDiscoveryUrl: types.StringValue("https://aembit.io/.well-known/openid-configuration"),
			Lifetime:          31536000,
			OAuthCodeModel: models.OAuthCodeModel{
				OAuthAuthorizationUrl: types.StringValue("https://aembit.io/authorize"),
				OAuthTokenUrl:         types.StringValue("https://aembit.io/token"),
				ClientID:              types.StringValue("client-id"),
				ClientSecret:          types.StringValue("client-secret"),
				Scopes:                types.StringValue("openid"),
				Issuer:                issuer,
			},
		},
	}
}

// buildMcpUserBasedAccessTokenPlanModel constructs a minimal valid
// McpUserBasedAccessToken CredentialProviderResourceModel for plan-time config validation tests.
func buildMcpUserBasedAccessTokenPlanModel(issuer types.String) models.CredentialProviderResourceModel {
	return models.CredentialProviderResourceModel{
		Name:     types.StringValue("MCP Validate Config Test"),
		IsActive: types.BoolValue(true),
		Tags:     types.MapNull(types.StringType),
		TagsAll:  types.MapNull(types.StringType),
		McpUserBasedAccessToken: &models.CredentialProviderMcpUserBasedAccessTokenModel{
			McpServerUrl: types.StringValue("https://aembit.io/mcp"),
			OAuthCodeModel: models.OAuthCodeModel{
				OAuthAuthorizationUrl: types.StringValue("https://aembit.io/authorize"),
				OAuthTokenUrl:         types.StringValue("https://aembit.io/token"),
				ClientID:              types.StringValue("client-id"),
				Issuer:                issuer,
			},
		},
	}
}
