package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testCredentialProviderAembit            = "aembit_credential_provider.aembit"
	testCredentialProviderAembitWithRefresh = "aembit_credential_provider.aembit_refresh_token_enabled"
	testCredentialProviderApiKey            = "aembit_credential_provider.api_key"
	testCredentialProviderAWS               = "aembit_credential_provider.aws"
	testCredentialProviderClaude            = "aembit_credential_provider.claude"
	testCredentialProviderOpenAi            = "aembit_credential_provider.openai"
	testCredentialProviderGCP               = "aembit_credential_provider.gcp"
	testCredentialProviderSnowflake         = "aembit_credential_provider.snowflake"
	testCredentialProviderUserPass          = "aembit_credential_provider.userpass"
	gitlabManagedAccountResourcePath        = "aembit_credential_provider.gitlab_managed_account"
	awsSecretManagerResourcePath            = "aembit_credential_provider.aws_sm_value"
	azureKeyVaultResourcePath               = "aembit_credential_provider.azure_key_vault_value_cp"
	testCredentialProviderMcpEma            = "aembit_credential_provider.mcp_ema"
	testIdentityProviderOidcMcpEma          = "aembit_identity_provider.test_idp_oidc"
)

func testDeleteCredentialProvider(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		var rs *terraform.ResourceState
		var ok bool
		var err error
		if rs, ok = s.RootModule().Resources[resourceName]; !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}
		resourceSetId := getResourceSetId(types.StringValue(rs.Primary.Attributes["resource_set_id"]), testClient)
		if ok, err = testClient.DeleteCredentialProviderV2(context.Background(), rs.Primary.ID, nil, &resourceSetId); !ok {
			return err
		}
		return nil
	}
}

