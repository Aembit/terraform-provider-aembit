package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// workflowDocument represents the subset of a GitHub Actions workflow YAML file
// inspected by Terraform pinning guardrail tests.
type workflowDocument struct {
	// Jobs maps job identifiers to their step definitions.
	Jobs map[string]workflowJob `yaml:"jobs"`
}

// workflowJob represents a single job entry within a GitHub Actions workflow.
type workflowJob struct {
	// Steps lists the ordered execution steps within the job.
	Steps []workflowStep `yaml:"steps"`
}

// workflowStep represents a single step inside a GitHub Actions job.
type workflowStep struct {
	// ID holds the optional step identifier.
	ID string `yaml:"id"`
	// Name holds the human-readable step name.
	Name string `yaml:"name"`
	// Uses specifies the referenced GitHub Action and revision.
	Uses string `yaml:"uses"`
	// With stores action input parameters keyed by input name.
	With map[string]any `yaml:"with"`
	// Run holds the inline shell script for script steps.
	Run string `yaml:"run"`
}

// renovateConfig represents the subset of renovate.json validated by pinning tests.
type renovateConfig struct {
	// Terraform configures Renovate's built-in Terraform manager.
	Terraform renovateTerraformConfig `json:"terraform"`
	// CustomManagers lists custom Renovate dependency managers.
	CustomManagers []renovateCustomManager `json:"customManagers"`
	// PackageRules lists ordered Renovate package rules.
	PackageRules []renovatePackageRule `json:"packageRules"`
}

// renovateTerraformConfig configures Renovate's Terraform manager scope.
type renovateTerraformConfig struct {
	// ManagerFilePatterns restricts which files the Terraform manager scans.
	ManagerFilePatterns []string `json:"managerFilePatterns"`
}

// renovateCustomManager describes a custom regex dependency manager entry in renovate.json.
type renovateCustomManager struct {
	// CustomType specifies the custom manager implementation type (for example, "regex").
	CustomType string `json:"customType"`
	// Description documents the custom manager's purpose.
	Description string `json:"description"`
	// ManagerFilePatterns restricts which repository files the custom manager scans.
	ManagerFilePatterns []string `json:"managerFilePatterns"`
	// MatchStrings defines extraction patterns for dependencies and current versions.
	MatchStrings []string `json:"matchStrings"`
}

// renovatePackageRule represents a single entry in renovate.json's packageRules array.
type renovatePackageRule struct {
	// Description documents the rule's intent.
	Description string `json:"description"`
	// GroupName specifies the PR grouping label when updates are grouped.
	GroupName string `json:"groupName"`
	// MatchManagers restricts the rule to specific Renovate package managers.
	MatchManagers []string `json:"matchManagers"`
	// MatchPackageNames restricts the rule to matching package name patterns.
	MatchPackageNames []string `json:"matchPackageNames"`
	// ExcludePackageNames excludes specific package names from the rule.
	ExcludePackageNames []string `json:"excludePackageNames"`
	// RangeStrategy controls how Renovate updates version constraints (for example, "pin").
	RangeStrategy string `json:"rangeStrategy"`
	// DependencyDashboardApproval requires manual dashboard approval before raising PRs.
	DependencyDashboardApproval *bool `json:"dependencyDashboardApproval"`
}

// readRepoFile reads a repository-relative file path from the module root.
func readRepoFile(t *testing.T, relPath string) []byte {
	t.Helper()

	repoRoot := filepath.Clean(filepath.Join("..", ".."))
	fullPath := filepath.Clean(filepath.Join(repoRoot, relPath))

	// Ensure the resolved path stays inside the repository root.
	relCheck, err := filepath.Rel(repoRoot, fullPath)
	require.NoError(t, err)
	require.False(t, strings.HasPrefix(relCheck, ".."), "path %q escapes repository root", relPath)

	data, err := os.ReadFile(fullPath)
	require.NoError(t, err, "failed to read %s", relPath)
	return data
}

