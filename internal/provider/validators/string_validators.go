package validators

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	UUIDRegex = regexp.MustCompile(
		`^[{]?[0-9a-fA-F]{8}-([0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}[}]?$`,
	)
	EmailRegex = regexp.MustCompile(
		`^[a-zA-Z0-9_.+-]+@[a-zA-Z0-9-]+\.[a-zA-Z0-9-.]+$`,
	)
	SnowflakeAccountRegex  = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
	SnowflakeUserNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_@]+$`)
	UrlSchemeRegex         = regexp.MustCompile(`^http(s)?:\/\/.*$`)
	SecureURLRegex         = regexp.MustCompile(
		`^https:\/\/[a-zA-Z0-9\-.]+\.[a-zA-Z]{2,}(\/\S*)?$`,
	)
	// OAuthIssuerURLRegex matches HTTPS URLs with a domain host, optional port, optional path,
	// and no query or fragment components (per RFC 8414 and RFC 9207).
	OAuthIssuerURLRegex = regexp.MustCompile(
		`^https:\/\/[a-zA-Z0-9\-.]+\.[a-zA-Z]{2,}(:\d{1,5})?(\/[^?#\s]*)?$`,
	)
	HostNameRegex = regexp.MustCompile(
		`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)*(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)$`,
	)
	HostIPRegex = regexp.MustCompile(
		`^((?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)$`,
	)
	StructuralHostRegex = regexp.MustCompile(
		`^(?:(?:[a-zA-Z\d*](?:[a-zA-Z\d*-]*[a-zA-Z\d*])?\.)*(?:[a-zA-Z\d](?:[a-zA-Z\d-]*[a-zA-Z\d])?)\.(?:[a-zA-Z\d](?:[a-zA-Z\d-]*[a-zA-Z\d])?)|[a-zA-Z\d](?:[a-zA-Z\d-]*[a-zA-Z\d])?)$`,
	)
	S3BucketRegionRegex = regexp.MustCompile(`^[a-z\-\d]+$`)
	S3BucketNameRegex   = regexp.MustCompile(`^[a-z\d][a-z\-\.\d]{1,61}?[a-z\d]$`)
	S3PathPrefixRegex   = regexp.MustCompile(
		`^[^\\\{\}\^\%` + "`" + `""'~#\[\]\>\<\|\x80-\xff]*$`,
	)
	GCSBucketNameSimpleRegex     = regexp.MustCompile(`^[a-z0-9-_]{3,63}$`)
	GCSBucketNameWithPeriodRegex = regexp.MustCompile(`^[a-z0-9-\._]{3,222}$`)
	GCSPathPrefixRegex           = regexp.MustCompile(`^[^#\[\]*?:\"<>|]{0,256}$`)
	HecHostPortRegex             = regexp.MustCompile(`^([a-zA-Z0-9.-]+):(\d{2,5})$`)
	AuthenticationTokenRegex     = regexp.MustCompile(
		`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`,
	)
	ApiKeyRegex = regexp.MustCompile(`^[a-fA-F0-9-]{32,40}$`)
	Base64Regex = regexp.MustCompile(
		`^(?:[A-Za-z0-9+/]{4})*` +
			`(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`,
	)
	AwsIamRoleArnRegex = regexp.MustCompile(`^arn:aws:iam::\d{12}:role/[\w+=,.@/-]+$`)
	CimdUrlRegex       = regexp.MustCompile(`^https:\/\/[a-zA-Z0-9\-.]+\.[a-zA-Z]{2,}\/[^?#@\s]+$`)
	// OAuthClientIdArnRegex matches Aembit OAuth Private Client identity ARNs in the format
	// aembit:<stack>:<tenant>:identity:oauth_private_client:<uuid>.
	OAuthClientIdArnRegex = regexp.MustCompile(
		`^aembit:[a-zA-Z0-9_-]+:[a-zA-Z0-9_-]+:identity:oauth_private_client:[0-9a-fA-F]{8}-([0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}$`,
	)
	AwsSecretArnRegex = regexp.MustCompile(
		`^arn:aws:secretsmanager:[a-z0-9-]+:\d{12}:secret:[A-Za-z0-9/_+=.@-]+-[A-Za-z0-9]{6}$`,
	)
	SpiffeRegex = regexp.MustCompile(
		`^spiffe:\/\/`,
	)
	IdentityProviderIDPrefixRegex = regexp.MustCompile(`^idp_\S+`)
	ServiceAccountIDPrefixRegex   = regexp.MustCompile(`^user-\S+`)
	// UrlPathRegex matches URL paths starting with a slash, multi-segment paths, optional trailing slashes, and percent-encoded characters.
	UrlPathRegex = regexp.MustCompile(
		`^/(?:(?:[\w.\-~!$&'()*+,;=:@]|%[0-9A-Fa-f]{2})+(?:/(?:[\w.\-~!$&'()*+,;=:@]|%[0-9A-Fa-f]{2})+)*(?:/)?)?$`,
	)
)