func TestAccCredentialProviderResource_AembitToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/aembit/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/aembit/TestAccCredentialProviderResource.tfmod",
	)
	createFileConfig, modifyFileConfig, _ := randomizeFileConfigs(
		string(createFile),
		string(modifyFile),
		"TF Acceptance Role for Token",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: createFileConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider set values
					resource.TestCheckResourceAttr(
						testCredentialProviderAembit,
						"name",
						"TF Acceptance Aembit Token",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderAembit,
						"aembit_access_token.lifetime",
						"1800",
					),
					resource.TestCheckNoResourceAttr(
						testCredentialProviderAembit,
						"aembit_access_token.absolute_token_lifetime",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderAembit, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembit,
						"aembit_access_token.audience",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderAembit, "id"),

					resource.TestCheckResourceAttr(
						testCredentialProviderAembitWithRefresh,
						"name",
						"TF Acceptance Aembit Token with Refresh Support",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderAembitWithRefresh,
						"aembit_access_token.lifetime",
						"1800",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderAembitWithRefresh,
						"aembit_access_token.absolute_token_lifetime",
						"3600",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembitWithRefresh,
						"id",
					),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembitWithRefresh,
						"aembit_access_token.audience",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembitWithRefresh,
						"id",
					),
				),
			},
			// Test Aembit API Removal causes re-create with non-empty plan
			{
				Config:             createFileConfig,
				Check:              testDeleteCredentialProvider(testCredentialProviderAembit),
				ExpectNonEmptyPlan: true,
			},
			// Recreate the resource from the first test step
			{Config: createFileConfig},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderAembit,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: modifyFileConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderAembit,
						"name",
						"TF Acceptance Aembit Token - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembit,
						"aembit_access_token.audience",
					),

					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderAembitWithRefresh,
						"name",
						"TF Acceptance Aembit Token with Refresh Support - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAembitWithRefresh,
						"aembit_access_token.audience",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_ApiKey(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/apikey/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/apikey/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testCredentialProviderApiKey,
						"name",
						"TF Acceptance API Key",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderApiKey, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderApiKey, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderApiKey,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderApiKey,
						"name",
						"TF Acceptance API Key - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_AwsSTS(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/credential/aws/TestAccCredentialProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/aws/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential set values
					resource.TestCheckResourceAttr(
						testCredentialProviderAWS,
						"name",
						"TF Acceptance AWS STS",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderAWS,
						"aws_sts.lifetime",
						"1800",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderAWS, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAWS,
						"aws_sts.oidc_issuer",
					),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAWS,
						"aws_sts.token_audience",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderAWS, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderAWS,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderAWS,
						"name",
						"TF Acceptance AWS STS - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderAWS, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAWS,
						"aws_sts.oidc_issuer",
					),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderAWS,
						"aws_sts.token_audience",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_GoogleWorkload(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/credential/gcp/TestAccCredentialProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/gcp/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider set values
					resource.TestCheckResourceAttr(
						testCredentialProviderGCP,
						"name",
						"TF Acceptance GCP Workload",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderGCP,
						"google_workload_identity.lifetime",
						"1800",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderGCP, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderGCP,
						"google_workload_identity.oidc_issuer",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderGCP, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderGCP,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderGCP,
						"name",
						"TF Acceptance GCP Workload - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderGCP, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderGCP,
						"google_workload_identity.oidc_issuer",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_AzureEntraToken(t *testing.T) {
	t.Parallel()
	const credentialProviderName string = "aembit_credential_provider.ae"
	createFile, _ := os.ReadFile(
		"../../tests/credential/azure-entra/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/azure-entra/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider set values
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"name",
						"TF Acceptance Azure Entra Workload",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.audience",
						"audience",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.subject",
						"subject",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.scope",
						"scope",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.azure_tenant",
						"00000000-0000-0000-0000-000000000000",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.client_id",
						"00000000-0000-0000-0000-000000000000",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						credentialProviderName,
						"azure_entra_workload_identity.oidc_issuer",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(credentialProviderName, "id"),
				),
			},
			// ImportState testing
			{ResourceName: credentialProviderName, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"name",
						"TF Acceptance Azure Entra Workload - Modified",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.audience",
						"new audience",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.subject",
						"new subject",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.scope",
						"new scope",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.azure_tenant",
						"11111111-1111-1111-1111-111111111111",
					),
					resource.TestCheckResourceAttr(
						credentialProviderName,
						"azure_entra_workload_identity.client_id",
						"11111111-1111-1111-1111-111111111111",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						credentialProviderName,
						"azure_entra_workload_identity.oidc_issuer",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(credentialProviderName, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_SnowflakeToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/snowflake/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/snowflake/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testCredentialProviderSnowflake,
						"name",
						"TF Acceptance Snowflake Token",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderSnowflake, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderSnowflake,
						"snowflake_jwt.alter_user_command",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderSnowflake, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderSnowflake,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderSnowflake,
						"name",
						"TF Acceptance Snowflake Token - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderSnowflake, "id"),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderSnowflake,
						"snowflake_jwt.alter_user_command",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

const (
	testOAuthClientCredentialsAuthHeader string = "aembit_credential_provider.oauth_authHeader"
	testOAuthClientCredentialsPostBody   string = "aembit_credential_provider.oauth_postBody"
)

func TestAccCredentialProviderResource_OAuthClientCredentialsAuthHeader(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/oauth-client-credentials/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/oauth-client-credentials/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testOAuthClientCredentialsAuthHeader,
						"name",
						"TF Acceptance OAuth",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testOAuthClientCredentialsAuthHeader, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testOAuthClientCredentialsAuthHeader, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testOAuthClientCredentialsAuthHeader,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testOAuthClientCredentialsAuthHeader,
						"name",
						"TF Acceptance OAuth - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_OAuthClientCredentialsPostBody(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/oauth-client-credentials/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/oauth-client-credentials/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testOAuthClientCredentialsPostBody,
						"name",
						"TF Acceptance OAuth",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testOAuthClientCredentialsPostBody, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testOAuthClientCredentialsPostBody, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testOAuthClientCredentialsPostBody,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testOAuthClientCredentialsPostBody,
						"name",
						"TF Acceptance OAuth - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

const (
	testOAuthAuthCodeResource              = "aembit_credential_provider.oauth_authorization_code"
	testOAuthAuthCodeEmptyCustomParameters = "aembit_credential_provider.oauth_authorization_code_empty_custom_parameters"
	testOAuthAuthCodeUserAuthUrl           = "oauth_authorization_code.user_authorization_url"
	testOAuthAuthCodeFinalCallbackUrl      = "oauth_authorization_code.final_callback_url"
	testOAuthAuthCodeIssuer                = "oauth_authorization_code.issuer"
)

func TestAccCredentialProviderResource_OAuthAuthorizationCode(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/oauth-authorization-code/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/oauth-authorization-code/TestAccCredentialProviderResource.tfmod",
	)

	firstID := uuid.New().String()
	secondID := uuid.New().String()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: strings.ReplaceAll(
					strings.ReplaceAll(string(createFile), "replace-with-uuid-first", firstID),
					"replace-with-uuid-second",
					secondID,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						"name",
						"TF Acceptance OAuth Authorization Code",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testOAuthAuthCodeResource, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testOAuthAuthCodeResource, "id"),
					// Verify we get back a user_authorization_url
					resource.TestCheckResourceAttrSet(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeUserAuthUrl,
					),
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeFinalCallbackUrl,
						"https://aembit.io/final-callback",
					),
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeIssuer,
						"https://app.pagerduty.com/global/oauth/anonymous",
					),
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeEmptyCustomParameters,
						"name",
						"TF Acceptance OAuth Authorization Code",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testOAuthAuthCodeEmptyCustomParameters, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testOAuthAuthCodeEmptyCustomParameters, "id"),
					// Verify we get back a user_authorization_url
					resource.TestCheckResourceAttrSet(
						testOAuthAuthCodeEmptyCustomParameters,
						testOAuthAuthCodeUserAuthUrl,
					),
					resource.TestCheckNoResourceAttr(
						testOAuthAuthCodeEmptyCustomParameters,
						testOAuthAuthCodeIssuer,
					),
				),
			},
			// ImportState testing
			{ResourceName: testOAuthAuthCodeResource, ImportState: true, ImportStateVerify: false},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						"name",
						"TF Acceptance OAuth Authorization Code - Modified",
					),
					// Verify we get back a user_authorization_url
					resource.TestCheckResourceAttrSet(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeUserAuthUrl,
					),
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeFinalCallbackUrl,
						"https://aembit.io/final-callback-updated",
					),
					resource.TestCheckResourceAttr(
						testOAuthAuthCodeResource,
						testOAuthAuthCodeIssuer,
						"https://app.pagerduty.com/global/oauth/anonymous-updated",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

const (
	testMcpUserBasedAccessTokenResource              = "aembit_credential_provider.mcp_user_based_access_token"
	testMcpUserBasedAccessTokenEmptyCustomParameters = "aembit_credential_provider.mcp_user_based_access_token_empty_custom_parameters"
	testMcpUserBasedAccessTokenRevocationUrl         = "mcp_user_based_access_token.oauth_revocation_url"
	testMcpUserBasedAccessTokenIssuer                = "mcp_user_based_access_token.issuer"
)

func TestAccCredentialProviderResource_McpUserBasedAccessToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/mcp-user-based-access-token/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/mcp-user-based-access-token/TestAccCredentialProviderResource.tfmod",
	)
	explicitEmptyRevocationUrlFile := regexp.MustCompile(
		`(?m)^(\s*oauth_revocation_url\s*=).*$`,
	).ReplaceAllString(string(modifyFile), `$1 ""`)
	if !strings.Contains(explicitEmptyRevocationUrlFile, `oauth_revocation_url = ""`) {
		t.Fatalf("failed to set empty oauth_revocation_url in modify config")
	}
	clearRevocationUrlFile := regexp.MustCompile(
		`(?m)^\s*oauth_revocation_url\s*=.*\r?\n`,
	).ReplaceAllString(string(modifyFile), "")
	if strings.Contains(clearRevocationUrlFile, "oauth_revocation_url") {
		t.Fatalf("failed to strip oauth_revocation_url from modify config")
	}

	firstID := uuid.New().String()
	secondID := uuid.New().String()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: strings.ReplaceAll(
					strings.ReplaceAll(string(createFile), "replace-with-uuid-first", firstID),
					"replace-with-uuid-second",
					secondID,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						"name",
						"TF Acceptance McpUserBasedAccessToken",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testMcpUserBasedAccessTokenResource, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testMcpUserBasedAccessTokenResource, "id"),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenRevocationUrl,
						"https://aembit.io/revoke",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenIssuer,
						"https://app.pagerduty.com/global/oauth/anonymous",
					),
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenEmptyCustomParameters,
						"name",
						"TF Acceptance McpUserBasedAccessToken",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						testMcpUserBasedAccessTokenEmptyCustomParameters,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						testMcpUserBasedAccessTokenEmptyCustomParameters,
						"id",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenEmptyCustomParameters,
						testMcpUserBasedAccessTokenRevocationUrl,
						"",
					),
					resource.TestCheckNoResourceAttr(
						testMcpUserBasedAccessTokenEmptyCustomParameters,
						testMcpUserBasedAccessTokenIssuer,
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      testMcpUserBasedAccessTokenResource,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						"name",
						"TF Acceptance McpUserBasedAccessToken - Modified",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenRevocationUrl,
						"https://aembit.io/revoke-updated",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenIssuer,
						"https://app.pagerduty.com/global/oauth/anonymous-updated",
					),
				),
			},
			// Clear oauth_revocation_url explicitly with "" and Read testing
			{
				Config: explicitEmptyRevocationUrlFile,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						"name",
						"TF Acceptance McpUserBasedAccessToken - Modified",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenRevocationUrl,
						"",
					),
				),
			},
			// Clear oauth_revocation_url by omission and Read testing
			{
				Config: clearRevocationUrlFile,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						"name",
						"TF Acceptance McpUserBasedAccessToken - Modified",
					),
					resource.TestCheckResourceAttr(
						testMcpUserBasedAccessTokenResource,
						testMcpUserBasedAccessTokenRevocationUrl,
						"",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_McpUserBasedAccessToken_InvalidRevocationUrl(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/mcp-user-based-access-token/TestAccCredentialProviderResource_InvalidRevocationUrl.tf",
	)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`must be a valid\s+https url`),
			},
		},
	})
}