// parseRenovateRegex compiles a Renovate slash-delimited regex literal (for example, "/^main\\.tf$/").
func parseRenovateRegex(t *testing.T, pattern string) *regexp.Regexp {
	t.Helper()
	require.GreaterOrEqual(t, len(pattern), 2, "expected regex pattern %q to have delimiters", pattern)
	require.True(t, strings.HasPrefix(pattern, "/") && strings.HasSuffix(pattern, "/"),
		"expected Renovate regex %q to be enclosed in slashes", pattern)

	compiled, err := regexp.Compile(pattern[1 : len(pattern)-1])
	require.NoError(t, err, "invalid regex pattern %q", pattern)
	return compiled
}

// TestUnitTerraformPinningWorkflows verifies that all GitHub Actions workflows pin
// Terraform CLI versions to exact X.Y.Z semver releases or matrix references without "latest".
func TestUnitTerraformPinningWorkflows(t *testing.T) {
	t.Parallel()

	exactSemverPattern := regexp.MustCompile(`^\d+\.\d+\.\d+$`)

	workflowCases := []struct {
		name         string
		workflowPath string
	}{
		{
			name:         "build_workflow_setup_terraform_pinned",
			workflowPath: filepath.Join(".github", "workflows", "build.yml"),
		},
		{
			name:         "test_workflow_setup_terraform_pinned",
			workflowPath: filepath.Join(".github", "workflows", "test.yml"),
		},
		{
			name:         "release_validate_workflow_setup_terraform_pinned",
			workflowPath: filepath.Join(".github", "workflows", "_release-validate.yml"),
		},
	}

	for _, tc := range workflowCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw := readRepoFile(t, tc.workflowPath)
			var doc workflowDocument
			require.NoError(t, yaml.Unmarshal(raw, &doc))

			setupStepsFound := 0
			for jobName, job := range doc.Jobs {
				for idx, step := range job.Steps {
					if !strings.HasPrefix(step.Uses, "hashicorp/setup-terraform") {
						continue
					}
					setupStepsFound++

					rawVersion, ok := step.With["terraform_version"]
					require.True(t, ok, "job %q step %d (%s) must define with.terraform_version", jobName, idx, step.Uses)

					versionStr := strings.TrimSpace(fmt.Sprint(rawVersion))
					isExactSemver := exactSemverPattern.MatchString(versionStr)
					isMatrixRef := versionStr == "${{ matrix.terraform }}"
					assert.True(t, isExactSemver || isMatrixRef,
						"job %q step %d terraform_version %q must be exact X.Y.Z semver or ${{ matrix.terraform }}",
						jobName, idx, versionStr)
				}
			}

			assert.Greater(t, setupStepsFound, 0, "expected at least one hashicorp/setup-terraform step in %s", tc.workflowPath)
		})
	}

	t.Run("test_workflow_matrix_prep_exact_versions", func(t *testing.T) {
		t.Parallel()

		raw := readRepoFile(t, filepath.Join(".github", "workflows", "test.yml"))
		var doc workflowDocument
		require.NoError(t, yaml.Unmarshal(raw, &doc))

		matrixPrepJob, ok := doc.Jobs["matrix_prep"]
		require.True(t, ok, "expected matrix_prep job in test.yml")

		var setMatrixStep *workflowStep
		for idx := range matrixPrepJob.Steps {
			if matrixPrepJob.Steps[idx].ID == "set-matrix" {
				setMatrixStep = &matrixPrepJob.Steps[idx]
				break
			}
		}
		require.NotNil(t, setMatrixStep, "expected set-matrix step in matrix_prep job")

		primaryPattern := regexp.MustCompile(`PRIMARY_TF_VERSION="([^"]+)"`)
		primaryMatches := primaryPattern.FindStringSubmatch(setMatrixStep.Run)
		require.Len(t, primaryMatches, 2, "expected PRIMARY_TF_VERSION=\"<X.Y.Z>\" in matrix_prep step")

		primaryVersion := primaryMatches[1]
		assert.Regexp(t, exactSemverPattern, primaryVersion,
			"PRIMARY_TF_VERSION %q must be an exact X.Y.Z semver", primaryVersion)

		matrixLinePattern := regexp.MustCompile(`matrix=(\[[^\n]*?\])`)
		matrixMatches := matrixLinePattern.FindAllStringSubmatch(setMatrixStep.Run, -1)
		require.GreaterOrEqual(t, len(matrixMatches), 2,
			"expected both regression and full matrix= assignments in matrix_prep step")

		for _, match := range matrixMatches {
			rawArray := match[1]
			assert.NotContains(t, strings.ToLower(rawArray), "latest",
				"matrix assignment %q must not contain latest", rawArray)

			unescaped := strings.ReplaceAll(rawArray, `\"`, `"`)
			substituted := strings.ReplaceAll(unescaped, "${PRIMARY_TF_VERSION}", primaryVersion)
			substituted = strings.ReplaceAll(substituted, "$PRIMARY_TF_VERSION", primaryVersion)

			var versions []string
			require.NoError(t, json.Unmarshal([]byte(substituted), &versions),
				"expected matrix assignment %q (expanded: %q) to be valid JSON string array", rawArray, substituted)
			require.NotEmpty(t, versions, "matrix version list must not be empty")

			for _, version := range versions {
				assert.Regexp(t, exactSemverPattern, version,
					"matrix Terraform version %q must be an exact X.Y.Z semver without minor-only entries", version)
			}
		}
	})
}

