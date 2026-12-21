package provider

import (
	"context"

	"terraform-provider-aembit/internal/provider/models"
	"terraform-provider-aembit/internal/provider/validators"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &credentialProvidersDataSource{}
	_ datasource.DataSourceWithConfigure = &credentialProvidersDataSource{}
)

// NewCredentialProvidersDataSource is a helper function to simplify the provider implementation.
func NewCredentialProvidersDataSource() datasource.DataSource {
	return &credentialProvidersDataSource{}
}

// credentialProvidersDataSource is the data source implementation.
type credentialProvidersDataSource struct {
	client *aembit.CloudClient
}

// Configure adds the provider configured client to the data source.
func (d *credentialProvidersDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	d.client = datasourceConfigure(req, resp)
}

// Metadata returns the data source type name.
func (d *credentialProvidersDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_credential_providers"
}

// Schema defines the schema for the resource.
func (d *credentialProvidersDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Description: "Manages an credential provider.",
		Attributes: map[string]schema.Attribute{
			"resource_set_id": schema.StringAttribute{
				Description: "ResourceSet unique identifier of the Credential Provider.",
				Optional:    true,
				Computed:    true,
			},
			"credential_providers": schema.ListNestedAttribute{
				Description: "List of credential providers.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						// ID field is required for Terraform Framework acceptance testing.
						"id": schema.StringAttribute{
							Description: "Unique identifier of the credential provider.",
							Computed:    true,
						},
						"resource_set_id": schema.StringAttribute{
							Description: "ResourceSet unique identifier of the Credential Provider.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "User-provided name of the credential provider.",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "User-provided description of the credential provider.",
							Computed:    true,
						},
						"is_active": schema.BoolAttribute{
							Description: "Active/Inactive status of the credential provider.",
							Computed:    true,
						},
						"tags":     TagsComputedMapAttribute(),
						"tags_all": TagsAllMapAttribute(),
						"aembit_access_token": schema.SingleNestedAttribute{
							Description: "Aembit Access Token type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"audience": schema.StringAttribute{
									Description: "Audience of the Credential Provider.",
									Computed:    true,
								},
								"role_id": schema.StringAttribute{
									Description: "Aembit Role ID of the Credential Provider.",
									Computed:    true,
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime of the Credential Provider.",
									Computed:    true,
								},
								"absolute_token_lifetime": schema.Int32Attribute{
									Description: "Absolute lifetime of the Credential Provider token in seconds. Enables refresh token support.",
									Computed:    true,
								},
							},
						},
						"api_key": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"api_key": schema.StringAttribute{
									Computed:  true,
									Sensitive: true,
								},
							},
						},
						"aws_sts": schema.SingleNestedAttribute{
							Description: "AWS Security Token Service Federation type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"oidc_issuer": schema.StringAttribute{
									Description: "OIDC Issuer for AWS IAM Identity Provider configuration of the Credential Provider.",
									Computed:    true,
								},
								"role_arn": schema.StringAttribute{
									Description: "AWS Role Arn to be used for the AWS Session credentials requested by the Credential Provider.",
									Computed:    true,
								},
								"token_audience": schema.StringAttribute{
									Description: "Token Audience for AWS IAM Identity Provider configuration of the Credential Provider.",
									Computed:    true,
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime (seconds) of the AWS Session credentials requested by the Credential Provider.",
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"google_workload_identity": schema.SingleNestedAttribute{
							Description: "Google Workload Identity Federation type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"oidc_issuer": schema.StringAttribute{
									Description: "OIDC Issuer for GCP Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"audience": schema.StringAttribute{
									Description: "Audience for GCP Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"service_account": schema.StringAttribute{
									Description: "Service Account email of the GCP Session credentials requested by the Credential Provider.",
									Computed:    true,
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime (seconds) of the GCP Session credentials requested by the Credential Provider.",
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"azure_entra_workload_identity": schema.SingleNestedAttribute{
							Description: "Azure Entra Workload Identity Federation type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"oidc_issuer": schema.StringAttribute{
									Description: "OIDC Issuer for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"audience": schema.StringAttribute{
									Description: "Audience for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"subject": schema.StringAttribute{
									Description: "Subject for JWT Token for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"scope": schema.StringAttribute{
									Description: "Scope for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"azure_tenant": schema.StringAttribute{
									Description: "Azure Tenant ID for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"client_id": schema.StringAttribute{
									Description: "Azure Client ID for Azure Entra Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
							},
						},
						"snowflake_jwt": schema.SingleNestedAttribute{
							Description: "JSON Web Token type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"account_id": schema.StringAttribute{
									Description: "Snowflake Account ID of the Credential Provider.",
									Computed:    true,
								},
								"username": schema.StringAttribute{
									Description: "Snowflake Username of the Credential Provider.",
									Computed:    true,
								},
								"alter_user_command": schema.StringAttribute{
									Description: "Snowflake Alter User Command generated for configuration of Snowflake by the Credential Provider.",
									Computed:    true,
								},
							},
						},
						"oauth_client_credentials": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"token_url": schema.StringAttribute{
									Computed: true,
								},
								"client_id": schema.StringAttribute{
									Computed: true,
								},
								"client_secret": schema.StringAttribute{
									Computed:  true,
									Sensitive: true,
								},
								"scopes": schema.StringAttribute{
									Computed: true,
								},
								"credential_style": schema.StringAttribute{
									Computed: true,
								},
								"custom_parameters": schema.SetNestedAttribute{
									Computed: true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
						"oauth_authorization_code": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"oauth_discovery_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_authorization_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_token_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_introspection_url": schema.StringAttribute{
									Computed: true,
								},
								"issuer": schema.StringAttribute{
									Description: "Canonical OAuth 2.0 Issuer URL used for RFC 9207 callback validation.",
									Computed:    true,
								},
								"user_authorization_url": schema.StringAttribute{
									Computed: true,
								},
								"client_id": schema.StringAttribute{
									Computed: true,
								},
								"client_secret": schema.StringAttribute{
									Computed:  true,
									Sensitive: true,
								},
								"scopes": schema.StringAttribute{
									Computed: true,
								},
								"is_pkce_required": schema.BoolAttribute{
									Computed: true,
								},
								"callback_url": schema.StringAttribute{
									Computed: true,
								},
								"final_callback_url": schema.StringAttribute{
									Computed: true,
								},
								"state": schema.StringAttribute{
									Computed: true,
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime (in seconds) of the OAuth Authorization Code credentials requested by the Credential Provider.",
									Required:    true,
								},
								"lifetime_expiration": schema.StringAttribute{
									Description: "ISO 8601 formatted Lifetime Expiration of the OAuth Authorization Code credentials requested by the Credential Provider. This expiration timer begins when the user successfully completes an authorization of the Credential Provider and will be set to the authorization time plus the Credential Provider Lifetime value at that moment.",
									Computed:    true,
								},
								"custom_parameters": schema.SetNestedAttribute{
									Computed: true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
						"mcp_user_based_access_token": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"mcp_server_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_authorization_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_token_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_introspection_url": schema.StringAttribute{
									Computed: true,
								},
								"oauth_revocation_url": schema.StringAttribute{
									Computed: true,
								},
								"issuer": schema.StringAttribute{
									Description: "Canonical OAuth 2.0 Issuer URL used for RFC 9207 callback validation.",
									Computed:    true,
								},
								"client_id": schema.StringAttribute{
									Computed: true,
								},
								"client_secret": schema.StringAttribute{
									Computed:  true,
									Sensitive: true,
								},
								"scopes": schema.StringAttribute{
									Computed: true,
								},
								"resource": schema.StringAttribute{
									Computed: true,
								},
								"is_pkce_required": schema.BoolAttribute{
									Computed: true,
								},
								"callback_url": schema.StringAttribute{
									Computed: true,
								},
								"custom_parameters": schema.SetNestedAttribute{
									Computed: true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
						"username_password": schema.SingleNestedAttribute{
							Description: "Username/Password type Credential Provider configuration.",
							Optional:    true,
							Attributes: map[string]schema.Attribute{
								"username": schema.StringAttribute{
									Description: "Username of the Credential Provider.",
									Computed:    true,
								},
								"password": schema.StringAttribute{
									Description: "Password of the Credential Provider.",
									Computed:    true,
									Sensitive:   true,
								},
							},
						},
						"vault_client_token": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"subject": schema.StringAttribute{
									Computed: true,
								},
								"subject_type": schema.StringAttribute{
									Computed: true,
								},
								"custom_claims": schema.SetNestedAttribute{
									Computed: true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime (in seconds) of the JWT Token used to authenticate to the Vault Cluster. Note: The lifetime of the retrieved Vault Client Token is managed within Vault configuration.",
									Computed:    true,
								},
								"vault_host": schema.StringAttribute{
									Computed: true,
								},
								"vault_port": schema.Int64Attribute{
									Computed: true,
								},
								"vault_tls": schema.BoolAttribute{
									Computed: true,
								},
								"vault_namespace": schema.StringAttribute{
									Computed: true,
								},
								"vault_role": schema.StringAttribute{
									Computed: true,
								},
								"vault_path": schema.StringAttribute{
									Computed: true,
								},
								"vault_forwarding": schema.StringAttribute{
									Computed: true,
								},
								"vault_private_network_access": schema.BoolAttribute{
									Computed: true,
								},
							},
						},
						"managed_gitlab_account": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"service_account_username": schema.StringAttribute{
									Description: "The name of the GitLab service account used by the Credential Provider.",
									Computed:    true,
								},
								"group_ids": schema.SetAttribute{
									Description: "The set of GitLab group IDs.",
									ElementType: types.StringType,
									Computed:    true,
								},
								"project_ids": schema.SetAttribute{
									Description: "The set of GitLab project IDs.",
									ElementType: types.StringType,
									Computed:    true,
								},
								"access_level": schema.Int32Attribute{
									Description: "The access level of authorization. Valid values: 0 (No Access), 5 (Minimal Access), 10 (Guest), 15 (Planner), 20 (Reporter), 30 (Developer), 40 (Maintainer), 50 (Owner).",
									Computed:    true,
								},
								"lifetime_in_hours": schema.Int32Attribute{
									Description: "Lifetime of the Credential Provider in hours.",
									Computed:    true,
								},
								"scope": schema.StringAttribute{
									Description: "Scope for Managed Gitlab Account configuration of the Credential Provider.",
									Computed:    true,
								},
								"credential_provider_integration_id": schema.StringAttribute{
									Description: "The unique identifier of the credential provider integration.",
									Computed:    true,
								},
							},
						},
						"oidc_id_token": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"subject": schema.StringAttribute{
									Description: "Subject for JWT Token for OIDC ID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"subject_type": schema.StringAttribute{
									Description: "Type of value for the JWT Token Subject. Possible values are `literal` or `dynamic`.",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{
											"literal",
											"dynamic",
										}...),
									},
								},
								"issuer": schema.StringAttribute{
									Description: "OIDC Issuer for OIDC ID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"lifetime_in_minutes": schema.Int32Attribute{
									Description: lifetime_in_minutes_description,
									Computed:    true,
								},
								"algorithm_type": schema.StringAttribute{
									Description: "JWT Signing algorithm type (RS256 or ES256)",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{"RS256", "ES256"}...),
									},
								},
								"audience": schema.StringAttribute{
									Description: "Audience for OIDC ID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"custom_claims": schema.SetNestedAttribute{
									Description: "Set of Custom Claims for the JWT Token",
									Computed:    true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
								"absolute_token_lifetime": schema.Int32Attribute{
									Description: "Absolute lifetime of the Credential Provider token in seconds. Enables refresh token support.",
									Computed:    true,
								},
							},
						},
						"aws_secrets_manager_value": schema.SingleNestedAttribute{
							Description: "AWS Secrets Manager Value type Credential Provider configuration. This type of credential provider" +
								" supports secret values in plaintext or JSON formats.",
							Optional: true,
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"secret_arn": schema.StringAttribute{
									Description: "ARN of the AWS Secrets Manager secret to be used by the Credential Provider.",
									Optional:    true,
									Computed:    true,
								},
								"secret_key_1": schema.StringAttribute{
									Description: "Used when an AWS Secrets Manager secret object is in JSON format. Specifies a key of an element with the secret value.",
									Optional:    true,
									Computed:    true,
								},
								"secret_key_2": schema.StringAttribute{
									Description: "Similar to `secret_key_1` but used when you need a credential provider to work with 2 secret values." +
										" For example, a username / password pair.",
									Optional: true,
									Computed: true,
								},
								"private_network_access": schema.BoolAttribute{
									Description: "Indicates that the AWS Secrets Manager is accessible via a private network only.",
									Optional:    true,
									Computed:    true,
								},
								"credential_provider_integration_id": schema.StringAttribute{
									Description: "The unique identifier of the Credential Provider Integration of type AWS IAM Role.",
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"azure_key_vault_value": schema.SingleNestedAttribute{
							Description: "Azure Key Vault Value type Credential Provider configuration. This type of credential provider supports secret values in plaintext format.",
							Optional:    true,
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"secret_name_1": schema.StringAttribute{
									Description: "Name of the Azure Key Vault secret to be used by the Credential Provider.",
									Optional:    true,
									Computed:    true,
								},
								"secret_name_2": schema.StringAttribute{
									Description: "Similar to `secret_name_1` but used when you need a credential provider to work with 2 secret values." +
										" For example, a username / password pair.",
									Optional: true,
									Computed: true,
								},
								"private_network_access": schema.BoolAttribute{
									Description: "Indicates that the Azure Key Vault is accessible via a private network only.",
									Optional:    true,
									Computed:    true,
								},
								"credential_provider_integration_id": schema.StringAttribute{
									Description: "The unique identifier of the Credential Provider Integration of type Azure Entra Federation.",
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"jwt_svid_token": schema.SingleNestedAttribute{
							Computed: true,
							Attributes: map[string]schema.Attribute{
								"subject": schema.StringAttribute{
									Description: "Subject for JWT Token for JWT-SVID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"subject_type": schema.StringAttribute{
									Description: "Type of value for the JWT Token Subject. Possible values are `literal` or `dynamic`.",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{
											"literal",
											"dynamic",
										}...),
									},
								},
								"issuer": schema.StringAttribute{
									Description: "Issuer claim for JWT-SVID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"lifetime_in_minutes": schema.Int32Attribute{
									Description: lifetime_in_minutes_description,
									Computed:    true,
								},
								"algorithm_type": schema.StringAttribute{
									Description: "JWT Signing algorithm type (RS256 or ES256)",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{"RS256", "ES256"}...),
									},
								},
								"audience": schema.StringAttribute{
									Description: "Audience for JWT-SVID Token configuration of the Credential Provider.",
									Computed:    true,
								},
								"custom_claims": schema.SetNestedAttribute{
									Description: "Set of Custom Claims for the JWT Token",
									Computed:    true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed: true,
											},
											"value": schema.StringAttribute{
												Computed: true,
											},
											"value_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
						"x509_svid_certificate": schema.SingleNestedAttribute{
							Description: "X.509-SVID Certificate type Credential Provider configuration.",
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"subject": schema.StringAttribute{
									Description: "Subject for X.509-SVID Certificate configuration of the Credential Provider.",
									Computed:    true,
								},
								"subject_type": schema.StringAttribute{
									Description: "Type of value for the X.509-SVID Certificate. Possible values are `literal` or `dynamic`.",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{
											"literal",
											"dynamic",
										}...),
									},
								},
								"spiffe_id": schema.StringAttribute{
									Description: "The SPIFFE ID of the identity to be used for the X.509-SVID. This must be a valid SPIFFE ID (e.g., 'spiffe://example.org/service').",
									Computed:    true,
									Validators: []validator.String{
										validators.SpiffeSubjectValidation(),
									},
								},
								"spiffe_id_type": schema.StringAttribute{
									Description: "Type of value for the X.509-SVID Certificate SpiffeId. Possible values are `literal` or `dynamic`.",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{
											"literal",
											"dynamic",
										}...),
									},
								},
								"lifetime_in_minutes": schema.Int32Attribute{
									Description: "Lifetime of the generated X.509 SVID certificate in minutes.",
									Computed:    true,
									Validators: []validator.Int32{
										int32validator.Between(
											15,
											2073600,
										), // max 1440 days in minutes
									},
								},
								"key_usage": schema.StringAttribute{
									Description: "X.509-SVID Certificate Key Usage (digitalSignature)",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOf([]string{"digitalSignature"}...),
									},
								},
								"id_kp_client_auth": schema.BoolAttribute{
									Description: "Indicates whether the Extended Key Usage (EKU) for Client Authentication (id-kp-clientAuth) should be included in the certificate.",
									Computed:    true,
								},
								"id_kp_server_auth": schema.BoolAttribute{
									Description: "Indicates whether the Extended Key Usage (EKU) for Server Authentication (id-kp-serverAuth) should be included in the certificate.",
									Computed:    true,
								},
								"standalone_certificate_authority": schema.StringAttribute{
									Description: "Standalone Certificate Authority configured for this Credential Provider, otherwise the Tenant default CA will be used.",
									Optional:    true,
									Computed:    true,
								},
							},
						},
						"claude_wif": schema.SingleNestedAttribute{
							Description: "Claude Workload Identity Federation type Credential Provider configuration.",
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"oidc_issuer": schema.StringAttribute{
									Description: "OIDC Issuer for Claude Workload Identity Federation configuration of the Credential Provider.",
									Computed:    true,
								},
								"federation_rule_id": schema.StringAttribute{
									Description: "Claude Federation Rule ID.",
									Computed:    true,
								},
								"service_account_id": schema.StringAttribute{
									Description: "Claude Service Account ID.",
									Computed:    true,
								},
								"organization_id": schema.StringAttribute{
									Description: "Claude Organization ID.",
									Computed:    true,
								},
								"audience": schema.StringAttribute{
									Description: "Claude Audience.",
									Computed:    true,
								},
								"workspace_id": schema.StringAttribute{
									Description: "Claude Workspace ID.",
									Computed:    true,
								},
								"scope": schema.StringAttribute{
									Description: "Claude Scope.",
									Computed:    true,
								},
								"lifetime": schema.Int64Attribute{
									Description: "Lifetime (in seconds) of the Aembit-issued OIDC token used to authenticate to the Claude Workload Identity Federation. Note: The lifetime of the resulting Claude access token is managed within the Claude platform.",
									Computed:    true,
								},
							},
						},
						"openai_wif": schema.SingleNestedAttribute{
							Description: "OpenAI Workload Identity Federation type Credential Provider configuration.",
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"identity_provider_id": schema.StringAttribute{
									Description: "Aembit Identity Provider (IDP) ID.",
									Computed:    true,
								},
								"service_account_id": schema.StringAttribute{
									Description: "OpenAI Service Account ID.",
									Computed:    true,
								},
								"audience": schema.StringAttribute{
									Description: "OpenAI Audience.",
									Computed:    true,
								},
							},
						},
						"mcp_ema": schema.SingleNestedAttribute{
							Description: "MCP Enterprise-Managed Authorization type Credential Provider configuration.",
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"issuer": schema.StringAttribute{
									Description: "OIDC Issuer URL for Enterprise-Managed Authentication (EMA / Cross-App Access). In Atlassian configurations, this corresponds to the Auth Server URL (e.g., https://auth.atlassian.com/{cloudId}) configured as the Issuer in the Identity Provider and used as the target audience in RFC 8693 token exchange.",
									Computed:    true,
								},
								"mcp_server_url": schema.StringAttribute{
									Description: "URL of the MCP Server (e.g., https://mcp.atlassian.com/v1/mcp/authv2 for Atlassian Rovo MCP server). Used by AI clients like Claude to connect to the MCP server and by Aembit to discover authentication metadata.",
									Computed:    true,
								},
								"client_id": schema.StringAttribute{
									Description: "OAuth Client ID configured for Enterprise-Managed Authentication (EMA / Cross-App Access). Used to identify the client during RFC 7523 token grant exchanges with the token endpoint.",
									Computed:    true,
								},
								"scopes": schema.StringAttribute{
									Description: "OAuth scopes requested for accessing the MCP server resources (e.g., Atlassian Jira and Confluence tools). Multiple scopes must be space-delimited.",
									Computed:    true,
								},
								"authorization_url": schema.StringAttribute{
									Description: "OAuth 2.0 / OIDC Authorization URL of the authorization server used for user authorization in Enterprise-Managed Authentication.",
									Computed:    true,
								},
								"token_url": schema.StringAttribute{
									Description: "OAuth 2.0 / OIDC Token URL of the authorization server used to exchange identity assertions (RFC 7523 JWT bearer grant) for MCP access tokens.",
									Computed:    true,
								},
								"introspection_url": schema.StringAttribute{
									Description: "OAuth 2.0 Token Introspection URL (RFC 7662) used to verify access tokens and determine expiration. Optional.",
									Computed:    true,
								},
								"is_corporate_idp": schema.BoolAttribute{
									Description: "Indicates whether this is a corporate Identity Provider.",
									Computed:    true,
								},
								"identity_provider_id": schema.StringAttribute{
									Description: "The unique identifier of the Identity Provider.",
									Computed:    true,
								},
							},
						},
					},
				},
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *credentialProvidersDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var state models.CredentialProvidersDataSourceModel

	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceSetId := getResourceSetId(state.ResourceSetId, d.client)

	credentialProviders, err := d.client.GetCredentialProvidersV2(nil, &resourceSetId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Aembit Credential Providers",
			err.Error(),
		)
		return
	}

	state.ResourceSetId = types.StringValue(resourceSetId)

	// Map response body to model
	for _, credentialProvider := range credentialProviders {
		credentialProviderState := convertCredentialProviderV2DTOToModel(
			ctx,
			credentialProvider,
			&models.CredentialProviderResourceModel{},
			d.client.Tenant,
			d.client.StackDomain,
		)
		credentialProviderState.Tags = newTagsModel(ctx, credentialProvider.Tags)
		state.CredentialProviders = append(state.CredentialProviders, credentialProviderState)
	}

	// Set state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