func TestAccCredentialProviderResource_UsernamePassword(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/userpass/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/userpass/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						testCredentialProviderUserPass,
						"name",
						"TF Acceptance Username Password",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderUserPass, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(testCredentialProviderUserPass, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderUserPass,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderUserPass,
						"name",
						"TF Acceptance Username Password - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_ManagedGitlabAccount(t *testing.T) {
	t.Skip("skipping test until we figure out a way to handle the GitLab tokens appropriately")

	createFile, _ := os.ReadFile(
		"../../tests/credential/gitlab-managed-account/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/gitlab-managed-account/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						gitlabManagedAccountResourcePath,
						"name",
						"TF Acceptance Managed Gitlab Account",
					),
					resource.TestCheckResourceAttr(
						gitlabManagedAccountResourcePath,
						"managed_gitlab_account.service_account_username",
						"test_service_account",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(gitlabManagedAccountResourcePath, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(gitlabManagedAccountResourcePath, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      gitlabManagedAccountResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						gitlabManagedAccountResourcePath,
						"name",
						"TF Acceptance Managed Gitlab Account - Updated",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccAwsSecretsManagerValueCP(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/aws-secrets-manager/TestAwsSecretsManagerValueResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/aws-secrets-manager/TestAwsSecretsManagerValueResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"name",
						"TF Acceptance AWS Secrets Manager Value CP",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"description",
						"TF Acceptance AWS Secrets Manager Value CP Description",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_arn",
						"arn:aws:secretsmanager:us-east-2:123456789012:secret:secretname-ABCDEF",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_key_1",
						"key1",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_key_2",
						"key2",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.private_network_access",
						"false",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(awsSecretManagerResourcePath, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      awsSecretManagerResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"name",
						"TF Acceptance AWS Secrets Manager Value CP - Updated",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"description",
						"TF Acceptance AWS Secrets Manager Value CP Description - Updated",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_arn",
						"arn:aws:secretsmanager:us-east-2:123456789012:secret:anothersecretname-ABCDEF",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_key_1",
						"key1-updated",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.secret_key_2",
						"key2-updated",
					),
					resource.TestCheckResourceAttr(
						awsSecretManagerResourcePath,
						"aws_secrets_manager_value.private_network_access",
						"true",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccAzureKeyVaultValueCP(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/azure-key-vault/TestAzureKeyVaultValueResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/azure-key-vault/TestAzureKeyVaultValueResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"name",
						"TF Acceptance Azure Key Vault Value CP",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"description",
						"TF Acceptance Azure Key Vault Value CP Description",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.secret_name_1",
						"secret1",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.secret_name_2",
						"secret2",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.private_network_access",
						"false",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(azureKeyVaultResourcePath, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      azureKeyVaultResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"name",
						"TF Acceptance Azure Key Vault Value CP - Updated",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"description",
						"TF Acceptance Azure Key Vault Value CP Description - Updated",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.secret_name_1",
						"secret1-updated",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.secret_name_2",
						"secret2-updated",
					),
					resource.TestCheckResourceAttr(
						azureKeyVaultResourcePath,
						"azure_key_vault_value.private_network_access",
						"true",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

const (
	vaultClientTokenResourcePath                           = "aembit_credential_provider.vault"
	vaultClientTokenResourcePath_emptyCustomClaims         = "aembit_credential_provider.vault_empty_custom_claims"
	vaultClientTokenResourcePath_nullCustomClaims          = "aembit_credential_provider.vault_null_custom_claims"
	vaultClientTokenResourcePath_dynamicSubjectProcessHash = "aembit_credential_provider.vault_dynamic_subject_process_hash"
	vaultClientTokenResourcePath_dynamicClaimProcessHash   = "aembit_credential_provider.vault_dynamic_claim_process_hash"
	oidcIdTokenResourcePath                                = "aembit_credential_provider.oidc_id_token"
	oidcIdTokenResourcePath_emptyCustomClaims              = "aembit_credential_provider.oidc_id_token_empty_custom_claims"
	oidcIdTokenResourcePath_nullCustomClaims               = "aembit_credential_provider.oidc_id_token_null_custom_claims"
	oidcIdTokenResourcePath_dynamicSubjectProcessHash      = "aembit_credential_provider.oidc_id_token_dynamic_subject_process_hash"
	oidcIdTokenResourcePath_dynamicSubjectSAML             = "aembit_credential_provider.oidc_id_token_dynamic_subject_saml"
	oidcIdTokenResourcePath_dynamicClaimProcessHash        = "aembit_credential_provider.oidc_id_token_dynamic_claim_process_hash"
	jwtSvidTokenResourcePath                               = "aembit_credential_provider.jwt_svid_token"
	jwtSvidTokenResourcePath_emptyCustomClaims             = "aembit_credential_provider.jwt_svid_token_empty_custom_claims"
	jwtSvidTokenResourcePath_nullCustomClaims              = "aembit_credential_provider.jwt_svid_token_null_custom_claims"
	jwtSvidTokenResourcePath_dynamicSubjectProcessHash     = "aembit_credential_provider.jwt_svid_token_dynamic_subject_process_hash"
	jwtSvidTokenResourcePath_dynamicClaimProcessHash       = "aembit_credential_provider.jwt_svid_token_dynamic_claim_process_hash"
	x509SvidCertificateResourcePath                        = "aembit_credential_provider.x509_svid_certificate"
)

func TestAccCredentialProviderResource_VaultClientToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/vault/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/vault/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath,
						"name",
						"TF Acceptance Vault",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(vaultClientTokenResourcePath, "id"),
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath,
						"vault_client_token.vault_forwarding",
						"",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(vaultClientTokenResourcePath, "id"),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath_emptyCustomClaims,
						"name",
						"TF Acceptance Vault - EmptyClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_emptyCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_emptyCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath_nullCustomClaims,
						"name",
						"TF Acceptance Vault - NullClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_nullCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_nullCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath_dynamicSubjectProcessHash,
						"name",
						"TF Acceptance Vault - DynamicSubjectProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath_dynamicClaimProcessHash,
						"name",
						"TF Acceptance Vault - DynamicClaimProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						vaultClientTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      vaultClientTokenResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath,
						"name",
						"TF Acceptance Vault - Modified",
					),
					// Verify Vault_Forwarding update
					resource.TestCheckResourceAttr(
						vaultClientTokenResourcePath,
						"vault_client_token.vault_forwarding",
						"conditional",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_OidcIdToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/oidc-id-token/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/oidc-id-token/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath,
						"name",
						"TF Acceptance OIDC ID Token",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(oidcIdTokenResourcePath, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(oidcIdTokenResourcePath, "id"),
					// Verify custom_claims is preserved with dynamic key_saml
					resource.TestCheckTypeSetElemNestedAttrs(
						oidcIdTokenResourcePath,
						"oidc_id_token.custom_claims.*",
						map[string]string{
							"key":        "key_saml",
							"value":      "${saml.response.issuer}",
							"value_type": "dynamic",
						},
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_emptyCustomClaims,
						"name",
						"TF Acceptance OIDC ID Token - EmptyClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_emptyCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_emptyCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_nullCustomClaims,
						"name",
						"TF Acceptance OIDC ID Token - NullClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_nullCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_nullCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_dynamicSubjectProcessHash,
						"name",
						"TF Acceptance OIDC ID Token - DynamicSubjectProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_dynamicSubjectSAML,
						"name",
						"TF Acceptance OIDC ID Token - DynamicSubjectSAML",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_dynamicSubjectSAML,
						"id",
					),
					// Verify the SAML dynamic subject is preserved.
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_dynamicSubjectSAML,
						"oidc_id_token.subject",
						"${saml.response.subject.nameId}",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath_dynamicClaimProcessHash,
						"name",
						"TF Acceptance OIDC ID Token - DynamicClaimProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						oidcIdTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
				),
			},
			// ImportState testing
			{ResourceName: oidcIdTokenResourcePath, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						oidcIdTokenResourcePath,
						"name",
						"TF Acceptance OIDC ID Token - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_JwtSvidToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/jwt-svid-token/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/jwt-svid-token/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath,
						"name",
						"TF Acceptance JWT-SVID Token",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(jwtSvidTokenResourcePath, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(jwtSvidTokenResourcePath, "id"),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath_emptyCustomClaims,
						"name",
						"TF Acceptance JWT-SVID Token - EmptyClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_emptyCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_emptyCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath_nullCustomClaims,
						"name",
						"TF Acceptance JWT-SVID Token - NullClaims",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_nullCustomClaims,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_nullCustomClaims,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath_dynamicSubjectProcessHash,
						"name",
						"TF Acceptance JWT-SVID Token - DynamicSubjectProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_dynamicSubjectProcessHash,
						"id",
					),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath_dynamicClaimProcessHash,
						"name",
						"TF Acceptance JWT-SVID Token - DynamicClaimProcessHash",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						jwtSvidTokenResourcePath_dynamicClaimProcessHash,
						"id",
					),
				),
			},
			// ImportState testing
			{ResourceName: jwtSvidTokenResourcePath, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						jwtSvidTokenResourcePath,
						"name",
						"TF Acceptance JWT-SVID Token - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_JwtSvidToken_InvalidSubject(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/jwt-svid-token/TestAccCredentialProviderResource_InvalidSubject.tf",
	)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`must be in the format`),
			},
		},
	})
}