// TestUnitTerraformPinningRootModule verifies that root main.tf and .terraform.lock.hcl
// declare matching exact Terraform CLI and provider pins with multi-platform lockfile hashes.
func TestUnitTerraformPinningRootModule(t *testing.T) {
	t.Parallel()

	t.Run("main_tf_declares_exact_pins", func(t *testing.T) {
		t.Parallel()

		mainTF := string(readRepoFile(t, "main.tf"))

		reqVerPattern := regexp.MustCompile(`(?m)^\s*required_version\s*=\s*"([^"]+)"`)
		reqVerMatch := reqVerPattern.FindStringSubmatch(mainTF)
		require.Len(t, reqVerMatch, 2, "expected required_version in main.tf")

		reqVerConstraint := reqVerMatch[1]
		for _, forbidden := range []string{"~>", ">=", ">", "<"} {
			assert.NotContains(t, reqVerConstraint, forbidden,
				"required_version %q must use an exact pin without %q", reqVerConstraint, forbidden)
		}
		assert.Regexp(t, regexp.MustCompile(`^=\s*\d+\.\d+\.\d+$`), reqVerConstraint,
			"required_version %q must match exact pin format '= X.Y.Z'", reqVerConstraint)

		assert.Regexp(t, regexp.MustCompile(`(?m)^\s*source\s*=\s*"aembit/aembit"`), mainTF,
			"expected aembit/aembit provider source in main.tf")

		providerVerPattern := regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"]+)"`)
		providerVerMatch := providerVerPattern.FindStringSubmatch(mainTF)
		require.Len(t, providerVerMatch, 2, "expected provider version in main.tf")

		providerConstraint := providerVerMatch[1]
		for _, forbidden := range []string{"~>", ">=", ">", "<"} {
			assert.NotContains(t, providerConstraint, forbidden,
				"provider version %q must use an exact pin without %q", providerConstraint, forbidden)
		}
		assert.Regexp(t, regexp.MustCompile(`^=\s*\d+\.\d+\.\d+$`), providerConstraint,
			"provider version %q must match exact pin format '= X.Y.Z'", providerConstraint)
	})

	t.Run("lockfile_matches_main_tf_and_has_multi_platform_hashes", func(t *testing.T) {
		t.Parallel()

		mainTF := string(readRepoFile(t, "main.tf"))
		providerVerPattern := regexp.MustCompile(`(?m)^\s*version\s*=\s*"=\s*(\d+\.\d+\.\d+)"`)
		providerVerMatch := providerVerPattern.FindStringSubmatch(mainTF)
		require.Len(t, providerVerMatch, 2, "expected exact provider version '= X.Y.Z' in main.tf")
		expectedVersion := providerVerMatch[1]

		lockContent := string(readRepoFile(t, ".terraform.lock.hcl"))
		blockPattern := regexp.MustCompile(`(?s)provider\s+"registry\.terraform\.io/aembit/aembit"\s*\{(.*?)\n\}`)
		blockMatch := blockPattern.FindStringSubmatch(lockContent)
		require.Len(t, blockMatch, 2, "expected registry.terraform.io/aembit/aembit block in .terraform.lock.hcl")
		providerBlock := blockMatch[1]

		lockVerPattern := regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"]+)"`)
		lockVerMatch := lockVerPattern.FindStringSubmatch(providerBlock)
		require.Len(t, lockVerMatch, 2, "expected version attribute in .terraform.lock.hcl provider block")
		assert.Equal(t, expectedVersion, lockVerMatch[1],
			"lockfile provider version must match exact version declared in main.tf")

		lockConstraintPattern := regexp.MustCompile(`(?m)^\s*constraints\s*=\s*"([^"]+)"`)
		lockConstraintMatch := lockConstraintPattern.FindStringSubmatch(providerBlock)
		require.Len(t, lockConstraintMatch, 2, "expected constraints attribute in .terraform.lock.hcl provider block")
		assert.Equal(t, expectedVersion, lockConstraintMatch[1],
			"lockfile provider constraints must match exact version declared in main.tf")

		hashesPattern := regexp.MustCompile(`(?s)hashes\s*=\s*\[(.*?)\]`)
		hashesMatch := hashesPattern.FindStringSubmatch(providerBlock)
		require.Len(t, hashesMatch, 2, "expected hashes list in .terraform.lock.hcl provider block")

		hashItemPattern := regexp.MustCompile(`"([^"]+)"`)
		hashItems := hashItemPattern.FindAllStringSubmatch(hashesMatch[1], -1)

		h1Count := 0
		zhCount := 0
		for _, item := range hashItems {
			hashVal := item[1]
			switch {
			case strings.HasPrefix(hashVal, "h1:"):
				h1Count++
			case strings.HasPrefix(hashVal, "zh:"):
				zhCount++
			}
		}

		assert.GreaterOrEqual(t, h1Count, 2,
			"expected at least 2 h1: hashes in .terraform.lock.hcl for multi-platform coverage")
		assert.GreaterOrEqual(t, zhCount, 1,
			"expected at least 1 zh: hash in .terraform.lock.hcl")
	})
}

