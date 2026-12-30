package provider

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

// getTrustProviderSecretTestSchema retrieves the resource schema for trustProviderSecretResource.
func getTrustProviderSecretTestSchema(t *testing.T) schema.Schema {
	t.Helper()

	res := NewTrustProviderSecretResource()
	var resp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "Schema returned unexpected diagnostics: %v", resp.Diagnostics)

	return resp.Schema
}

// stringToTerraformValue converts a framework types.String into a tftypes.Value.
func stringToTerraformValue(v types.String) tftypes.Value {
	if v.IsUnknown() {
		return tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	}
	if v.IsNull() {
		return tftypes.NewValue(tftypes.String, nil)
	}
	return tftypes.NewValue(tftypes.String, v.ValueString())
}

// makeTrustProviderSecretRawValue builds a tftypes.Value matching the trustProviderSecretResource schema.
func makeTrustProviderSecretRawValue(
	ctx context.Context,
	t *testing.T,
	s schema.Schema,
	m models.TrustProviderSecretResourceModel,
) tftypes.Value {
	t.Helper()

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "expected schema terraform type to be tftypes.Object")

	return tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":                stringToTerraformValue(m.ID),
		"trust_provider_id": stringToTerraformValue(m.TrustProviderID),
		"secret":            stringToTerraformValue(m.Secret),
		"name":              stringToTerraformValue(m.Name),
		"type":              stringToTerraformValue(m.Type),
		"subject":           stringToTerraformValue(m.Subject),
		"expires_at":        stringToTerraformValue(m.ExpiresAt),
		"created_at":        stringToTerraformValue(m.CreatedAt),
	})
}

// makeTrustProviderSecretNullRawValue builds a null tftypes.Value matching the trustProviderSecretResource schema.
func makeTrustProviderSecretNullRawValue(ctx context.Context, t *testing.T, s schema.Schema) tftypes.Value {
	t.Helper()

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "expected schema terraform type to be tftypes.Object")

	return tftypes.NewValue(objType, nil)
}

// TestUnitTrustProviderSecretSchema verifies schema flags, defaults, and validators for trust provider secret attributes.
func TestUnitTrustProviderSecretSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := getTrustProviderSecretTestSchema(t)

	t.Run("name attribute is optional, computed, and enforces length bounds", func(t *testing.T) {
		t.Parallel()

		attrVal, ok := s.Attributes["name"]
		require.True(t, ok, "expected name attribute in schema")

		nameAttr, ok := attrVal.(schema.StringAttribute)
		require.True(t, ok, "expected name attribute to be schema.StringAttribute")

		require.True(t, nameAttr.Optional, "expected name.Optional to be true")
		require.True(t, nameAttr.Computed, "expected name.Computed to be true")
		require.False(t, nameAttr.Required, "expected name.Required to be false")
		require.NotEmpty(t, nameAttr.Validators, "expected name to have length validator configured")

		validatorCases := []struct {
			name        string
			input       string
			expectError bool
		}{
			{
				name:        "empty string rejected",
				input:       "",
				expectError: true,
			},
			{
				name:        "single character accepted",
				input:       "a",
				expectError: false,
			},
			{
				name:        "max length 128 accepted",
				input:       strings.Repeat("a", 128),
				expectError: false,
			},
			{
				name:        "length 129 rejected",
				input:       strings.Repeat("a", 129),
				expectError: true,
			},
		}

		for _, tc := range validatorCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var resp validator.StringResponse
				req := validator.StringRequest{
					Path:        path.Root("name"),
					ConfigValue: types.StringValue(tc.input),
				}
				for _, v := range nameAttr.Validators {
					v.ValidateString(ctx, req, &resp)
				}

				if tc.expectError {
					require.True(t, resp.Diagnostics.HasError(), "expected validation error for input length %d", len(tc.input))
				} else {
					require.False(t, resp.Diagnostics.HasError(), "unexpected validation error: %v", resp.Diagnostics)
				}
			})
		}
	})

	t.Run("created_at attribute is computed only", func(t *testing.T) {
		t.Parallel()

		attrVal, ok := s.Attributes["created_at"]
		require.True(t, ok, "expected created_at attribute in schema")

		createdAtAttr, ok := attrVal.(schema.StringAttribute)
		require.True(t, ok, "expected created_at attribute to be schema.StringAttribute")

		require.True(t, createdAtAttr.Computed, "expected created_at.Computed to be true")
		require.False(t, createdAtAttr.Optional, "expected created_at.Optional to be false")
		require.False(t, createdAtAttr.Required, "expected created_at.Required to be false")
	})

	t.Run("type attribute allows Certificate, SymmetricKey, and ClientSecret with Certificate default", func(t *testing.T) {
		t.Parallel()

		attrVal, ok := s.Attributes["type"]
		require.True(t, ok, "expected type attribute in schema")

		typeAttr, ok := attrVal.(schema.StringAttribute)
		require.True(t, ok, "expected type attribute to be schema.StringAttribute")

		require.True(t, typeAttr.Optional, "expected type.Optional to be true")
		require.True(t, typeAttr.Computed, "expected type.Computed to be true")
		require.False(t, typeAttr.Required, "expected type.Required to be false")
		require.NotNil(t, typeAttr.Default, "expected type.Default to be configured")

		var defaultResp defaults.StringResponse
		typeAttr.Default.DefaultString(ctx, defaults.StringRequest{Path: path.Root("type")}, &defaultResp)
		require.False(t, defaultResp.Diagnostics.HasError(), "unexpected default diagnostics: %v", defaultResp.Diagnostics)
		require.Equal(t, types.StringValue("Certificate"), defaultResp.PlanValue)

		require.NotEmpty(t, typeAttr.Validators, "expected type to have OneOf validator configured")

		typeCases := []struct {
			name        string
			input       string
			expectError bool
		}{
			{
				name:        "Certificate accepted",
				input:       "Certificate",
				expectError: false,
			},
			{
				name:        "SymmetricKey accepted",
				input:       "SymmetricKey",
				expectError: false,
			},
			{
				name:        "ClientSecret accepted",
				input:       "ClientSecret",
				expectError: false,
			},
			{
				name:        "unsupported secret type rejected",
				input:       "InvalidType",
				expectError: true,
			},
		}

		for _, tc := range typeCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var resp validator.StringResponse
				req := validator.StringRequest{
					Path:        path.Root("type"),
					ConfigValue: types.StringValue(tc.input),
				}
				for _, v := range typeAttr.Validators {
					v.ValidateString(ctx, req, &resp)
				}

				if tc.expectError {
					require.True(t, resp.Diagnostics.HasError(), "expected validation error for type %q", tc.input)
				} else {
					require.False(t, resp.Diagnostics.HasError(), "unexpected validation error for type %q: %v", tc.input, resp.Diagnostics)
				}
			})
		}
	})

	t.Run("expires_at attribute is optional and computed", func(t *testing.T) {
		t.Parallel()

		attrVal, ok := s.Attributes["expires_at"]
		require.True(t, ok, "expected expires_at attribute in schema")

		expiresAtAttr, ok := attrVal.(schema.StringAttribute)
		require.True(t, ok, "expected expires_at attribute to be schema.StringAttribute")

		require.True(t, expiresAtAttr.Optional, "expected expires_at.Optional to be true")
		require.True(t, expiresAtAttr.Computed, "expected expires_at.Computed to be true")
		require.False(t, expiresAtAttr.Required, "expected expires_at.Required to be false")
	})

	t.Run("secret attribute remains required and sensitive", func(t *testing.T) {
		t.Parallel()

		attrVal, ok := s.Attributes["secret"]
		require.True(t, ok, "expected secret attribute in schema")

		secretAttr, ok := attrVal.(schema.StringAttribute)
		require.True(t, ok, "expected secret attribute to be schema.StringAttribute")

		require.True(t, secretAttr.Required, "expected secret.Required to be true")
		require.True(t, secretAttr.Sensitive, "expected secret.Sensitive to be true")
		require.False(t, secretAttr.Optional, "expected secret.Optional to be false")
		require.False(t, secretAttr.Computed, "expected secret.Computed to be false")
	})
}

