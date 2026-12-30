provider "aembit" {
}

resource "aembit_trust_provider" "oauth_private_client_secret" {
	name                 = "TF Acceptance OAuth Private Client Secret"
	is_active            = true
	oauth_private_client = {}
}

resource "aembit_trust_provider_secret" "client_secret1" {
	trust_provider_id = aembit_trust_provider.oauth_private_client_secret.id
	name              = "primary-client-secret"
	secret            = "CLIENT_SECRET_1"
	type              = "ClientSecret"
	expires_at        = "CLIENT_SECRET_EXPIRES_AT_1"
}

resource "aembit_trust_provider_secret" "client_secret2" {
	trust_provider_id = aembit_trust_provider.oauth_private_client_secret.id
	name              = "secondary-client-secret"
	secret            = "CLIENT_SECRET_2"
	type              = "ClientSecret"
}