// TestUnitTerraformPinningRenovateConfig verifies that renovate.json scopes the Terraform
// manager to main.tf, pins workflow Terraform CLI versions via custom regex, and holds
// HashiCorp updates behind dependencyDashboardApproval after general grouping rules.
func TestUnitTerraformPinningRenovateConfig(t *testing.T) {
	t.Parallel()

	raw := readRepoFile(t, "renovate.json")
	var cfg renovateConfig
	require.NoError(t, json.Unmarshal(raw, &cfg))

	t.Run("terraform_manager_restricted_to_main_tf", func(t *testing.T) {
		t.Parallel()

		expectedPattern := `/^main\.tf$/`
		assert.Equal(t, []string{expectedPattern}, cfg.Terraform.ManagerFilePatterns,
			"terraform.managerFilePatterns must restrict the terraform manager solely to main.tf")

		compiled := parseRenovateRegex(t, expectedPattern)
		assert.True(t, compiled.MatchString("main.tf"), "pattern must match main.tf")
		assert.False(t, compiled.MatchString("examples/resources/aembit_role/resource.tf"),
			"pattern must not match example Terraform files")
	})

	t.Run("custom_regex_manager_tracks_workflows", func(t *testing.T) {
		t.Parallel()

		found := false
		for _, cm := range cfg.CustomManagers {
			if cm.CustomType != "regex" {
				continue
			}
			for _, pattern := range cm.ManagerFilePatterns {
				compiled := parseRenovateRegex(t, pattern)
				if compiled.MatchString(".github/workflows/build.yml") &&
					compiled.MatchString(".github/workflows/test.yml") &&
					compiled.MatchString(".github/workflows/_release-validate.yml") {
					found = true
					assert.NotEmpty(t, cm.MatchStrings,
						"workflow custom regex manager must define matchStrings")
				}
			}
		}
		assert.True(t, found,
			"expected a customManagers regex entry matching .github/workflows/(build|test|_release-validate).yml")
	})

	t.Run("terraform_package_rule_uses_pin_strategy", func(t *testing.T) {
		t.Parallel()

		foundPinRule := false
		for _, rule := range cfg.PackageRules {
			if slices.Contains(rule.MatchManagers, "terraform") && rule.RangeStrategy == "pin" {
				foundPinRule = true
				break
			}
		}
		assert.True(t, foundPinRule,
			"expected a packageRule for terraform manager with rangeStrategy == \"pin\"")
	})

	t.Run("hashicorp_hold_rules_and_ordering", func(t *testing.T) {
		t.Parallel()

		generalGroupIndices := map[string]int{
			"gomod":          -1,
			"github-actions": -1,
			"terraform":      -1,
		}

		for idx, rule := range cfg.PackageRules {
			isHold := rule.DependencyDashboardApproval != nil && *rule.DependencyDashboardApproval
			if isHold || len(rule.MatchPackageNames) > 0 || rule.GroupName == "" {
				continue
			}
			for _, manager := range []string{"gomod", "github-actions", "terraform"} {
				if slices.Equal(rule.MatchManagers, []string{manager}) {
					generalGroupIndices[manager] = idx
				}
			}
		}

		for manager, idx := range generalGroupIndices {
			require.GreaterOrEqual(t, idx, 0,
				"expected general grouping rule for manager %q in packageRules", manager)
		}

		holdSpecs := []struct {
			name                string
			generalManager      string
			expectedMgrs        []string
			expectedPkgPats     []string
			expectedExcludePkgs []string
		}{
			{
				name:            "gomod_hashicorp_hold",
				generalManager:  "gomod",
				expectedMgrs:    []string{"gomod"},
				expectedPkgPats: []string{`/^github\.com\/hashicorp\//`},
			},
			{
				name:                "github_actions_hashicorp_hold",
				generalManager:      "github-actions",
				expectedMgrs:        []string{"github-actions"},
				expectedPkgPats:     []string{`/^hashicorp\//`},
				expectedExcludePkgs: []string{"hashicorp/terraform"},
			},
			{
				name:            "terraform_and_custom_regex_hashicorp_hold",
				generalManager:  "terraform",
				expectedMgrs:    []string{"terraform", "custom.regex"},
				expectedPkgPats: []string{"hashicorp/terraform", `/^hashicorp\//`},
			},
			{
				name:            "github_actions_terraform_cli_hold",
				generalManager:  "github-actions",
				expectedMgrs:    []string{"github-actions"},
				expectedPkgPats: []string{"hashicorp/terraform"},
			},
		}

		var cliHoldGroupName string
		for _, spec := range holdSpecs {
			t.Run(spec.name, func(t *testing.T) {
				generalIdx := generalGroupIndices[spec.generalManager]
				generalGroupName := cfg.PackageRules[generalIdx].GroupName

				holdIdx := -1
				for idx, rule := range cfg.PackageRules {
					if rule.DependencyDashboardApproval == nil || !*rule.DependencyDashboardApproval {
						continue
					}
					if !slices.Equal(rule.MatchManagers, spec.expectedMgrs) {
						continue
					}
					allPatternsPresent := true
					for _, expectedPat := range spec.expectedPkgPats {
						if !slices.Contains(rule.MatchPackageNames, expectedPat) {
							allPatternsPresent = false
							break
						}
					}
					allExcludesPresent := true
					for _, expectedExcl := range spec.expectedExcludePkgs {
						if !slices.Contains(rule.ExcludePackageNames, expectedExcl) {
							allExcludesPresent = false
							break
						}
					}
					if allPatternsPresent && allExcludesPresent {
						holdIdx = idx
						assert.NotEmpty(t, rule.GroupName,
							"hold rule %s must define a dedicated groupName", spec.name)
						assert.NotEqual(t, generalGroupName, rule.GroupName,
							"hold rule %s must not reuse general groupName %q", spec.name, generalGroupName)
						if spec.name == "terraform_and_custom_regex_hashicorp_hold" {
							cliHoldGroupName = rule.GroupName
						}
						if spec.name == "github_actions_terraform_cli_hold" && cliHoldGroupName != "" {
							assert.Equal(t, cliHoldGroupName, rule.GroupName,
								"github-actions hashicorp/terraform must share the Terraform CLI hold groupName")
						}
						break
					}
				}

				require.GreaterOrEqual(t, holdIdx, 0,
					"expected dependencyDashboardApproval: true hold rule for %s", spec.name)
				assert.Greater(t, holdIdx, generalIdx,
					"hold rule %s (index %d) must appear AFTER general %s grouping rule (index %d)",
					spec.name, holdIdx, spec.generalManager, generalIdx)
			})
		}
	})
}
