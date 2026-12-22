package provider

import (
	"context"
	"testing"

	"terraform-provider-aembit/internal/provider/models"
	"terraform-provider-aembit/internal/provider/validators"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

// getTrustProviderTestSchema retrieves the resource schema for trustProviderResource.
func getTrustProviderTestSchema(t *testing.T) schema.Schema {
	t.Helper()

	res := NewTrustProviderResource()
	var resp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "Schema returned unexpected diagnostics: %v", resp.Diagnostics)

	return resp.Schema
}

// getTrustProvidersDataSourceTestSchema retrieves the data source schema for trustProvidersDataSource.
func getTrustProvidersDataSourceTestSchema(t *testing.T) dsschema.Schema {
	t.Helper()

	ds := NewTrustProvidersDataSource()
	var resp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "Data source Schema returned unexpected diagnostics: %v", resp.Diagnostics)

	return resp.Schema
}

// makeTrustProviderNestedObjectValue builds a non-null tftypes.Object value for a nested attribute,
// defaulting all unspecified nested fields to null.
func makeTrustProviderNestedObjectValue(
	t *testing.T,
	attrType tftypes.Type,
	fieldOverrides map[string]tftypes.Value,
) tftypes.Value {
	t.Helper()

	nestedObjType, ok := attrType.(tftypes.Object)
	require.True(t, ok, "expected nested attribute terraform type to be tftypes.Object")

	vals := make(map[string]tftypes.Value, len(nestedObjType.AttributeTypes))
	for fieldName, fieldType := range nestedObjType.AttributeTypes {
		if override, exists := fieldOverrides[fieldName]; exists {
			vals[fieldName] = override
		} else {
			vals[fieldName] = tftypes.NewValue(fieldType, nil)
		}
	}

	return tftypes.NewValue(nestedObjType, vals)
}

// makeTrustProviderConfigRawValue builds a tftypes.Value matching the trustProviderResource schema,
// initializing unspecified attributes to null and applying any attribute overrides.
func makeTrustProviderConfigRawValue(
	ctx context.Context,
	t *testing.T,
	s schema.Schema,
	attrOverrides map[string]tftypes.Value,
) tftypes.Value {
	t.Helper()

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "expected schema terraform type to be tftypes.Object")

	vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for attrName, attrType := range objType.AttributeTypes {
		if override, exists := attrOverrides[attrName]; exists {
			vals[attrName] = override
		} else {
			vals[attrName] = tftypes.NewValue(attrType, nil)
		}
	}

	return tftypes.NewValue(objType, vals)
}

