package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"terraform-provider-aembit/internal/provider/validators"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	trustProviderPathRole              = "aembit_trust_provider.aws_role"
	trustProviderPathAzure             = "aembit_trust_provider.azure"
	trustProviderGitLab1               = "aembit_trust_provider.gitlab1"
	trustProviderGitLab2               = "aembit_trust_provider.gitlab2"
	trustProviderGitLabMixed           = "aembit_trust_provider.gitlab_mixed"
	gitLabOidcClientID                 = "gitlab_job.oidc_client_id"
	gitLabIdentityArnMatch             = ":identity:gitlab_idtoken:"
	githubIdentityArnMatch             = ":identity:github_idtoken:"
	oidcIdentityArnMatch               = ":identity:oidc_id_token:"
	gcpIdentityArnMatch                = ":identity:gcp_idtoken:"
	kubernetesIdentityArnMatch         = ":identity:kubernetes_idtoken:"
	terraformIdentityArnMatch          = ":identity:terraform_idtoken:"
	oauthPrivateClientIdentityArnMatch = ":identity:oauth_private_client:"
	trustProviderAwsPath               = "aembit_trust_provider.aws"
	trustProviderGcp                   = "aembit_trust_provider.gcp"
	trustProviderGitHub                = "aembit_trust_provider.github"
	trustProviderKerberos              = "aembit_trust_provider.kerberos"
	trustProviderTerraformResource     = "aembit_trust_provider.terraform"
)

func testDeleteTrustProvider(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		var rs *terraform.ResourceState
		var ok bool
		var err error
		if rs, ok = s.RootModule().Resources[resourceName]; !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}
		resourceSetId := getResourceSetId(types.StringValue(rs.Primary.Attributes["resource_set_id"]), testClient)
		if ok, err = testClient.DeleteTrustProvider(context.Background(), rs.Primary.ID, nil, &resourceSetId); !ok {
			return err
		}
		return nil
	}
}

