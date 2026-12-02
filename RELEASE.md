# Release Process

This document describes the Release Candidate (RC) and General Availability (GA) release workflows for `terraform-provider-aembit`.

## Overview & Tag Rules

Releases are driven by SemVer Git tags pushed to `main` after CI passes. Two distinct workflows handle pre-release validation builds and public Terraform Registry releases:

| Release Type | Tag Format | Matching Regex | Workflow | Behavior |
| :--- | :--- | :--- | :--- | :--- |
| **Release Candidate (RC) / Pre-release** | `vX.Y.Z-rc.N` (e.g., `v1.37.0-rc.1`) | `^v(0\|[1-9][0-9]*)\.(0\|[1-9][0-9]*)\.(0\|[1-9][0-9]*)-(0\|[1-9][0-9]*\|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.(0\|[1-9][0-9]*\|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*$` (triggered by `v*-*`) | [`.github/workflows/release-rc.yml`](.github/workflows/release-rc.yml) | Runs pre-flight validation, builds & GPG-signs `dist/` via `goreleaser release --clean --skip=publish`, stages the registry manifest, and uploads the `terraform-provider-aembit` GitHub Actions artifact (30-day retention). **Does not** create a GitHub Release or trigger the `registry.terraform.io` webhook. |
| **General Availability (GA)** | `vX.Y.Z` (e.g., `v1.37.0`) | `^v(0\|[1-9][0-9]*)\.(0\|[1-9][0-9]*)\.(0\|[1-9][0-9]*)$` (triggered by `v*`, excluding `v*-*`) | [`.github/workflows/release.yml`](.github/workflows/release.yml) | Runs pre-flight validation, builds & GPG-signs archives, attaches all release assets to the GitHub Release, uploads the `terraform-provider-aembit` workflow artifact (14-day retention), and triggers Terraform Registry publication. |

## Pre-Flight Quality Gate

Both `release-rc.yml` and `release.yml` execute [`.github/workflows/_release-validate.yml`](.github/workflows/_release-validate.yml) before GoReleaser runs. Release builds will fail unless every check passes:

1. **Tag SemVer Validation**: Verifies `github.ref_name` strictly matches the expected GA or pre-release SemVer regex.
2. **Main Branch Ancestry**: Confirms the tagged commit (`github.sha`) is contained in `origin/main` (preventing releases from unmerged feature or topic branches).
3. **Submodule Alignment (`aembit_api_client`)**: Confirms the checked-out `aembit_api_client` submodule commit matches or is an ancestor of `origin/main` (preventing releases pointing to unmerged submodule branches).
4. **Build & Lint**: Runs `go mod download`, `go build -v .`, and `golangci-lint`.
5. **Unit Tests**: Runs `go test -race ./...`.
6. **Documentation Drift Check**: Runs `go generate ./...` and asserts `git diff --compact-summary --ignore-space-at-eol --exit-code` produces zero uncommitted changes.

> **Note:** Full `TF_ACC=1` acceptance tests run automatically on pull requests and pushes to `main` via [`.github/workflows/test.yml`](.github/workflows/test.yml). Ensure `Tests` is green on the target `main` commit before tagging an RC or GA release.

## Publishing and Testing a Release Candidate (RC)

### 1. Tag and Push an RC

Create and push an RC tag from a verified, green `main` commit:

```bash
git checkout main
git pull --ff-only origin main
git tag v1.37.0-rc.1
git push origin v1.37.0-rc.1
```

Wait for the **Release Candidate** GitHub Actions workflow to complete, and note its `<run-id>`:

```bash
gh run list --workflow=release-rc.yml --limit 5
gh run watch <run-id>
```

### 2. Download and Verify the Signed `dist/` Artifact

Download the `terraform-provider-aembit` artifact from the completed run:

```bash
gh run download <run-id> -n terraform-provider-aembit -D ./rc-dist
cd ./rc-dist
```

Verify the SHA-256 checksums for the archives and manifest, and verify the detached GPG signature (requires the Aembit release GPG public key in your local keyring):

```bash
shasum -a 256 -c terraform-provider-aembit_1.37.0-rc.1_SHA256SUMS
gpg --verify terraform-provider-aembit_1.37.0-rc.1_SHA256SUMS.sig terraform-provider-aembit_1.37.0-rc.1_SHA256SUMS
```