// TestUnitTrustProviderOAuthPrivateClientSchema verifies the oauth_private_client schema on both
// the aembit_trust_provider resource and the aembit_trust_providers data source.
func TestUnitTrustProviderOAuthPrivateClientSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("resource schema defines optional oauth_private_client with default zero_ui_enabled false", func(t *testing.T) {
		t.Parallel()

		s := getTrustProviderTestSchema(t)

		attrVal, ok := s.Attributes["oauth_private_client"]
		require.True(t, ok, "expected oauth_private_client attribute in resource schema")

		oauthAttr, ok := attrVal.(schema.SingleNestedAttribute)
		require.True(t, ok, "expected oauth_private_client to be schema.SingleNestedAttribute")
		require.True(t, oauthAttr.Optional, "expected oauth_private_client.Optional to be true")
		require.False(t, oauthAttr.Required, "expected oauth_private_client.Required to be false")
		require.False(t, oauthAttr.Computed, "expected oauth_private_client.Computed to be false")

		zeroUiVal, ok := oauthAttr.Attributes["zero_ui_enabled"]
		require.True(t, ok, "expected zero_ui_enabled attribute in oauth_private_client")

		zeroUiAttr, ok := zeroUiVal.(schema.BoolAttribute)
		require.True(t, ok, "expected zero_ui_enabled to be schema.BoolAttribute")
		require.True(t, zeroUiAttr.Optional, "expected zero_ui_enabled.Optional to be true")
		require.True(t, zeroUiAttr.Computed, "expected zero_ui_enabled.Computed to be true")
		require.False(t, zeroUiAttr.Required, "expected zero_ui_enabled.Required to be false")
		require.NotNil(t, zeroUiAttr.Default, "expected zero_ui_enabled.Default to be configured")

		defaultResp := &defaults.BoolResponse{}
		zeroUiAttr.Default.DefaultBool(ctx, defaults.BoolRequest{}, defaultResp)
		require.False(t, defaultResp.Diagnostics.HasError(), "DefaultBool returned unexpected diagnostics: %v", defaultResp.Diagnostics)
		require.Equal(t, types.BoolValue(false), defaultResp.PlanValue)
	})

	t.Run("data source schema defines computed oauth_private_client with computed zero_ui_enabled", func(t *testing.T) {
		t.Parallel()

		s := getTrustProvidersDataSourceTestSchema(t)

		listVal, ok := s.Attributes["trust_providers"]
		require.True(t, ok, "expected trust_providers attribute in data source schema")

		listAttr, ok := listVal.(dsschema.ListNestedAttribute)
		require.True(t, ok, "expected trust_providers to be datasource schema.ListNestedAttribute")

		oauthVal, ok := listAttr.NestedObject.Attributes["oauth_private_client"]
		require.True(t, ok, "expected oauth_private_client attribute in data source nested schema")

		oauthAttr, ok := oauthVal.(dsschema.SingleNestedAttribute)
		require.True(t, ok, "expected oauth_private_client to be datasource schema.SingleNestedAttribute")
		require.True(t, oauthAttr.Computed, "expected oauth_private_client.Computed to be true")
		require.False(t, oauthAttr.Optional, "expected oauth_private_client.Optional to be false")
		require.False(t, oauthAttr.Required, "expected oauth_private_client.Required to be false")

		zeroUiVal, ok := oauthAttr.Attributes["zero_ui_enabled"]
		require.True(t, ok, "expected zero_ui_enabled attribute in data source oauth_private_client")

		zeroUiAttr, ok := zeroUiVal.(dsschema.BoolAttribute)
		require.True(t, ok, "expected zero_ui_enabled to be datasource schema.BoolAttribute")
		require.True(t, zeroUiAttr.Computed, "expected zero_ui_enabled.Computed to be true")
		require.False(t, zeroUiAttr.Optional, "expected zero_ui_enabled.Optional to be false")
		require.False(t, zeroUiAttr.Required, "expected zero_ui_enabled.Required to be false")
	})
}

// TestUnitTrustProviderConfigValidatorsOAuthPrivateClient verifies ExactlyOneOf config validation
// for oauth_private_client on aembit_trust_provider.
func TestUnitTrustProviderConfigValidatorsOAuthPrivateClient(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := getTrustProviderTestSchema(t)
	res := &trustProviderResource{}
	configValidators := res.ConfigValidators(ctx)

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "expected schema terraform type to be tftypes.Object")

	testCases := []struct {
		name        string
		buildConfig func(t *testing.T) tftypes.Value
		expectError bool
	}{
		{
			name: "oauth_private_client alone with empty block is accepted",
			buildConfig: func(t *testing.T) tftypes.Value {
				return makeTrustProviderConfigRawValue(ctx, t, s, map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "test-oauth-private-client"),
					"oauth_private_client": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["oauth_private_client"],
						nil,
					),
				})
			},
			expectError: false,
		},
		{
			name: "oauth_private_client alone with zero_ui_enabled true is accepted",
			buildConfig: func(t *testing.T) tftypes.Value {
				return makeTrustProviderConfigRawValue(ctx, t, s, map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "test-oauth-private-client-zero-ui"),
					"oauth_private_client": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["oauth_private_client"],
						map[string]tftypes.Value{
							"zero_ui_enabled": tftypes.NewValue(tftypes.Bool, true),
						},
					),
				})
			},
			expectError: false,
		},
		{
			name: "oauth_private_client combined with oidc_id_token is rejected",
			buildConfig: func(t *testing.T) tftypes.Value {
				return makeTrustProviderConfigRawValue(ctx, t, s, map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "test-conflict-oidc"),
					"oauth_private_client": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["oauth_private_client"],
						map[string]tftypes.Value{
							"zero_ui_enabled": tftypes.NewValue(tftypes.Bool, false),
						},
					),
					"oidc_id_token": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["oidc_id_token"],
						map[string]tftypes.Value{
							"issuer": tftypes.NewValue(tftypes.String, "https://issuer.example.com"),
						},
					),
				})
			},
			expectError: true,
		},
		{
			name: "oauth_private_client combined with aws_role is rejected",
			buildConfig: func(t *testing.T) tftypes.Value {
				return makeTrustProviderConfigRawValue(ctx, t, s, map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "test-conflict-aws-role"),
					"oauth_private_client": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["oauth_private_client"],
						nil,
					),
					"aws_role": makeTrustProviderNestedObjectValue(
						t,
						objType.AttributeTypes["aws_role"],
						map[string]tftypes.Value{
							"account_id": tftypes.NewValue(tftypes.String, "123456789012"),
						},
					),
				})
			},
			expectError: true,
		},
		{
			name: "no provider type block configured is rejected",
			buildConfig: func(t *testing.T) tftypes.Value {
				return makeTrustProviderConfigRawValue(ctx, t, s, map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "test-missing-provider"),
				})
			},
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Raw:    tc.buildConfig(t),
					Schema: s,
				},
			}
			var allDiags diag.Diagnostics
			for _, v := range configValidators {
				validatorResp := &resource.ValidateConfigResponse{}
				v.ValidateResource(ctx, req, validatorResp)
				allDiags.Append(validatorResp.Diagnostics...)
			}

			if tc.expectError {
				require.True(t, allDiags.HasError(), "expected ExactlyOneOf validation error, got none")
			} else {
				require.False(t, allDiags.HasError(), "unexpected validation diagnostics: %v", allDiags)
			}
		})
	}
}