func TestAccTrustProviderResource_AzureMetadata(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/azure/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/azure/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderPathAzure,
						"name",
						"TF Acceptance Azure",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderPathAzure, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderPathAzure, "id"),
				),
			},
			// Test Aembit API Removal causes re-create with non-empty plan
			{
				Config:             string(createFile),
				Check:              testDeleteTrustProvider(trustProviderPathAzure),
				ExpectNonEmptyPlan: true,
			},
			// Recreate the resource from the first test step
			{Config: string(createFile)},
			// ImportState testing
			{ResourceName: trustProviderPathAzure, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderPathAzure,
						"name",
						"TF Acceptance Azure - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_AwsRole(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/aws_role/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/aws_role/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderPathRole,
						"name",
						"TF Acceptance AWS Role",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderPathRole, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderPathRole, "id"),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderPathRole, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderPathRole,
						"name",
						"TF Acceptance AWS Role - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderPathRole, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_AwsMetadata(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/aws/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/aws/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderAwsPath,
						"name",
						"TF Acceptance AWS",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderAwsPath, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderAwsPath, "id"),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderAwsPath, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderAwsPath,
						"name",
						"TF Acceptance AWS - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GcpIdentity(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/gcp/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/gcp/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGcp,
						"name",
						"TF Acceptance GCP Identity",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGcp, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderGcp, "id"),
					checkValidClientID(
						trustProviderGcp,
						"client_id",
						gcpIdentityArnMatch,
					),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderGcp, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderGcp,
						"name",
						"TF Acceptance GCP Identity - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGcp, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GitHubAction(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/github/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/github/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"name",
						"TF Acceptance GitHub Action",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
					checkValidClientID(
						trustProviderGitHub,
						"client_id",
						githubIdentityArnMatch,
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      trustProviderGitHub,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"name",
						"TF Acceptance GitHub Action - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GitHubAction_OidcEndpoint(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/trust/github/oidc_endpoint/TestAccTrustProviderResource.tf",
	)
	modifyFile, _ := os.ReadFile(
		"../../tests/trust/github/oidc_endpoint/TestAccTrustProviderResource.tfmod",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"name",
						"TF Acceptance GitHub Action",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"github_action.oidc_endpoint",
						"https://gitlab.com",
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      trustProviderGitHub,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"name",
						"TF Acceptance GitHub Action - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitHub, "id"),
					resource.TestCheckResourceAttr(
						trustProviderGitHub,
						"github_action.oidc_endpoint",
						"https://token.actions.githubusercontent.com",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GitLabJob(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/gitlab/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/gitlab/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGitLab1,
						"name",
						"TF Acceptance GitLab Job1",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLab2,
						"name",
						"TF Acceptance GitLab Job2",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLabMixed,
						"name",
						"TF Acceptance GitLab Mixed",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitLab1, "id"),
					resource.TestCheckResourceAttrSet(trustProviderGitLab2, "id"),
					resource.TestCheckResourceAttrSet(trustProviderGitLabMixed, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttr(
						trustProviderGitLab1,
						"gitlab_job.oidc_endpoint",
						"https://gitlab.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLab2,
						"gitlab_job.oidc_endpoint",
						"https://gitlab.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLab1,
						"gitlab_job.namespace_path",
						"namespace_path",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLab2,
						"gitlab_job.namespace_paths.0",
						"namespace_path1",
					),
					resource.TestCheckResourceAttr(
						trustProviderGitLab2,
						"gitlab_job.namespace_paths.1",
						"namespace_path2",
					),
					// Check read-only values
					checkValidClientID(
						trustProviderGitLab1,
						gitLabOidcClientID,
						gitLabIdentityArnMatch,
					),
					checkValidClientID(
						trustProviderGitLab2,
						gitLabOidcClientID,
						gitLabIdentityArnMatch,
					),
					checkValidClientID(
						trustProviderGitLabMixed,
						gitLabOidcClientID,
						gitLabIdentityArnMatch,
					),
					checkValidClientID(
						trustProviderGitLab1,
						"client_id",
						gitLabIdentityArnMatch,
					),
					checkValidClientID(
						trustProviderGitLab2,
						"client_id",
						gitLabIdentityArnMatch,
					),
					checkValidClientID(
						trustProviderGitLabMixed,
						"client_id",
						gitLabIdentityArnMatch,
					),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderGitLab1, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderGitLab1,
						"name",
						"TF Acceptance GitLab Job - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGitLab1, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GitLabJob_Validation(t *testing.T) {
	t.Parallel()
	invalidNameFile, _ := os.ReadFile(
		"../../tests/trust/gitlab/TestAccTrustProviderResource.tfinvalid",
	)

	regexChecks := []string{
		// Protect against empty strings
		`Attribute gitlab_job.namespace_path string length must be at least 1, got: 0`,
		`Attribute gitlab_job.ref_path string length must be at least 1, got: 0`,
		`Attribute gitlab_job.project_path string length must be at least 1, got: 0`,
		`Attribute gitlab_job.subject string length must be at least 1, got: 0`,
		// Protect against sets with fewer than 2 items
		`Attribute gitlab_job.namespace_paths set must contain at least 2 elements`,
		`Attribute gitlab_job.ref_paths set must contain at least 2 elements`,
		`Attribute gitlab_job.project_paths set must contain at least 2 elements`,
		`Attribute gitlab_job.subjects set must contain at least 2 elements`,
		// Protect against sets with empty strings
		`(?s)Error: Invalid Attribute Value Length(.*)with aembit_trust_provider.gitlab_set_strings,`,
		// Protect against conflicts
		`(?s)These attributes cannot be configured together:(.{2})[gitlab_job.namespace_path,gitlab_job.namespace_paths]`,
		`(?s)These attributes cannot be configured together:(.{2})[gitlab_job.ref_path,gitlab_job.ref_paths]`,
		`(?s)These attributes cannot be configured together:(.{2})[gitlab_job.project_path,gitlab_job.project_paths]`,
		`(?s)These attributes cannot be configured together:(.{2})[gitlab_job.subject,gitlab_job.subjects]`,
	}
	validationChecks := []resource.TestStep{}
	for _, check := range regexChecks {
		validationChecks = append(
			validationChecks,
			resource.TestStep{
				Config:      string(invalidNameFile),
				ExpectError: regexp.MustCompile(check),
			},
		)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    validationChecks,
	})
}

func TestAccTrustProviderResource_Kerberos(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/kerberos/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/kerberos/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKerberos,
						"name",
						"TF Acceptance Kerberos",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKerberos, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKerberos, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      trustProviderKerberos,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderKerberos,
						"name",
						"TF Acceptance Kerberos - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_KubernetesServiceAccount(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/kubernetes/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/kubernetes/TestAccTrustProviderResource.tfmod")

	const trustProviderKubernetes string = "aembit_trust_provider.kubernetes"
	const trustProviderKubernetesKey string = "aembit_trust_provider.kubernetes_key"
	const trustProviderKubernetesJWKS string = "aembit_trust_provider.kubernetes_jwks"
	const trustProviderKubernetesMultipleOIDC string = "aembit_trust_provider.kubernetes_multipleoidc"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetes,
						"name",
						"TF Acceptance Kubernetes",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKubernetes, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKubernetes, "id"),
					resource.TestCheckResourceAttr(
						trustProviderKubernetes,
						"kubernetes_service_account.oidc_endpoints.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderKubernetes,
						"kubernetes_service_account.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com/",
					),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesKey,
						"name",
						"TF Acceptance Kubernetes Key",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKubernetesKey, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKubernetesKey, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesJWKS,
						"name",
						"TF Acceptance Kubernetes JWKS",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKubernetesJWKS, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKubernetesJWKS, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"name",
						"TF Acceptance Kubernetes Multiple OIDC",
					),
					resource.TestCheckResourceAttrSet(trustProviderKubernetesMultipleOIDC, "id"),
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoints.#",
						"4",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoint",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
					checkValidClientID(
						trustProviderKubernetes,
						"client_id",
						kubernetesIdentityArnMatch,
					),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderKubernetes, ImportState: true, ImportStateVerify: true},
			{ResourceName: trustProviderKubernetesMultipleOIDC, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderKubernetes,
						"name",
						"TF Acceptance Kubernetes - Modified",
					),
					resource.TestCheckResourceAttr(
						trustProviderKubernetes,
						"kubernetes_service_account.oidc_endpoints.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderKubernetes,
						"kubernetes_service_account.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com/",
					),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesKey,
						"name",
						"TF Acceptance Kubernetes Key - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKubernetesKey, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKubernetesKey, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesJWKS,
						"name",
						"TF Acceptance Kubernetes JWKS - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderKubernetesJWKS, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderKubernetesJWKS, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"name",
						"TF Acceptance Kubernetes Multiple OIDC - Modified",
					),
					resource.TestCheckResourceAttrSet(trustProviderKubernetesMultipleOIDC, "id"),
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoints.#",
						"2",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoints.*",
						"https://gitlab.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderKubernetesMultipleOIDC,
						"kubernetes_service_account.oidc_endpoint",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_TerraformWorkspace(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/terraform/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile("../../tests/trust/terraform/TestAccTrustProviderResource.tfmod")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderTerraformResource,
						"name",
						"TF Acceptance Terraform Workspace",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderTerraformResource, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderTerraformResource, "id"),
					checkValidClientID(
						trustProviderTerraformResource,
						"client_id",
						terraformIdentityArnMatch,
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      trustProviderTerraformResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderTerraformResource,
						"name",
						"TF Acceptance Terraform Workspace - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderTerraformResource, "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_OidcIdToken(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile("../../tests/trust/oidc-id-token/TestAccTrustProviderResource.tf")
	modifyFile, _ := os.ReadFile(
		"../../tests/trust/oidc-id-token/TestAccTrustProviderResource.tfmod",
	)

	const trustProviderOidcidToken = "aembit_trust_provider.oidcidtoken"
	const trustProviderOidcidTokenKey = "aembit_trust_provider.oidcidtoken_key"
	const trustProviderOidcidTokenJWKS = "aembit_trust_provider.oidcidtoken_jwks"
	const trustProviderOidcidTokenAembitTenantOidcToken = "aembit_trust_provider.oidcidtoken_aembittenantoidctoken"
	const trustProviderOidcidTokenCustomClaims = "aembit_trust_provider.oidcidtoken_customclaims"
	const trustProviderOidcidTokenMultipleOIDC = "aembit_trust_provider.oidcidtoken_multipleoidc"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidToken,
						"name",
						"TF Acceptance OIDC ID Token",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderOidcidToken, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderOidcidToken, "id"),
					resource.TestCheckResourceAttr(
						trustProviderOidcidToken,
						"oidc_id_token.oidc_endpoints.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderOidcidToken,
						"oidc_id_token.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com/",
					),
					checkValidClientID(
						trustProviderOidcidToken,
						"client_id",
						oidcIdentityArnMatch,
					),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenKey,
						"name",
						"TF Acceptance OIDC ID Token Key",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenKey, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenKey, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenJWKS,
						"name",
						"TF Acceptance OIDC ID Token JWKS",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenJWKS, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenJWKS, "id"),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenAembitTenantOidcToken,
						"name",
						"TF Acceptance OIDC ID Token AembitTenantOidcToken",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenAembitTenantOidcToken,
						"id",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenAembitTenantOidcToken,
						"oidc_id_token.is_aembit_tenant_oidc_token",
						"true",
					),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenCustomClaims,
						"name",
						"TF Acceptance OIDC ID Token with Custom Claims",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenCustomClaims,
						"id",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenCustomClaims,
						"oidc_id_token.is_aembit_tenant_oidc_token",
						"true",
					),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"name",
						"TF Acceptance OIDC ID Token Multiple OIDC",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenMultipleOIDC,
						"id",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoints.#",
						"4",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoint",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderOidcidToken, ImportState: true, ImportStateVerify: true},
			{ResourceName: trustProviderOidcidTokenMultipleOIDC, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderOidcidToken,
						"name",
						"TF Acceptance OIDC ID Token - Modified",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidToken,
						"oidc_id_token.oidc_endpoints.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderOidcidToken,
						"oidc_id_token.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com/",
					),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenKey,
						"name",
						"TF Acceptance OIDC ID Token Key - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenKey, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenKey, "id"),
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenJWKS,
						"name",
						"TF Acceptance OIDC ID Token JWKS - Modified",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenJWKS, "id"),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(trustProviderOidcidTokenJWKS, "id"),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenAembitTenantOidcToken,
						"name",
						"TF Acceptance OIDC ID Token AembitTenantOidcToken - Modified",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenAembitTenantOidcToken,
						"id",
					),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenCustomClaims,
						"name",
						"TF Acceptance OIDC ID Token with Custom Claims - Modified",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenCustomClaims,
						"id",
					),

					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"name",
						"TF Acceptance OIDC ID Token Multiple OIDC - Modified",
					),
					// Verify placeholder ID is set
					resource.TestCheckResourceAttrSet(
						trustProviderOidcidTokenMultipleOIDC,
						"id",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoints.#",
						"2",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoints.*",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
					resource.TestCheckTypeSetElemAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoints.*",
						"https://gitlab.com",
					),
					resource.TestCheckResourceAttr(
						trustProviderOidcidTokenMultipleOIDC,
						"oidc_id_token.oidc_endpoint",
						"https://3a3b5d.id.devbroadangle.aembit-eng.com",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_OidcIdToken_MissingRequiredRSAField(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/trust/oidc-id-token/TestAccTrustProviderResource_MissingRequiredRSAField.tf",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`does not have RSA required fields: e, n`),
			},
		},
	})
}