// TestUnitTrustProviderSecretResourceModelToDTO verifies conversion from Terraform model to API DTO.
func TestUnitTrustProviderSecretResourceModelToDTO(t *testing.T) {
	t.Parallel()

	existingID := "11111111-2222-3333-4444-555555555555"
	rawSymKey := "super-secret-symmetric-key"
	encodedSymKey := base64.StdEncoding.EncodeToString([]byte(rawSymKey))
	rawRotatedKey := "rotated-symmetric-key-value"
	encodedRotatedKey := base64.StdEncoding.EncodeToString([]byte(rawRotatedKey))
	rawCert := "-----BEGIN CERTIFICATE-----\nMIIBIjANBgkq\n-----END CERTIFICATE-----"
	encodedCert := base64.StdEncoding.EncodeToString([]byte(rawCert))
	rawClientSecret := "cs_live_raw_secret_value_12345"
	rawRotatedClientSecret := "cs_live_rotated_secret_value_67890"

	testCases := []struct {
		name          string
		model         models.TrustProviderSecretResourceModel
		externalID    *string
		includeSecret bool
		expectedDTO   aembit.TrustProviderSecretDTO
	}{
		{
			name: "create includes base64-encoded secret and omits created_at",
			model: models.TrustProviderSecretResourceModel{
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawSymKey),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringNull(),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    nil,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: "",
				Name:       "primary-key",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     encodedSymKey,
			},
		},
		{
			name: "metadata-only SymmetricKey update omits secret and preserves name and external ID",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawSymKey),
				Name:            types.StringValue("renamed-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringNull(),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: false,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "renamed-key",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     "",
			},
		},
		{
			name: "SymmetricKey rotation includes base64-encoded secret",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawRotatedKey),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringNull(),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "primary-key",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     encodedRotatedKey,
			},
		},
		{
			name: "Certificate update includes base64-encoded secret",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawCert),
				Name:            types.StringValue("thumbprint-abc123"),
				Type:            types.StringValue("Certificate"),
				Subject:         types.StringValue("CN=example.com"),
				ExpiresAt:       types.StringValue("2027-04-01T00:00:00Z"),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "thumbprint-abc123",
				Type:       "Certificate",
				Subject:    "CN=example.com",
				ExpiresAt:  "2027-04-01T00:00:00Z",
				CreatedAt:  "",
				Secret:     encodedCert,
			},
		},
		{
			name: "created_at is always omitted even when populated on input model",
			model: models.TrustProviderSecretResourceModel{
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawSymKey),
				Name:            types.StringNull(),
				Type:            types.StringValue("SymmetricKey"),
				CreatedAt:       types.StringValue("2026-05-02T15:30:45Z"),
			},
			externalID:    &existingID,
			includeSecret: false,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     "",
			},
		},
		{
			name: "ClientSecret create sends raw secret without base64 encoding and maps expires_at",
			model: models.TrustProviderSecretResourceModel{
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawClientSecret),
				Name:            types.StringValue("primary-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringValue("2026-12-31T23:59:59Z"),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    nil,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: "",
				Name:       "primary-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2026-12-31T23:59:59Z",
				CreatedAt:  "",
				Secret:     rawClientSecret,
			},
		},
		{
			name: "ClientSecret create with null expires_at sends raw secret and omits expires_at",
			model: models.TrustProviderSecretResourceModel{
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawClientSecret),
				Name:            types.StringValue("no-expiry-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringNull(),
				CreatedAt:       types.StringNull(),
			},
			externalID:    nil,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: "",
				Name:       "no-expiry-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     rawClientSecret,
			},
		},
		{
			name: "ClientSecret create with unknown expires_at sends raw secret and omits expires_at",
			model: models.TrustProviderSecretResourceModel{
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawClientSecret),
				Name:            types.StringValue("unknown-expiry-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringUnknown(),
				CreatedAt:       types.StringUnknown(),
			},
			externalID:    nil,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: "",
				Name:       "unknown-expiry-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     rawClientSecret,
			},
		},
		{
			name: "ClientSecret metadata-only update omits secret and preserves name, expires_at, and external ID",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawClientSecret),
				Name:            types.StringValue("renamed-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringValue("2027-06-30T12:00:00Z"),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: false,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "renamed-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2027-06-30T12:00:00Z",
				CreatedAt:  "",
				Secret:     "",
			},
		},
		{
			name: "ClientSecret metadata-only update clearing expires_at omits both secret and expires_at",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawClientSecret),
				Name:            types.StringValue("renamed-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: false,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "renamed-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "",
				Secret:     "",
			},
		},
		{
			name: "ClientSecret rotation sends new raw secret without base64 encoding",
			model: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue(existingID),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue(rawRotatedClientSecret),
				Name:            types.StringValue("primary-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringNull(),
				ExpiresAt:       types.StringValue("2027-12-31T23:59:59Z"),
				CreatedAt:       types.StringValue("2026-04-01T10:00:00Z"),
			},
			externalID:    &existingID,
			includeSecret: true,
			expectedDTO: aembit.TrustProviderSecretDTO{
				ExternalID: existingID,
				Name:       "primary-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2027-12-31T23:59:59Z",
				CreatedAt:  "",
				Secret:     rawRotatedClientSecret,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := convertTrustProviderSecretResourceModelToDTO(tc.model, tc.externalID, tc.includeSecret)
			require.Equal(t, tc.expectedDTO, got)
			require.Empty(t, got.CreatedAt, "expected CreatedAt to always be omitted from outgoing DTO")
		})
	}
}