// TestUnitTrustProviderOAuthPrivateClientRoundTrip verifies model-to-DTO and DTO-to-model conversion
// for OAuthPrivateClient trust providers.
func TestUnitTrustProviderOAuthPrivateClientRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const (
		existingID    = "11111111-2222-3333-4444-555555555555"
		resourceSetID = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		tenant        = "mytenant"
		stackDomain   = "useast2.aembit.io"
	)

	testCases := []struct {
		name                  string
		externalID            *string
		zeroUiInput           types.Bool
		expectedZeroUiEnabled bool
	}{
		{
			name:                  "create with zero_ui_enabled false",
			externalID:            nil,
			zeroUiInput:           types.BoolValue(false),
			expectedZeroUiEnabled: false,
		},
		{
			name:                  "update with zero_ui_enabled true",
			externalID:            ptrString(existingID),
			zeroUiInput:           types.BoolValue(true),
			expectedZeroUiEnabled: true,
		},
		{
			name:                  "null zero_ui_enabled defaults to false in DTO",
			externalID:            ptrString(existingID),
			zeroUiInput:           types.BoolNull(),
			expectedZeroUiEnabled: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			inputModel := models.TrustProviderResourceModel{
				Name:          types.StringValue("OAuth Private Client Provider"),
				Description:   types.StringValue("Unit test description"),
				IsActive:      types.BoolValue(true),
				ResourceSetId: types.StringValue(resourceSetID),
				Tags:          types.MapNull(types.StringType),
				OAuthPrivateClient: &models.TrustProviderOAuthPrivateClientModel{
					ZeroUiEnabled: tc.zeroUiInput,
				},
			}

			dto, err := convertTrustProviderModelToDTO(ctx, inputModel, tc.externalID, nil)
			require.NoError(t, err)
			require.Equal(t, "OAuthPrivateClient", dto.Provider)
			require.Equal(t, tc.expectedZeroUiEnabled, dto.ZeroUiEnabled)
			require.NotNil(t, dto.MatchRules, "expected non-nil empty MatchRules slice")
			require.Empty(t, dto.MatchRules)
			require.Equal(t, "OAuth Private Client Provider", dto.Name)
			require.Equal(t, "Unit test description", dto.Description)
			require.True(t, dto.IsActive)
			require.Equal(t, resourceSetID, dto.ResourceSet)

			if tc.externalID != nil {
				require.Equal(t, *tc.externalID, dto.ExternalID)
			} else {
				require.Empty(t, dto.ExternalID)
				dto.ExternalID = existingID
			}

			roundTripModel := convertTrustProviderDTOToModel(ctx, dto, &inputModel, tenant, stackDomain)
			require.Equal(t, types.StringValue(existingID), roundTripModel.ID)
			require.Equal(t, types.StringValue("OAuth Private Client Provider"), roundTripModel.Name)
			require.Equal(t, types.StringValue("Unit test description"), roundTripModel.Description)
			require.Equal(t, types.BoolValue(true), roundTripModel.IsActive)
			require.Equal(t, types.StringValue(resourceSetID), roundTripModel.ResourceSetId)
			require.NotNil(t, roundTripModel.OAuthPrivateClient)
			require.Equal(t, types.BoolValue(tc.expectedZeroUiEnabled), roundTripModel.OAuthPrivateClient.ZeroUiEnabled)
			require.Nil(t, roundTripModel.OidcIdToken)
			require.Nil(t, roundTripModel.AwsRole)
			require.Nil(t, roundTripModel.CertificateSignedAttestation)
			require.Equal(
				t,
				types.StringValue("aembit:useast2:mytenant:identity:oauth_private_client:"+existingID),
				roundTripModel.ClientID,
			)
		})
	}
}