func TestAccTrustProviderResource_OidcIdToken_MissingRequiredECDSAField(t *testing.T) {
	t.Parallel()
	createFile, _ := os.ReadFile(
		"../../tests/trust/oidc-id-token/TestAccTrustProviderResource_MissingRequiredEDSAField.tf",
	)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      string(createFile),
				ExpectError: regexp.MustCompile(`does not have ECDSA required fields: x, y, crv`),
			},
		},
	})
}

func TestAccTrustProviderResource_AwsAlbJwt(t *testing.T) {
	t.Parallel()
	createFile, err := os.ReadFile("../../tests/trust/aws_alb_jwt/TestAccTrustProviderResource.tf")
	if err != nil {
		t.Fatalf("failed to read AWS ALB JWT test config: %v", err)
	}
	modifyFile, err := os.ReadFile(
		"../../tests/trust/aws_alb_jwt/TestAccTrustProviderResource.tfmod",
	)
	if err != nil {
		t.Fatalf("failed to read AWS ALB JWT modified test config: %v", err)
	}

	const trustProviderAwsAlbJwt = "aembit_trust_provider.aws_alb_jwt"
	const trustProviderAwsAlbJwtMulti = "aembit_trust_provider.aws_alb_jwt_multi"
	const trustProviderAwsAlbJwtCustomClaims = "aembit_trust_provider.aws_alb_jwt_customclaims"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwt,
						"name",
						"TF Acceptance AWS ALB JWT",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderAwsAlbJwt, "id"),
					checkValidClientID(
						trustProviderAwsAlbJwt,
						"client_id",
						":identity:aws_alb_jwt:",
					),
					// Verify Multi Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwtMulti,
						"name",
						"TF Acceptance AWS ALB JWT Multi",
					),
					resource.TestCheckResourceAttrSet(trustProviderAwsAlbJwtMulti, "id"),
					// Verify Custom Claims Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwtCustomClaims,
						"name",
						"TF Acceptance AWS ALB JWT Custom Claims",
					),
					resource.TestCheckResourceAttrSet(trustProviderAwsAlbJwtCustomClaims, "id"),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderAwsAlbJwt, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwt,
						"name",
						"TF Acceptance AWS ALB JWT - Modified",
					),
					// Verify Multi Name updated
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwtMulti,
						"name",
						"TF Acceptance AWS ALB JWT Multi - Modified",
					),
					// Verify Custom Claims Name updated
					resource.TestCheckResourceAttr(
						trustProviderAwsAlbJwtCustomClaims,
						"name",
						"TF Acceptance AWS ALB JWT Custom Claims - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccTrustProviderResource_GcpIapJwt(t *testing.T) {
	t.Parallel()
	createFile, err := os.ReadFile("../../tests/trust/gcp_iap_jwt/TestAccTrustProviderResource.tf")
	if err != nil {
		t.Fatalf("failed to read GCP IAP JWT test config: %v", err)
	}
	modifyFile, err := os.ReadFile(
		"../../tests/trust/gcp_iap_jwt/TestAccTrustProviderResource.tfmod",
	)
	if err != nil {
		t.Fatalf("failed to read GCP IAP JWT modified test config: %v", err)
	}

	const trustProviderGcpIapJwt = "aembit_trust_provider.gcp_iap_jwt"
	const trustProviderGcpIapJwtMulti = "aembit_trust_provider.gcp_iap_jwt_multi"
	const trustProviderGcpIapJwtCustomClaims = "aembit_trust_provider.gcp_iap_jwt_customclaims"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: string(createFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwt,
						"name",
						"TF Acceptance GCP IAP JWT",
					),
					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet(trustProviderGcpIapJwt, "id"),
					checkValidClientID(
						trustProviderGcpIapJwt,
						"client_id",
						":identity:gcp_iap_jwt:",
					),
					// Verify Multi Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwtMulti,
						"name",
						"TF Acceptance GCP IAP JWT Multi",
					),
					resource.TestCheckResourceAttrSet(trustProviderGcpIapJwtMulti, "id"),
					// Verify Custom Claims Trust Provider Name
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwtCustomClaims,
						"name",
						"TF Acceptance GCP IAP JWT Custom Claims",
					),
					resource.TestCheckResourceAttrSet(trustProviderGcpIapJwtCustomClaims, "id"),
				),
			},
			// ImportState testing
			{ResourceName: trustProviderGcpIapJwt, ImportState: true, ImportStateVerify: true},
			// Update and Read testing
			{
				Config: string(modifyFile),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify Name updated
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwt,
						"name",
						"TF Acceptance GCP IAP JWT - Modified",
					),
					// Verify Multi Name updated
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwtMulti,
						"name",
						"TF Acceptance GCP IAP JWT Multi - Modified",
					),
					// Verify Custom Claims Name updated
					resource.TestCheckResourceAttr(
						trustProviderGcpIapJwtCustomClaims,
						"name",
						"TF Acceptance GCP IAP JWT Custom Claims - Modified",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// TestAccTrustProviderResource_OAuthPrivateClient verifies lifecycle, import, client_id ARN format,
// and in-place zero_ui_enabled updates with zero drift for OAuthPrivateClient trust providers.
func TestAccTrustProviderResource_OAuthPrivateClient(t *testing.T) {
	t.Parallel()
	createFile, err := os.ReadFile(
		"../../tests/trust/oauth-private-client/TestAccTrustProviderResource.tf",
	)
	if err != nil {
		t.Fatalf("failed to read OAuth Private Client test config: %v", err)
	}
	modifyFile, err := os.ReadFile(
		"../../tests/trust/oauth-private-client/TestAccTrustProviderResource.tfmod",
	)
	if err != nil {
		t.Fatalf("failed to read OAuth Private Client modified test config: %v", err)
	}
	disableZeroUiFile, err := os.ReadFile(
		"../../tests/trust/oauth-private-client/TestAccTrustProviderResourceZeroUiDisabled.tfmod",
	)
	if err != nil {
		t.Fatalf("failed to read OAuth Private Client Zero-UI disabled test config: %v", err)
	}

	const trustProviderOAuthPrivateClient = "aembit_trust_provider.oauth_private_client"

	sameID := statecheck.CompareValue(compare.ValuesSame())
	sameClientID := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing with default oauth_private_client = {}.
			{
				Config: string(createFile),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"name",
						"TF Acceptance OAuth Private Client",
					),
					resource.TestCheckResourceAttrSet(trustProviderOAuthPrivateClient, "id"),
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"oauth_private_client.zero_ui_enabled",
						"false",
					),
					resource.TestMatchResourceAttr(
						trustProviderOAuthPrivateClient,
						"client_id",
						validators.OAuthClientIdArnRegex,
					),
					checkValidClientID(
						trustProviderOAuthPrivateClient,
						"client_id",
						oauthPrivateClientIdentityArnMatch,
					),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(trustProviderOAuthPrivateClient, tfjsonpath.New("id")),
					sameClientID.AddStateValue(
						trustProviderOAuthPrivateClient,
						tfjsonpath.New("client_id"),
					),
				},
			},
			// ImportState testing.
			{
				ResourceName:      trustProviderOAuthPrivateClient,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update zero_ui_enabled = true in place without recreation.
			{
				Config: string(modifyFile),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							trustProviderOAuthPrivateClient,
							plancheck.ResourceActionUpdate,
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"name",
						"TF Acceptance OAuth Private Client - Modified",
					),
					resource.TestCheckResourceAttrSet(trustProviderOAuthPrivateClient, "id"),
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"oauth_private_client.zero_ui_enabled",
						"true",
					),
					resource.TestMatchResourceAttr(
						trustProviderOAuthPrivateClient,
						"client_id",
						validators.OAuthClientIdArnRegex,
					),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(trustProviderOAuthPrivateClient, tfjsonpath.New("id")),
					sameClientID.AddStateValue(
						trustProviderOAuthPrivateClient,
						tfjsonpath.New("client_id"),
					),
				},
			},
			// Update zero_ui_enabled back to false in place without recreation.
			{
				Config: string(disableZeroUiFile),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							trustProviderOAuthPrivateClient,
							plancheck.ResourceActionUpdate,
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"name",
						"TF Acceptance OAuth Private Client - Modified",
					),
					resource.TestCheckResourceAttrSet(trustProviderOAuthPrivateClient, "id"),
					resource.TestCheckResourceAttr(
						trustProviderOAuthPrivateClient,
						"oauth_private_client.zero_ui_enabled",
						"false",
					),
					resource.TestMatchResourceAttr(
						trustProviderOAuthPrivateClient,
						"client_id",
						validators.OAuthClientIdArnRegex,
					),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(trustProviderOAuthPrivateClient, tfjsonpath.New("id")),
					sameClientID.AddStateValue(
						trustProviderOAuthPrivateClient,
						tfjsonpath.New("client_id"),
					),
				},
			},
			// Verify zero plan drift on re-plan.
			{
				Config:             string(disableZeroUiFile),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			// Delete testing automatically occurs in TestCase.
		},
	})
}