// TestUnitTrustProviderSecretDTOToModel verifies conversion from API DTO to Terraform model.
func TestUnitTrustProviderSecretDTOToModel(t *testing.T) {
	t.Parallel()

	dto := aembit.TrustProviderSecretDTO{
		ExternalID: "11111111-2222-3333-4444-555555555555",
		Name:       "primary-key",
		Type:       "SymmetricKey",
		Subject:    "",
		ExpiresAt:  "",
		CreatedAt:  "2026-04-01T12:34:56Z",
	}

	planModel := &models.TrustProviderSecretResourceModel{
		TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
		Secret:          types.StringValue("my-secret-value"),
		Name:            types.StringValue("primary-key"),
		Type:            types.StringValue("SymmetricKey"),
	}

	testCases := []struct {
		name      string
		dto       aembit.TrustProviderSecretDTO
		planModel *models.TrustProviderSecretResourceModel
		expected  models.TrustProviderSecretResourceModel
	}{
		{
			name:      "non-nil planModel maps CreatedAt and preserves Secret and TrustProviderID",
			dto:       dto,
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56Z"),
			},
		},
		{
			name:      "nil planModel maps CreatedAt and sets Secret to null",
			dto:       dto,
			planModel: nil,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringNull(),
				Secret:          types.StringNull(),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56Z"),
			},
		},
		{
			name: "POST 7-digit UTC timestamp normalizes to microsecond UTC RFC3339Nano",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "primary-key",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "2026-12-15T18:38:53.0316868Z",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-12-15T18:38:53.031686Z"),
			},
		},
		{
			name: "GET 6-digit zone-less timestamp normalizes to microsecond UTC RFC3339Nano",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "primary-key",
				Type:       "SymmetricKey",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "2026-12-15T18:38:53.031686",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-key"),
				Type:            types.StringValue("SymmetricKey"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-12-15T18:38:53.031686Z"),
			},
		},
		{
			name: "ClientSecret normalizes both created_at and expires_at from RFC 3339 offsets with sub-microsecond truncation",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "primary-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2026-12-31T23:59:59.6543219+02:00",
				CreatedAt:  "2026-04-01T14:34:56.1234568+02:00",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue("2026-12-31T21:59:59.654321Z"),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56.123456Z"),
			},
		},
		{
			name: "ClientSecret normalizes both created_at and expires_at from zone-less GET microsecond timestamps",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "primary-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2026-12-31T23:59:59.123456",
				CreatedAt:  "2026-04-01T12:34:56.654321",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue("2026-12-31T23:59:59.123456Z"),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56.654321Z"),
			},
		},
		{
			name: "ClientSecret strips trailing fractional zeros on both created_at and expires_at",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "primary-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "2026-12-31T23:59:59.0000005Z",
				CreatedAt:  "2026-04-01T12:34:56.1230009Z",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("primary-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue("2026-12-31T23:59:59Z"),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56.123Z"),
			},
		},
		{
			name: "ClientSecret preserves empty expires_at when server returns no expiration",
			dto: aembit.TrustProviderSecretDTO{
				ExternalID: "11111111-2222-3333-4444-555555555555",
				Name:       "no-expiry-client-secret",
				Type:       "ClientSecret",
				Subject:    "",
				ExpiresAt:  "",
				CreatedAt:  "2026-04-01T12:34:56.000000",
			},
			planModel: planModel,
			expected: models.TrustProviderSecretResourceModel{
				ID:              types.StringValue("11111111-2222-3333-4444-555555555555"),
				TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
				Secret:          types.StringValue("my-secret-value"),
				Name:            types.StringValue("no-expiry-client-secret"),
				Type:            types.StringValue("ClientSecret"),
				Subject:         types.StringValue(""),
				ExpiresAt:       types.StringValue(""),
				CreatedAt:       types.StringValue("2026-04-01T12:34:56Z"),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := convertTrustProviderSecretDTOToModel(tc.dto, tc.planModel)
			require.Equal(t, tc.expected, got)
		})
	}
}