// TestUnitTrustProviderOAuthPrivateClientClientID verifies client_id ARN computation for
// OAuthPrivateClient trust providers across valid and empty tenant/stack inputs.
func TestUnitTrustProviderOAuthPrivateClientClientID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const externalID = "11111111-2222-3333-4444-555555555555"

	testCases := []struct {
		name             string
		tenant           string
		stackDomain      string
		expectedClientID types.String
		expectRegexMatch bool
	}{
		{
			name:             "non-empty tenant and multi-segment stack domain computes ARN",
			tenant:           "abc123",
			stackDomain:      "useast2.aembit.io",
			expectedClientID: types.StringValue("aembit:useast2:abc123:identity:oauth_private_client:" + externalID),
			expectRegexMatch: true,
		},
		{
			name:             "mixed-case stack domain lowercases stack prefix",
			tenant:           "my-tenant_1",
			stackDomain:      "UsWest2.Aembit.IO",
			expectedClientID: types.StringValue("aembit:uswest2:my-tenant_1:identity:oauth_private_client:" + externalID),
			expectRegexMatch: true,
		},
		{
			name:             "single-segment stack domain computes ARN",
			tenant:           "tenant01",
			stackDomain:      "devstack",
			expectedClientID: types.StringValue("aembit:devstack:tenant01:identity:oauth_private_client:" + externalID),
			expectRegexMatch: true,
		},
		{
			name:             "empty tenant leaves client_id null",
			tenant:           "",
			stackDomain:      "useast2.aembit.io",
			expectedClientID: types.StringNull(),
			expectRegexMatch: false,
		},
		{
			name:             "empty stack domain leaves client_id null",
			tenant:           "abc123",
			stackDomain:      "",
			expectedClientID: types.StringNull(),
			expectRegexMatch: false,
		},
		{
			name:             "leading dot stack domain leaves client_id null",
			tenant:           "abc123",
			stackDomain:      ".aembit.io",
			expectedClientID: types.StringNull(),
			expectRegexMatch: false,
		},
		{
			name:             "empty tenant and empty stack domain leaves client_id null",
			tenant:           "",
			stackDomain:      "",
			expectedClientID: types.StringNull(),
			expectRegexMatch: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dto := aembit.TrustProviderDTO{
				AccessEntityDTO: aembit.AccessEntityDTO{
					EntityDTO: aembit.EntityDTO{
						ExternalID: externalID,
						Name:       "OAuth Private Client",
						IsActive:   true,
					},
				},
				Provider:      "OAuthPrivateClient",
				ZeroUiEnabled: false,
				MatchRules:    []aembit.TrustProviderMatchRuleDTO{},
			}
			planModel := &models.TrustProviderResourceModel{
				Tags: types.MapNull(types.StringType),
			}

			got := convertTrustProviderDTOToModel(ctx, dto, planModel, tc.tenant, tc.stackDomain)
			require.Equal(t, tc.expectedClientID, got.ClientID)

			if tc.expectRegexMatch {
				require.Regexp(t, validators.OAuthClientIdArnRegex, got.ClientID.ValueString())
			}
		})
	}
}

// ptrString returns a pointer to the supplied string value.
func ptrString(s string) *string {
	return &s
}
