provider "aembit" {
}

resource "aembit_trust_provider" "oauth_private_client" {
	name                 = "TF Acceptance OAuth Private Client"
	is_active            = true
	oauth_private_client = {}
}
