package provider

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

const (
	// trustProviderSecretCertificatePath is the Terraform resource address for the certificate secret test fixture.
	trustProviderSecretCertificatePath = "aembit_trust_provider_secret.secret_certificate"
	// trustProviderSecretSymmetricKeyPath1 is the Terraform resource address for the named symmetric key test fixture.
	trustProviderSecretSymmetricKeyPath1 = "aembit_trust_provider_secret.symmetric_key_secret1"
	// trustProviderSecretSymmetricKeyPath2 is the Terraform resource address for the unnamed symmetric key test fixture.
	trustProviderSecretSymmetricKeyPath2 = "aembit_trust_provider_secret.symmetric_key_secret2"
	// symmetricKeyInitialName is the initial custom name configured for the named symmetric key fixture.
	symmetricKeyInitialName = "primary-symmetric-key"
	// symmetricKeyRenamedName is the updated custom name configured when renaming the symmetric key in place.
	symmetricKeyRenamedName = "primary-symmetric-key-renamed"
)

// readTrustProviderSecretFixture reads a Terraform acceptance test fixture file and fails the test on error.
func readTrustProviderSecretFixture(t *testing.T, fixturePath string) string {
	t.Helper()

	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	return string(content)
}

// generateRandomSymmetricKey generates a random 32-byte base64-encoded string for symmetric key acceptance tests.
func generateRandomSymmetricKey(t *testing.T) string {
	t.Helper()

	raw := make([]byte, 32)
	_, err := rand.Read(raw)
	require.NoError(t, err)

	return base64.StdEncoding.EncodeToString(raw)
}

// computeSymmetricKeyThumbprint computes the expected server-assigned lowercase hex SHA-256 thumbprint
// for a raw symmetric key secret value after provider base64 encoding.
func computeSymmetricKeyThumbprint(rawSecret string) string {
	encodedSecret := base64.StdEncoding.EncodeToString([]byte(rawSecret))
	sum := sha256.Sum256([]byte(encodedSecret))
	return hex.EncodeToString(sum[:])
}

// TestAccTrustProviderSecretResource_Certificate verifies Certificate secret lifecycle and created_at population.
func TestAccTrustProviderSecretResource_Certificate(t *testing.T) {
	t.Parallel()
	createFile := readTrustProviderSecretFixture(
		t,
		"../../tests/trust_provider_secret/certificate/TestAccTrustProviderSecretResource.tf",
	)
	modifyFile := readTrustProviderSecretFixture(
		t,
		"../../tests/trust_provider_secret/certificate/TestAccTrustProviderSecretResource.tfmod",
	)
	// Generate random PEM certificates for creation and update.
	pemCertificate := generateRandomPEMCertificate(t, "Aembit Unit Test")
	updatedPemCertificate := generateRandomPEMCertificate(t, "Updated Aembit Unit Test")

	// Replace placeholder with generated certificate.
	createFileString := strings.ReplaceAll(createFile, "PEM_CERTIFICATE", pemCertificate)
	modifyFileString := strings.ReplaceAll(modifyFile, "PEM_CERTIFICATE", updatedPemCertificate)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing.
			{
				Config: createFileString,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify placeholder ID is set.
					resource.TestCheckResourceAttrSet(trustProviderSecretCertificatePath, "id"),
					// Verify server-computed certificate thumbprint name is set.
					resource.TestCheckResourceAttrSet(trustProviderSecretCertificatePath, "name"),
					// Verify Subject.
					resource.TestCheckResourceAttr(
						trustProviderSecretCertificatePath,
						"subject",
						"CN=Aembit Unit Test",
					),
					// Verify type.
					resource.TestCheckResourceAttr(
						trustProviderSecretCertificatePath,
						"type",
						"Certificate",
					),
					// Verify created_at is populated.
					resource.TestCheckResourceAttrSet(trustProviderSecretCertificatePath, "created_at"),
				),
			},
			// ImportState testing.
			{
				ResourceName:      trustProviderSecretCertificatePath,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Update and Read testing.
			{
				Config: modifyFileString,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							trustProviderSecretCertificatePath,
							plancheck.ResourceActionUpdate,
						),
						plancheck.ExpectUnknownValue(
							trustProviderSecretCertificatePath,
							tfjsonpath.New("name"),
						),
						plancheck.ExpectUnknownValue(
							trustProviderSecretCertificatePath,
							tfjsonpath.New("created_at"),
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify server-computed certificate thumbprint name is set.
					resource.TestCheckResourceAttrSet(trustProviderSecretCertificatePath, "name"),
					// Verify Subject updated.
					resource.TestCheckResourceAttr(
						trustProviderSecretCertificatePath,
						"subject",
						"CN=Updated Aembit Unit Test",
					),
					// Verify type.
					resource.TestCheckResourceAttr(
						trustProviderSecretCertificatePath,
						"type",
						"Certificate",
					),
					// Verify created_at remains populated.
					resource.TestCheckResourceAttrSet(trustProviderSecretCertificatePath, "created_at"),
				),
			},
			// Delete testing automatically occurs in TestCase.
		},
	})
}