// TestUnitTrustProviderSecretNormalizeTimestamp verifies canonical UTC microsecond normalization for secret timestamps.
func TestUnitTrustProviderSecretNormalizeTimestamp(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		raw      string
		expected string
	}{
		{
			name:     "7-digit UTC POST timestamp truncates to microseconds",
			raw:      "2026-12-15T18:38:53.0316868Z",
			expected: "2026-12-15T18:38:53.031686Z",
		},
		{
			name:     "6-digit zone-less DB GET timestamp normalizes to UTC RFC3339Nano",
			raw:      "2026-12-15T18:38:53.031686",
			expected: "2026-12-15T18:38:53.031686Z",
		},
		{
			name:     "second 7-digit UTC POST timestamp truncates to microseconds",
			raw:      "2026-12-15T18:38:53.0242566Z",
			expected: "2026-12-15T18:38:53.024256Z",
		},
		{
			name:     "second 6-digit zone-less DB GET timestamp normalizes to UTC RFC3339Nano",
			raw:      "2026-12-15T18:38:53.024256",
			expected: "2026-12-15T18:38:53.024256Z",
		},
		{
			name:     "UTC timestamp with trailing zeros strips trailing zeros",
			raw:      "2026-12-15T18:38:53.0316000Z",
			expected: "2026-12-15T18:38:53.0316Z",
		},
		{
			name:     "zone-less timestamp with stripped trailing zeros matches UTC form",
			raw:      "2026-12-15T18:38:53.0316",
			expected: "2026-12-15T18:38:53.0316Z",
		},
		{
			name:     "whole seconds UTC timestamp remains unchanged",
			raw:      "2026-12-15T18:38:53Z",
			expected: "2026-12-15T18:38:53Z",
		},
		{
			name:     "whole seconds zone-less timestamp normalizes to UTC",
			raw:      "2026-12-15T18:38:53",
			expected: "2026-12-15T18:38:53Z",
		},
		{
			name:     "non-UTC timezone offset converts to UTC and truncates to microseconds",
			raw:      "2026-12-15T21:38:53.0316868+03:00",
			expected: "2026-12-15T18:38:53.031686Z",
		},
		{
			name:     "all-zero fractional UTC timestamp strips fractional seconds",
			raw:      "2026-12-31T23:59:59.0000000Z",
			expected: "2026-12-31T23:59:59Z",
		},
		{
			name:     "all-zero fractional zone-less timestamp normalizes to whole-second UTC",
			raw:      "2026-12-31T23:59:59.000000",
			expected: "2026-12-31T23:59:59Z",
		},
		{
			name:     "empty string returns empty string",
			raw:      "",
			expected: "",
		},
		{
			name:     "unparseable string returns unchanged",
			raw:      "not-a-timestamp",
			expected: "not-a-timestamp",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeTrustProviderSecretTimestamp(tc.raw)
			require.Equal(t, tc.expected, got)
		})
	}
}