func NameLengthValidation() validator.String {
	return stringvalidator.LengthBetween(1, 128)
}

func UUIDRegexValidation() validator.String {
	return stringvalidator.RegexMatches(UUIDRegex, "must be a valid uuid")
}

func EmailValidation() validator.String {
	return stringvalidator.RegexMatches(EmailRegex, "must be a valid email")
}

func SnowflakeAccountValidation() validator.String {
	return stringvalidator.RegexMatches(
		SnowflakeAccountRegex,
		"must be a valid Snowflake Account ID",
	)
}

func SnowflakeUserNameValidation() validator.String {
	return stringvalidator.RegexMatches(
		SnowflakeUserNameRegex,
		"must be a valid Snowflake Username",
	)
}

func UrlSchemeValidation() validator.String {
	return stringvalidator.RegexMatches(UrlSchemeRegex, "must be a valid http(s) scheme")
}

func SecureURLValidation() validator.String {
	return stringvalidator.RegexMatches(SecureURLRegex, "must be a valid https url")
}

// optionalSecureURLValidator validates that non-empty string values conform to SecureURLValidation,
// while permitting null, unknown, and explicit empty string values.
type optionalSecureURLValidator struct {
	// delegate enforces HTTPS URL validation for non-empty values.
	delegate validator.String
}

// Ensure optionalSecureURLValidator implements validator.String.
var _ validator.String = optionalSecureURLValidator{}

// OptionalSecureURLValidation returns a validator.String that allows null, unknown, and empty string
// values, and delegates all non-empty values to SecureURLValidation.
func OptionalSecureURLValidation() validator.String {
	return optionalSecureURLValidator{
		delegate: SecureURLValidation(),
	}
}

// oauthIssuerURLValidator validates that a non-null, non-unknown string is a valid OAuth 2.0 Issuer URL
// (HTTPS scheme, domain host, optional valid port 1-65535, and no userinfo, query, or fragment components).
// Explicit empty strings are rejected so callers omit the attribute (null) instead.
type oauthIssuerURLValidator struct{}

// Ensure oauthIssuerURLValidator implements validator.String.
var _ validator.String = oauthIssuerURLValidator{}

// OAuthIssuerURLValidation validates that a string is a valid OAuth 2.0 Issuer URL
// (HTTPS scheme with no query or fragment components, per RFC 8414 and RFC 9207).
func OAuthIssuerURLValidation() validator.String {
	return oauthIssuerURLValidator{}
}

// Description returns a plain text description of the validator.
func (v oauthIssuerURLValidator) Description(_ context.Context) string {
	return "value must be a valid https url with no query or fragment components"
}

// MarkdownDescription returns a markdown description of the validator.
func (v oauthIssuerURLValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

// ValidateString validates that non-empty string values conform to RFC 8414 / RFC 9207 issuer URL rules.
func (v oauthIssuerURLValidator) ValidateString(
	_ context.Context,
	req validator.StringRequest,
	resp *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	raw := req.ConfigValue.ValueString()
	if !isValidOAuthIssuerURL(raw) {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Attribute Value Match",
			"Attribute "+req.Path.String()+" must be a valid https url with no query or fragment components, got: "+raw,
		)
	}
}

// isValidOAuthIssuerURL reports whether raw is a valid OAuth 2.0 Issuer URL with an HTTPS scheme,
// domain host, optional port in 1..65535, and no userinfo, query, or fragment components.
func isValidOAuthIssuerURL(raw string) bool {
	if !OAuthIssuerURLRegex.MatchString(raw) {
		return false
	}

	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" ||
		strings.Contains(raw, "#") || strings.Contains(raw, "?") {
		return false
	}

	if portStr := parsed.Port(); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return false
		}
	}

	return true
}

// Description returns a plain text description of the validator.
func (v optionalSecureURLValidator) Description(ctx context.Context) string {
	return v.delegate.Description(ctx) + " or be empty"
}