func TestAccCredentialProviderResource_X509SvidCertificate(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/x509-svid-certificate/TestAccCredentialProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/x509-svid-certificate/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						x509SvidCertificateResourcePath,
						"name",
						"TF Acceptance X.509-SVID Certificate",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(x509SvidCertificateResourcePath, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(x509SvidCertificateResourcePath, "id"),

					// Verify Credential Provider Name
					resource.TestCheckResourceAttr(
						x509SvidCertificateResourcePath,
						"name",
						"TF Acceptance X.509-SVID Certificate",
					),

					resource.TestCheckResourceAttrSet(
						x509SvidCertificateResourcePath,
						"x509_svid_certificate.standalone_certificate_authority",
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      x509SvidCertificateResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						x509SvidCertificateResourcePath,
						"name",
						"TF Acceptance X.509-SVID Certificate - Modified",
					),

					resource.TestCheckNoResourceAttr(
						x509SvidCertificateResourcePath,
						"x509_svid_certificate.standalone_certificate_authority",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_ClaudeWif(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/credential/claude/TestAccCredentialProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/claude/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential set values
					resource.TestCheckResourceAttr(
						testCredentialProviderClaude,
						"name",
						"TF Acceptance Claude Wif",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderClaude,
						"claude_wif.lifetime",
						"3600",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderClaude,
						"claude_wif.federation_rule_id",
						"fdrl_test",
					),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderClaude,
						"claude_wif.oidc_issuer",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderClaude, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderClaude,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderClaude,
						"name",
						"TF Acceptance Claude Wif - Modified",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderClaude,
						"claude_wif.lifetime",
						"1800",
					),
					resource.TestCheckResourceAttrSet(
						testCredentialProviderClaude,
						"claude_wif.oidc_issuer",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_OpenAiWif(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/credential/openai/TestAccCredentialProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/openai/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential set values
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"name",
						"TF Acceptance OpenAI Wif",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.identity_provider_id",
						"idp_test",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.service_account_id",
						"user-test",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.audience",
						"aud_test",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderOpenAi, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderOpenAi,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"name",
						"TF Acceptance OpenAI Wif - Modified",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.identity_provider_id",
						"idp_test_mod",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.service_account_id",
						"user-test-mod",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderOpenAi,
						"openai_wif.audience",
						"aud_test_mod",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccCredentialProviderResource_OpenAiWif_InvalidIdentityProvider(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/openai/TestAccCredentialProviderResource_InvalidIdentityProvider.tf",
	)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`must be prefixed with "idp_"`),
			},
		},
	})
}