### 3. Configure Terraform `filesystem_mirror` for Local Testing

Terraform supports a **packed layout** for `filesystem_mirror`, allowing you to test the exact signed `.zip` archive from `rc-dist/` without unpacking it or querying `registry.terraform.io`.

Create the mirror directory for `registry.terraform.io/aembit/aembit` and copy your platform's `.zip` archive (for example, `darwin_arm64` or `linux_amd64`) directly into it:

```bash
mkdir -p ~/.terraform.d/plugins/registry.terraform.io/aembit/aembit
cp ./terraform-provider-aembit_1.37.0-rc.1_darwin_arm64.zip \
  ~/.terraform.d/plugins/registry.terraform.io/aembit/aembit/
```

Configure `~/.terraformrc` to resolve `registry.terraform.io/aembit/aembit` exclusively from the local mirror while allowing all other providers to install directly:

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/Users/<your-username>/.terraform.d/plugins"
    include = ["registry.terraform.io/aembit/aembit"]
  }
  direct {
    exclude = ["registry.terraform.io/aembit/aembit"]
  }
}
```

> **Note:** Replace `/Users/<your-username>` with your actual home directory path (HCL does not expand `~` inside `filesystem_mirror.path`). If you prefer an unpacked layout instead of the packed `.zip`, place the extracted binary at `~/.terraform.d/plugins/registry.terraform.io/aembit/aembit/<version>/<os>_<arch>/terraform-provider-aembit_v<version>`.

### 4. Initialize and Test with Terraform

Pin the exact RC version in your test Terraform configuration's `required_providers` block:

```hcl
terraform {
  required_providers {
    aembit = {
      source  = "aembit/aembit"
      version = "1.37.0-rc.1"
    }
  }
}
```

Initialize and verify Terraform resolves the local RC build:

```bash
terraform init -upgrade
terraform providers
terraform plan
```

When finished testing, remove or comment out the `~/.terraformrc` override (or delete the RC `.zip` from `~/.terraform.d/plugins/registry.terraform.io/aembit/aembit/`) so normal Registry resolution resumes.

## Publishing a GA Release with AI Release Notes

GA releases publish to GitHub Releases and the Terraform Registry while preserving maintainer-authored AI release notes:

1. **Generate Release Notes & Create/Publish the GitHub Release with Tag**:
   - Maintainers generate AI release notes and create and publish the GitHub Release alongside the `vX.Y.Z` tag (e.g., `v1.37.0`) at tag creation time.
   - Creating the `vX.Y.Z` tag triggers [`.github/workflows/release.yml`](.github/workflows/release.yml).
2. **GoReleaser Finds the Release by Tag & Preserves Existing Release Notes**:
   - [`.goreleaser.yaml`](.goreleaser.yaml) omits `use_existing_draft` (default `false`) and is configured with:
     - `release.mode: keep-existing` — looks up the existing GitHub Release by tag (`GetReleaseByTag`) regardless of release title and leaves the pre-populated AI release body verbatim.
     - `changelog.disable: true` — prevents GoReleaser from overwriting notes with an auto-generated commit log.
     - `release.prerelease: auto` and `make_latest: '{{ if .Prerelease }}false{{ else }}true{{ end }}'` — marks GA tags as the latest release while preventing accidental pre-release promotion.
     - GoReleaser then attaches all signed archives, checksums, signature, and manifest to that release.
3. **Attached Assets & Registry Sync**:
   - GoReleaser builds cross-platform binaries, packages `.zip` archives, signs `SHA256SUMS` with the Aembit GPG key (`PGP_PRIVATE_KEY`), and attaches:
     - `terraform-provider-aembit_<version>_<os>_<arch>.zip` archives
     - `terraform-provider-aembit_<version>_SHA256SUMS`
     - `terraform-provider-aembit_<version>_SHA256SUMS.sig`
     - `terraform-provider-aembit_<version>_manifest.json`
   - Once the GitHub Release is published with signed assets and manifest, the `registry.terraform.io` webhook automatically ingests and publishes the new provider version.