// MarkdownDescription returns a markdown description of the validator.
func (v optionalSecureURLValidator) MarkdownDescription(ctx context.Context) string {
	return v.delegate.MarkdownDescription(ctx) + " or be empty"
}

// ValidateString validates that non-empty string values conform to SecureURLValidation.
func (v optionalSecureURLValidator) ValidateString(
	ctx context.Context,
	req validator.StringRequest,
	resp *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.ValueString() == "" {
		return
	}

	v.delegate.ValidateString(ctx, req, resp)
}

func HostValidation() validator.String {
	return stringvalidator.RegexMatches(HostNameRegex, "must be a valid hostname")
}

func SafeWildcardHostNameValidation() validator.String {
	return stringvalidator.Any(
		stringvalidator.RegexMatches(HostIPRegex, "must be a valid hostname or IP address"),
		stringvalidator.RegexMatches(StructuralHostRegex, "must be a valid hostname or IP address"),
	)
}

func S3BucketRegionLengthValidation() validator.String {
	return stringvalidator.LengthBetween(8, 30)
}

func S3BucketRegionValidation() validator.String {
	return stringvalidator.RegexMatches(S3BucketRegionRegex, "must be a valid AWS S3 Bucket region")
}

func S3BucketNameLengthValidation() validator.String {
	return stringvalidator.LengthBetween(3, 63)
}

func S3BucketNameValidation() validator.String {
	return stringvalidator.RegexMatches(S3BucketNameRegex, "must be a valid AWS S3 Bucket name")
}

func S3PathPrefixLengthValidation() validator.String {
	return stringvalidator.LengthBetween(3, 800)
}

func S3PathPrefixValidation() validator.String {
	return stringvalidator.RegexMatches(S3PathPrefixRegex, "must be a valid AWS S3 path prefix")
}

func GCSBucketNameSimpleValidation() validator.String {
	return stringvalidator.RegexMatches(GCSBucketNameSimpleRegex, "must be a valid GCS Bucket name")
}

func GCSBucketNameWithPeriodValidation() validator.String {
	return stringvalidator.RegexMatches(
		GCSBucketNameWithPeriodRegex,
		"must be a valid GCS Bucket name",
	)
}

func GCSPathPrefixValidation() validator.String {
	return stringvalidator.RegexMatches(GCSPathPrefixRegex, "must be a valid GCS path prefix")
}

func AudienceValidation() validator.String {
	return stringvalidator.LengthBetween(0, 256)
}

func HecHostPortValidation() validator.String {
	return stringvalidator.RegexMatches(HecHostPortRegex, "must be a valid HEC host port")
}

func AuthenticationTokenValidation() validator.String {
	return stringvalidator.RegexMatches(
		AuthenticationTokenRegex,
		"must be a valid authentication token",
	)
}

func CrowdstrikeApiKeyValidation() validator.String {
	return stringvalidator.RegexMatches(ApiKeyRegex, "must be a valid API Key")
}

func Base64Validation() validator.String {
	return stringvalidator.RegexMatches(
		Base64Regex,
		"must be a valid base64-encoded string",
	)
}

func AwsIamRoleArnValidation() validator.String {
	return stringvalidator.RegexMatches(AwsIamRoleArnRegex, "must be a valid AWS ARN")
}

func AwsSecretArnValidation() validator.String {
	return stringvalidator.RegexMatches(
		AwsSecretArnRegex,
		"must be a valid AWS Secrets Manager secret ARN",
	)
}

func CimdUrlValidation() validator.String {
	return stringvalidator.RegexMatches(
		CimdUrlRegex,
		"must be a valid CIMD client ID URL (starts with https://, contains a path, and has no query string, fragment, or user information)",
	)
}

func SpiffeSubjectValidation() validator.String {
	return stringvalidator.RegexMatches(
		SpiffeRegex,
		"must be in the format: spiffe://trust-domain-name/path",
	)
}

func IdentityProviderIDPrefixValidation() validator.String {
	return stringvalidator.RegexMatches(
		IdentityProviderIDPrefixRegex,
		"must be prefixed with \"idp_\"",
	)
}

func ServiceAccountIDPrefixValidation() validator.String {
	return stringvalidator.RegexMatches(
		ServiceAccountIDPrefixRegex,
		"must be prefixed with \"user-\"",
	)
}

// UrlPathValidation validates that a string is a valid URL path conforming to UrlPathRegex.
func UrlPathValidation() validator.String {
	return stringvalidator.RegexMatches(
		UrlPathRegex,
		"must be a valid URL path",
	)
}