// TestUnitTrustProviderSecretValidateConfig verifies ValidateConfig rules for name, type, and expires_at combinations.
func TestUnitTrustProviderSecretValidateConfig(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := getTrustProviderSecretTestSchema(t)
	res := &trustProviderSecretResource{}

	baseModel := func(secretType, secretName, expiresAt types.String) models.TrustProviderSecretResourceModel {
		return models.TrustProviderSecretResourceModel{
			ID:              types.StringNull(),
			TrustProviderID: types.StringValue("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
			Secret:          types.StringValue("secret-value"),
			Name:            secretName,
			Type:            secretType,
			Subject:         types.StringNull(),
			ExpiresAt:       expiresAt,
			CreatedAt:       types.StringNull(),
		}
	}

	testCases := []struct {
		name               string
		model              models.TrustProviderSecretResourceModel
		expectError        bool
		expectedPath       path.Path
		expectedErrSummary string
	}{
		{
			name:        "valid named SymmetricKey",
			model:       baseModel(types.StringValue("SymmetricKey"), types.StringValue("primary-key"), types.StringNull()),
			expectError: false,
		},
		{
			name:        "omitted name on explicit Certificate",
			model:       baseModel(types.StringValue("Certificate"), types.StringNull(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "omitted name on omitted default type",
			model:       baseModel(types.StringNull(), types.StringNull(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "omitted name on SymmetricKey",
			model:       baseModel(types.StringValue("SymmetricKey"), types.StringNull(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "unknown name on Certificate",
			model:       baseModel(types.StringValue("Certificate"), types.StringUnknown(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "unknown name on SymmetricKey",
			model:       baseModel(types.StringValue("SymmetricKey"), types.StringUnknown(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "unknown type with valid name",
			model:       baseModel(types.StringUnknown(), types.StringValue("primary-key"), types.StringNull()),
			expectError: false,
		},
		{
			name:        "unknown type with unknown name",
			model:       baseModel(types.StringUnknown(), types.StringUnknown(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with name and omitted expires_at",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringNull()),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with unknown name",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringUnknown(), types.StringNull()),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with canonical whole-second UTC expires_at",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59Z")),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with canonical microsecond UTC expires_at",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59.123456Z")),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with canonical fractional UTC expires_at without trailing zeros",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59.12Z")),
			expectError: false,
		},
		{
			name:        "valid ClientSecret with unknown expires_at",
			model:       baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringUnknown()),
			expectError: false,
		},
		{
			name:        "unknown expires_at on Certificate allowed",
			model:       baseModel(types.StringValue("Certificate"), types.StringNull(), types.StringUnknown()),
			expectError: false,
		},
		{
			name:        "unknown expires_at on SymmetricKey allowed",
			model:       baseModel(types.StringValue("SymmetricKey"), types.StringValue("primary-key"), types.StringUnknown()),
			expectError: false,
		},
		{
			name:        "unknown type with canonical UTC expires_at allowed",
			model:       baseModel(types.StringUnknown(), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59Z")),
			expectError: false,
		},
		{
			name:               "explicit name rejected when type is Certificate",
			model:              baseModel(types.StringValue("Certificate"), types.StringValue("cert-name"), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name Configuration",
		},
		{
			name:               "explicit name rejected when type is omitted and defaults to Certificate",
			model:              baseModel(types.StringNull(), types.StringValue("cert-name"), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name Configuration",
		},
		{
			name:               "null name rejected when type is ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringNull(), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Missing Required Secret Name",
		},
		{
			name:               "empty name rejected for ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue(""), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "whitespace-only name rejected for ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("   "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "leading whitespace name rejected for ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue(" client-secret"), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "trailing whitespace name rejected for ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("client-secret "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "leading and trailing whitespace name rejected for ClientSecret",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue(" client-secret "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "whitespace-only name rejected for SymmetricKey",
			model:              baseModel(types.StringValue("SymmetricKey"), types.StringValue("   "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "leading whitespace name rejected for SymmetricKey",
			model:              baseModel(types.StringValue("SymmetricKey"), types.StringValue(" padded-key"), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "trailing whitespace name rejected for SymmetricKey",
			model:              baseModel(types.StringValue("SymmetricKey"), types.StringValue("padded-key "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "leading and trailing whitespace name rejected for SymmetricKey",
			model:              baseModel(types.StringValue("SymmetricKey"), types.StringValue(" padded-key "), types.StringNull()),
			expectError:        true,
			expectedPath:       path.Root("name"),
			expectedErrSummary: "Invalid Secret Name",
		},
		{
			name:               "explicit expires_at rejected when type is Certificate",
			model:              baseModel(types.StringValue("Certificate"), types.StringNull(), types.StringValue("2026-12-31T23:59:59Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Configuration",
		},
		{
			name:               "explicit expires_at rejected when type is omitted and defaults to Certificate",
			model:              baseModel(types.StringNull(), types.StringNull(), types.StringValue("2026-12-31T23:59:59Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Configuration",
		},
		{
			name:               "explicit expires_at rejected when type is SymmetricKey",
			model:              baseModel(types.StringValue("SymmetricKey"), types.StringValue("primary-key"), types.StringValue("2026-12-31T23:59:59Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Configuration",
		},
		{
			name:               "unknown type with non-canonical expires_at rejected",
			model:              baseModel(types.StringUnknown(), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59+02:00")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects date-only non-RFC3339 value",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects zone-less timestamp",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects non-timestamp string",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("not-a-timestamp")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects non-UTC positive offset",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59+02:00")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects non-canonical +00:00 offset",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59+00:00")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects non-canonical -00:00 offset",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59-00:00")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects trailing fractional zeros",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59.123000Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects all-zero fractional seconds",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59.000000Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects sub-microsecond nanoseconds",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("2026-12-31T23:59:59.1234567Z")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
		{
			name:               "ClientSecret expires_at rejects explicit empty string",
			model:              baseModel(types.StringValue("ClientSecret"), types.StringValue("primary-client-secret"), types.StringValue("")),
			expectError:        true,
			expectedPath:       path.Root("expires_at"),
			expectedErrSummary: "Invalid Secret Expiration Timestamp",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Raw:    makeTrustProviderSecretRawValue(ctx, t, s, tc.model),
					Schema: s,
				},
			}
			resp := &resource.ValidateConfigResponse{}

			res.ValidateConfig(ctx, req, resp)

			if !tc.expectError {
				require.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
				return
			}

			require.True(t, resp.Diagnostics.HasError(), "expected diagnostic error on %s", tc.expectedPath)

			foundPathMatch := false
			for _, d := range resp.Diagnostics.Errors() {
				if withPath, ok := d.(diag.DiagnosticWithPath); ok && withPath.Path().Equal(tc.expectedPath) {
					if tc.expectedErrSummary == "" || d.Summary() == tc.expectedErrSummary {
						foundPathMatch = true
						break
					}
				}
			}
			require.True(
				t,
				foundPathMatch,
				"expected error diagnostic at %s with summary %q, got: %v",
				tc.expectedPath,
				tc.expectedErrSummary,
				resp.Diagnostics,
			)
		})
	}
}

// TestUnitTrustProviderSecretModifyPlan verifies plan modification rules for name, expires_at, and created_at.
func TestUnitTrustProviderSecretModifyPlan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := getTrustProviderSecretTestSchema(t)
	res := &trustProviderSecretResource{}

	const (
		existingID        = "11111111-2222-3333-4444-555555555555"
		trustProviderID   = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		otherProviderID   = "ffffffff-1111-2222-3333-444444444444"
		existingCreatedAt = "2026-04-01T12:34:56Z"
		thumbprintName    = "abcdef0123456789"
	)

	baseState := func() models.TrustProviderSecretResourceModel {
		return models.TrustProviderSecretResourceModel{
			ID:              types.StringValue(existingID),
			TrustProviderID: types.StringValue(trustProviderID),
			Secret:          types.StringValue("secret-v1"),
			Name:            types.StringValue(thumbprintName),
			Type:            types.StringValue("SymmetricKey"),
			Subject:         types.StringValue(""),
			ExpiresAt:       types.StringValue(""),
			CreatedAt:       types.StringValue(existingCreatedAt),
		}
	}

	t.Run("destroy plan returns early without errors", func(t *testing.T) {
		t.Parallel()

		state := baseState()
		req := resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: makeTrustProviderSecretNullRawValue(ctx, t, s), Schema: s},
			State:  tfsdk.State{Raw: makeTrustProviderSecretRawValue(ctx, t, s, state), Schema: s},
			Plan:   tfsdk.Plan{Raw: makeTrustProviderSecretNullRawValue(ctx, t, s), Schema: s},
		}
		resp := &resource.ModifyPlanResponse{
			Plan: req.Plan,
		}

		res.ModifyPlan(ctx, req, resp)

		require.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		require.True(t, resp.Plan.Raw.IsNull(), "expected destroy plan to remain null")
	})

	t.Run("create plan returns early without errors", func(t *testing.T) {
		t.Parallel()

		planModel := models.TrustProviderSecretResourceModel{
			ID:              types.StringUnknown(),
			TrustProviderID: types.StringValue(trustProviderID),
			Secret:          types.StringValue("secret-v1"),
			Name:            types.StringUnknown(),
			Type:            types.StringValue("SymmetricKey"),
			Subject:         types.StringUnknown(),
			ExpiresAt:       types.StringUnknown(),
			CreatedAt:       types.StringUnknown(),
		}
		configModel := planModel
		configModel.ID = types.StringNull()
		configModel.Name = types.StringNull()
		configModel.Subject = types.StringNull()
		configModel.ExpiresAt = types.StringNull()
		configModel.CreatedAt = types.StringNull()

		planRaw := makeTrustProviderSecretRawValue(ctx, t, s, planModel)
		req := resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: makeTrustProviderSecretRawValue(ctx, t, s, configModel), Schema: s},
			State:  tfsdk.State{Raw: makeTrustProviderSecretNullRawValue(ctx, t, s), Schema: s},
			Plan:   tfsdk.Plan{Raw: planRaw, Schema: s},
		}
		resp := &resource.ModifyPlanResponse{
			Plan: tfsdk.Plan{Raw: planRaw, Schema: s},
		}

		res.ModifyPlan(ctx, req, resp)

		require.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		require.True(t, resp.Plan.Raw.Equal(planRaw), "expected create plan to pass through unchanged")
	})

	const (
		existingExpiresAt = "2035-12-31T23:59:59Z"
		updatedExpiresAt  = "2036-06-30T12:00:00Z"
	)

	updateCases := []struct {
		name              string
		buildModels       func() (config, state, plan models.TrustProviderSecretResourceModel)
		expectedName      types.String
		expectedExpiresAt types.String
		expectedCreatedAt types.String
	}{
		{
			name: "unnamed SymmetricKey unchanged preserves state name, expires_at, and created_at with zero drift",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringUnknown()
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "SymmetricKey unchanged preserves non-empty prior state expires_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Name = types.StringValue("primary-key")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringValue("primary-key"),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-key"),
			expectedExpiresAt: types.StringValue(existingExpiresAt),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "unnamed secret rotation with new secret marks name, expires_at, and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v2"),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringValue("secret-v2")
				return config, state, plan
			},
			expectedName:      types.StringUnknown(),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "unnamed secret rotation with unknown secret marks name, expires_at, and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringUnknown(),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringUnknown(),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "named SymmetricKey metadata-only rename preserves configured name, state expires_at, and prior created_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Name = types.StringValue("old-key-name")
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringValue("new-key-name"),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringValue("new-key-name")
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("new-key-name"),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "named SymmetricKey rotation keeps configured name and marks expires_at and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Name = types.StringValue("primary-key")
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v2"),
					Name:            types.StringValue("primary-key"),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringValue("secret-v2")
				plan.Name = types.StringValue("primary-key")
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-key"),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "ClientSecret omitting expires_at when prior state had expiration plans empty expires_at and preserves created_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("ClientSecret")
				state.Name = types.StringValue("primary-client-secret")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringValue("primary-client-secret"),
					Type:            types.StringValue("ClientSecret"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-client-secret"),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "ClientSecret omitting expires_at when prior state already had empty expires_at plans empty expires_at with zero drift",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("ClientSecret")
				state.Name = types.StringValue("primary-client-secret")
				state.ExpiresAt = types.StringValue("")
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringValue("primary-client-secret"),
					Type:            types.StringValue("ClientSecret"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-client-secret"),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "ClientSecret metadata-only update preserves configured name and expires_at and prior created_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("ClientSecret")
				state.Name = types.StringValue("primary-client-secret")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringValue("renamed-client-secret"),
					Type:            types.StringValue("ClientSecret"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringValue(updatedExpiresAt),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringValue("renamed-client-secret")
				plan.ExpiresAt = types.StringValue(updatedExpiresAt)
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("renamed-client-secret"),
			expectedExpiresAt: types.StringValue(updatedExpiresAt),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "ClientSecret secret rotation with configured expires_at marks created_at unknown and keeps expires_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("ClientSecret")
				state.Name = types.StringValue("primary-client-secret")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v2"),
					Name:            types.StringValue("primary-client-secret"),
					Type:            types.StringValue("ClientSecret"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringValue(updatedExpiresAt),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringValue("secret-v2")
				plan.ExpiresAt = types.StringValue(updatedExpiresAt)
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-client-secret"),
			expectedExpiresAt: types.StringValue(updatedExpiresAt),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "ClientSecret secret rotation with omitted expires_at marks created_at unknown and plans empty expires_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("ClientSecret")
				state.Name = types.StringValue("primary-client-secret")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v2"),
					Name:            types.StringValue("primary-client-secret"),
					Type:            types.StringValue("ClientSecret"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringValue("secret-v2")
				plan.ExpiresAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue("primary-client-secret"),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "Certificate unchanged preserves state name, expires_at, and created_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("Certificate")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("Certificate"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringUnknown()
				plan.ExpiresAt = types.StringUnknown()
				plan.CreatedAt = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringValue(existingExpiresAt),
			expectedCreatedAt: types.StringValue(existingCreatedAt),
		},
		{
			name: "Certificate secret rotation marks name, expires_at, and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.Type = types.StringValue("Certificate")
				state.ExpiresAt = types.StringValue(existingExpiresAt)
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("rotated-cert-pem"),
					Name:            types.StringNull(),
					Type:            types.StringValue("Certificate"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Secret = types.StringValue("rotated-cert-pem")
				return config, state, plan
			},
			expectedName:      types.StringUnknown(),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "identity change on type while secret unchanged marks expires_at and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("Certificate"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Type = types.StringValue("Certificate")
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "identity change on trust_provider_id while secret unchanged marks expires_at and created_at unknown",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(otherProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.TrustProviderID = types.StringValue(otherProviderID)
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringUnknown(),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "upgrade from empty prior state created_at marks created_at unknown while preserving expires_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.CreatedAt = types.StringValue("")
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringUnknown(),
		},
		{
			name: "upgrade from null prior state created_at marks created_at unknown while preserving expires_at",
			buildModels: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseState()
				state.CreatedAt = types.StringNull()
				config := models.TrustProviderSecretResourceModel{
					ID:              types.StringNull(),
					TrustProviderID: types.StringValue(trustProviderID),
					Secret:          types.StringValue("secret-v1"),
					Name:            types.StringNull(),
					Type:            types.StringValue("SymmetricKey"),
					Subject:         types.StringNull(),
					ExpiresAt:       types.StringNull(),
					CreatedAt:       types.StringNull(),
				}
				plan := state
				plan.Name = types.StringUnknown()
				return config, state, plan
			},
			expectedName:      types.StringValue(thumbprintName),
			expectedExpiresAt: types.StringValue(""),
			expectedCreatedAt: types.StringUnknown(),
		},
	}

	for _, tc := range updateCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			configModel, stateModel, planModel := tc.buildModels()
			planRaw := makeTrustProviderSecretRawValue(ctx, t, s, planModel)

			req := resource.ModifyPlanRequest{
				Config: tfsdk.Config{Raw: makeTrustProviderSecretRawValue(ctx, t, s, configModel), Schema: s},
				State:  tfsdk.State{Raw: makeTrustProviderSecretRawValue(ctx, t, s, stateModel), Schema: s},
				Plan:   tfsdk.Plan{Raw: planRaw, Schema: s},
			}
			resp := &resource.ModifyPlanResponse{
				Plan: tfsdk.Plan{Raw: planRaw, Schema: s},
			}

			res.ModifyPlan(ctx, req, resp)

			require.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)

			var got models.TrustProviderSecretResourceModel
			diags := resp.Plan.Get(ctx, &got)
			require.False(t, diags.HasError(), "unexpected error reading modified plan: %v", diags)
			require.Equal(t, tc.expectedName, got.Name)
			require.Equal(t, tc.expectedExpiresAt, got.ExpiresAt)
			require.Equal(t, tc.expectedCreatedAt, got.CreatedAt)
		})
	}
}

// TestUnitTrustProviderSecretIsMetadataOnlySecretUpdate verifies when Update omits secret material.
func TestUnitTrustProviderSecretIsMetadataOnlySecretUpdate(t *testing.T) {
	t.Parallel()

	const (
		existingID      = "11111111-2222-3333-4444-555555555555"
		trustProviderID = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		otherProviderID = "ffffffff-1111-2222-3333-444444444444"
	)

	baseModel := func() models.TrustProviderSecretResourceModel {
		return models.TrustProviderSecretResourceModel{
			ID:              types.StringValue(existingID),
			TrustProviderID: types.StringValue(trustProviderID),
			Secret:          types.StringValue("secret-v1"),
			Name:            types.StringValue("primary-key"),
			Type:            types.StringValue("SymmetricKey"),
			Subject:         types.StringValue(""),
			ExpiresAt:       types.StringValue(""),
			CreatedAt:       types.StringValue("2026-04-01T12:34:56Z"),
		}
	}

	testCases := []struct {
		name     string
		build    func() (plan, state models.TrustProviderSecretResourceModel)
		expected bool
	}{
		{
			name: "metadata-only SymmetricKey rename returns true",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				plan := baseModel()
				plan.Name = types.StringValue("renamed-key")
				return plan, state
			},
			expected: true,
		},
		{
			name: "SymmetricKey secret rotation returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				plan := baseModel()
				plan.Secret = types.StringValue("secret-v2")
				return plan, state
			},
			expected: false,
		},
		{
			name: "SymmetricKey trust_provider_id change with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				plan := baseModel()
				plan.TrustProviderID = types.StringValue(otherProviderID)
				return plan, state
			},
			expected: false,
		},
		{
			name: "type change from Certificate to SymmetricKey with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("Certificate")
				plan := baseModel()
				plan.Type = types.StringValue("SymmetricKey")
				return plan, state
			},
			expected: false,
		},
		{
			name: "type change from SymmetricKey to Certificate with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				plan := baseModel()
				plan.Type = types.StringValue("Certificate")
				return plan, state
			},
			expected: false,
		},
		{
			name: "Certificate update with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("Certificate")
				plan := baseModel()
				plan.Type = types.StringValue("Certificate")
				return plan, state
			},
			expected: false,
		},
		{
			name: "null prior state secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Secret = types.StringNull()
				plan := baseModel()
				plan.Name = types.StringValue("renamed-key")
				return plan, state
			},
			expected: false,
		},
		{
			name: "unknown prior state secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Secret = types.StringUnknown()
				plan := baseModel()
				plan.Name = types.StringValue("renamed-key")
				return plan, state
			},
			expected: false,
		},
		{
			name: "metadata-only ClientSecret rename returns true",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				plan := state
				plan.Name = types.StringValue("renamed-client-secret")
				return plan, state
			},
			expected: true,
		},
		{
			name: "metadata-only ClientSecret expires_at update returns true",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				state.ExpiresAt = types.StringValue("2035-12-31T23:59:59Z")
				plan := state
				plan.ExpiresAt = types.StringValue("2036-06-30T12:00:00Z")
				return plan, state
			},
			expected: true,
		},
		{
			name: "metadata-only ClientSecret clearing expires_at returns true",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				state.ExpiresAt = types.StringValue("2035-12-31T23:59:59Z")
				plan := state
				plan.ExpiresAt = types.StringValue("")
				return plan, state
			},
			expected: true,
		},
		{
			name: "metadata-only ClientSecret rename and expires_at change returns true",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				state.ExpiresAt = types.StringValue("2035-12-31T23:59:59Z")
				plan := state
				plan.Name = types.StringValue("renamed-client-secret")
				plan.ExpiresAt = types.StringValue("2036-06-30T12:00:00Z")
				return plan, state
			},
			expected: true,
		},
		{
			name: "ClientSecret secret rotation returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				plan := state
				plan.Secret = types.StringValue("secret-v2")
				return plan, state
			},
			expected: false,
		},
		{
			name: "ClientSecret trust_provider_id change with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				plan := state
				plan.TrustProviderID = types.StringValue(otherProviderID)
				return plan, state
			},
			expected: false,
		},
		{
			name: "type change from SymmetricKey to ClientSecret with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				plan := baseModel()
				plan.Type = types.StringValue("ClientSecret")
				return plan, state
			},
			expected: false,
		},
		{
			name: "type change from ClientSecret to SymmetricKey with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				plan := baseModel()
				plan.Type = types.StringValue("SymmetricKey")
				return plan, state
			},
			expected: false,
		},
		{
			name: "type change from ClientSecret to Certificate with unchanged secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				plan := baseModel()
				plan.Type = types.StringValue("Certificate")
				return plan, state
			},
			expected: false,
		},
		{
			name: "ClientSecret with null prior state secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				state.Secret = types.StringNull()
				plan := state
				plan.Secret = types.StringValue("secret-v1")
				plan.Name = types.StringValue("renamed-client-secret")
				return plan, state
			},
			expected: false,
		},
		{
			name: "ClientSecret with unknown prior state secret returns false",
			build: func() (models.TrustProviderSecretResourceModel, models.TrustProviderSecretResourceModel) {
				state := baseModel()
				state.Type = types.StringValue("ClientSecret")
				state.Secret = types.StringUnknown()
				plan := state
				plan.Secret = types.StringValue("secret-v1")
				plan.Name = types.StringValue("renamed-client-secret")
				return plan, state
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			plan, state := tc.build()
			got := isMetadataOnlySecretUpdate(plan, state)
			require.Equal(t, tc.expected, got)
		})
	}
}