func TestAccCredentialProviderResource_OpenAiWif_InvalidServiceAccount(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/credential/openai/TestAccCredentialProviderResource_InvalidServiceAccount.tf",
	)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`must be prefixed with "user-"`),
			},
		},
	})
}

func TestAccCredentialProviderResource_McpEma(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/credential/mcp-ema/TestAccCredentialProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/credential/mcp-ema/TestAccCredentialProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Credential set values
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"name",
						"TF Acceptance MCP EMA",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.issuer",
						"https://idp.example.com",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.mcp_server_url",
						"https://mcp.example.com",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.client_id",
						"test-client-id",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.scopes",
						"openid profile email",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.authorization_url",
						"https://idp.example.com/oauth/authorize",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.token_url",
						"https://idp.example.com/oauth/token",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.introspection_url",
						"https://idp.example.com/oauth/introspect",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.is_corporate_idp",
						"true",
					),
					resource.TestCheckResourceAttrPair(
						testCredentialProviderMcpEma,
						"mcp_ema.identity_provider_id",
						testIdentityProviderOidcMcpEma,
						"id",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(testCredentialProviderMcpEma, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      testCredentialProviderMcpEma,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"name",
						"TF Acceptance MCP EMA - Modified",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.issuer",
						"https://idp-mod.example.com",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.mcp_server_url",
						"https://mcp-mod.example.com",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.client_id",
						"test-client-id-mod",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.scopes",
						"openid profile email offline_access",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.authorization_url",
						"https://idp-mod.example.com/oauth/authorize",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.token_url",
						"https://idp-mod.example.com/oauth/token",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.introspection_url",
						"https://idp-mod.example.com/oauth/introspect",
					),
					resource.TestCheckResourceAttr(
						testCredentialProviderMcpEma,
						"mcp_ema.is_corporate_idp",
						"false",
					),
					resource.TestCheckResourceAttrPair(
						testCredentialProviderMcpEma,
						"mcp_ema.identity_provider_id",
						testIdentityProviderOidcMcpEma,
						"id",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