// TestAccTrustProviderSecretResource_SymmetricKey verifies named and unnamed SymmetricKey secret lifecycle,
// zero-drift re-planning, metadata-only rename preserving created_at, and secret rotation refreshing created_at.
func TestAccTrustProviderSecretResource_SymmetricKey(t *testing.T) {
	t.Parallel()
	createTemplate := readTrustProviderSecretFixture(
		t,
		"../../tests/trust_provider_secret/symmetric_key/TestAccTrustProviderSecretResource.tf",
	)
	renameTemplate := readTrustProviderSecretFixture(
		t,
		"../../tests/trust_provider_secret/symmetric_key/TestAccTrustProviderSecretResource.tfmod",
	)
	rotateTemplate := readTrustProviderSecretFixture(
		t,
		"../../tests/trust_provider_secret/symmetric_key/TestAccTrustProviderSecretResourceRotate.tfmod",
	)

	// Generate distinct random symmetric keys for initial creation and rotation steps.
	initialNamedSecret := generateRandomSymmetricKey(t)
	initialUnnamedSecret := generateRandomSymmetricKey(t)
	rotatedNamedSecret := generateRandomSymmetricKey(t)
	rotatedUnnamedSecret := generateRandomSymmetricKey(t)

	expectedUnnamedThumbprint := computeSymmetricKeyThumbprint(initialUnnamedSecret)
	expectedRotatedUnnamedThumbprint := computeSymmetricKeyThumbprint(rotatedUnnamedSecret)

	initialReplacer := strings.NewReplacer(
		"SYMMETRIC_KEY_SECRET_1", initialNamedSecret,
		"SYMMETRIC_KEY_SECRET_2", initialUnnamedSecret,
	)
	rotateReplacer := strings.NewReplacer(
		"ROTATED_KEY_SECRET_1", rotatedNamedSecret,
		"ROTATED_KEY_SECRET_2", rotatedUnnamedSecret,
	)

	createConfig := initialReplacer.Replace(createTemplate)
	renameConfig := initialReplacer.Replace(renameTemplate)
	rotateConfig := rotateReplacer.Replace(rotateTemplate)

	sameNamedIDOnRename := statecheck.CompareValue(compare.ValuesSame())
	sameCreatedAtOnRename := statecheck.CompareValue(compare.ValuesSame())
	sameUnnamedCreatedAtOnRename := statecheck.CompareValue(compare.ValuesSame())
	differCreatedAtOnNamedRotate := statecheck.CompareValue(compare.ValuesDiffer())
	differCreatedAtOnUnnamedRotate := statecheck.CompareValue(compare.ValuesDiffer())
	differNameOnUnnamedRotate := statecheck.CompareValue(compare.ValuesDiffer())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing for both named and unnamed SymmetricKey secrets.
			{
				Config: createConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify named SymmetricKey secret attributes.
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath1, "id"),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"name",
						symmetricKeyInitialName,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath1, "created_at"),
					// Verify unnamed SymmetricKey secret attributes and SHA-256 thumbprint name.
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath2, "id"),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"name",
						expectedUnnamedThumbprint,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath2, "created_at"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameNamedIDOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("id"),
					),
					sameCreatedAtOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("created_at"),
					),
					sameUnnamedCreatedAtOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("created_at"),
					),
				},
			},
			// Verify zero plan drift on re-plan for named and unnamed SymmetricKey secrets.
			{
				Config:             createConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			// ImportState testing.
			{
				ResourceName:      trustProviderSecretSymmetricKeyPath1,
				ImportState:       true,
				ImportStateVerify: false,
			},
			// Rename named SymmetricKey in place while keeping secret identical and preserving created_at.
			{
				Config: renameConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							trustProviderSecretSymmetricKeyPath1,
							plancheck.ResourceActionUpdate,
						),
						plancheck.ExpectKnownValue(
							trustProviderSecretSymmetricKeyPath1,
							tfjsonpath.New("created_at"),
							knownvalue.NotNull(),
						),
						plancheck.ExpectResourceAction(
							trustProviderSecretSymmetricKeyPath2,
							plancheck.ResourceActionNoop,
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"name",
						symmetricKeyRenamedName,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath1, "created_at"),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"name",
						expectedUnnamedThumbprint,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath2, "created_at"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameNamedIDOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("id"),
					),
					sameCreatedAtOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("created_at"),
					),
					sameUnnamedCreatedAtOnRename.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("created_at"),
					),
					differCreatedAtOnNamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("created_at"),
					),
					differCreatedAtOnUnnamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("created_at"),
					),
					differNameOnUnnamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("name"),
					),
				},
			},
			// Rotate both named and unnamed SymmetricKey secrets and verify created_at refresh and thumbprint update.
			{
				Config: rotateConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							trustProviderSecretSymmetricKeyPath1,
							plancheck.ResourceActionUpdate,
						),
						plancheck.ExpectUnknownValue(
							trustProviderSecretSymmetricKeyPath1,
							tfjsonpath.New("created_at"),
						),
						plancheck.ExpectResourceAction(
							trustProviderSecretSymmetricKeyPath2,
							plancheck.ResourceActionUpdate,
						),
						plancheck.ExpectUnknownValue(
							trustProviderSecretSymmetricKeyPath2,
							tfjsonpath.New("name"),
						),
						plancheck.ExpectUnknownValue(
							trustProviderSecretSymmetricKeyPath2,
							tfjsonpath.New("created_at"),
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"name",
						symmetricKeyRenamedName,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath1,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath1, "created_at"),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"name",
						expectedRotatedUnnamedThumbprint,
					),
					resource.TestCheckResourceAttr(
						trustProviderSecretSymmetricKeyPath2,
						"type",
						"SymmetricKey",
					),
					resource.TestCheckResourceAttrSet(trustProviderSecretSymmetricKeyPath2, "created_at"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					differCreatedAtOnNamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath1,
						tfjsonpath.New("created_at"),
					),
					differCreatedAtOnUnnamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("created_at"),
					),
					differNameOnUnnamedRotate.AddStateValue(
						trustProviderSecretSymmetricKeyPath2,
						tfjsonpath.New("name"),
					),
				},
			},
			// Delete testing automatically occurs in TestCase.
		},
	})
}
