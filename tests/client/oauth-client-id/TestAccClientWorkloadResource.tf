provider "aembit" {
	alias = "rs_loader"
}

data "aembit_resource_sets" "all" {
	provider = aembit.rs_loader
}

locals {
	tf_testing_rs_id = [for rs in data.aembit_resource_sets.all.resource_sets : rs.id if rs.name == "TF Testing"][0]
}

// Create a Provider and Resources in the TF Testing Resource Set
provider "aembit" {
	alias           = "rs_manager"
	resource_set_id = local.tf_testing_rs_id
}

resource "aembit_trust_provider" "oauth_private_client" {
	provider = aembit.rs_manager

	name                 = "TF Acceptance OAuth Client ID Trust Provider"
	is_active            = true
	oauth_private_client = {}
}

resource "aembit_identity_provider" "first" {
	provider = aembit.rs_manager

	name        = "TF Acceptance OAuth Client ID First IDP"
	description = "Acceptance Test Identity Provider"
	is_active   = true

	oidc = {
		oidc_base_url = "https://oauth-client-first.oidc.example.com"
		client_id     = "oauth_client_first_id"
		scopes        = "openid profile email"
		auth_type     = "ClientSecret"
		client_secret = "oauth_client_first_secret"
		pcke_required = true
	}
}

resource "aembit_identity_provider" "second" {
	provider = aembit.rs_manager

	name        = "TF Acceptance OAuth Client ID Second IDP"
	description = "Acceptance Test Identity Provider"
	is_active   = true

	oidc = {
		oidc_base_url = "https://oauth-client-second.oidc.example.com"
		client_id     = "oauth_client_second_id"
		scopes        = "openid profile email"
		auth_type     = "ClientSecret"
		client_secret = "oauth_client_second_secret"
		pcke_required = true
	}
}

resource "aembit_client_workload" "test" {
	provider = aembit.rs_manager

	name        = "TF Acceptance - OAuth Client ID"
	description = "Acceptance Test Client Workload"
	is_active   = false
	enforce_sso = true
	identities = [
		{
			type  = "oauthClientId"
			value = aembit_trust_provider.oauth_private_client.client_id
		},
		{
			type  = "oauthRedirectUri"
			value = "https://replace.aembit.local:12345"
		}
	]
	sso_identity_providers = [
		aembit_identity_provider.first.id,
		aembit_identity_provider.second.id,
	]
}
