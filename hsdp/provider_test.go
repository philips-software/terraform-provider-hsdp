package hsdp_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/philips-software/terraform-provider-hsdp/hsdp"
)

func TestProvider(t *testing.T) {
	if err := hsdp.Provider("v0.0.0").InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func TestProvider_impl(t *testing.T) {
	var _ = hsdp.Provider("v0.0.0")
}

// TestProvider_retryMaxDefaultsOn guards against https://github.com/philips-software/terraform-provider-hsdp/issues/369:
// retry_max must default to a positive value so 429/5xx responses are retried with
// backoff out of the box, without requiring users to discover and set this themselves.
func TestProvider_retryMaxDefaultsOn(t *testing.T) {
	p := hsdp.Provider("v0.0.0")
	retryMax := p.Schema["retry_max"]
	def, err := retryMax.DefaultValue()
	if err != nil {
		t.Fatalf("err: %s", err)
	}
	if def == nil || def.(int) <= 0 {
		t.Fatalf("expected retry_max to default to a positive value, got %v", def)
	}
}

// credentialAttributeRe matches string attribute names that look like they hold
// credential material and are expected to carry Sensitive: true. "signature" is
// matched explicitly because, for hsdp_tenant_key, it is an HMAC over a payload
// fully reconstructable from the resource's other (non-sensitive) attributes, so
// leaking it is equivalent to leaking the generated API key.
var credentialAttributeRe = regexp.MustCompile(`(?i)(secret|password|token|_key|_pem)$|^signature$`)

// credentialAttributeAllowList covers identifier-style names that match
// credentialAttributeRe but are not secrets themselves (e.g. an ID paired with a key).
var credentialAttributeAllowList = map[string]bool{
	"client_id":                    true,
	"hsdp_product_key":             true,
	"key_id":                       true,
	"public_key":                   true,
	"kinesis_stream_partition_key": true,
	"cert_pem":                     true,
}

func TestProvider_credentialAttributesAreSensitive(t *testing.T) {
	p := hsdp.Provider("v0.0.0")

	var walk func(prefix string, res *schema.Resource)
	walk = func(prefix string, res *schema.Resource) {
		if res == nil {
			return
		}
		for name, s := range res.Schema {
			path := prefix + "." + name
			if s.Type == schema.TypeString && credentialAttributeRe.MatchString(name) &&
				!credentialAttributeAllowList[name] && !s.Sensitive {
				t.Errorf("%s: attribute %q looks like a credential but is missing Sensitive: true", path, name)
			}
			if s.Elem != nil {
				if elemRes, ok := s.Elem.(*schema.Resource); ok {
					walk(path, elemRes)
				}
			}
		}
	}

	for name, res := range p.ResourcesMap {
		walk("resource."+name, res)
	}
	for name, res := range p.DataSourcesMap {
		walk("data."+name, res)
	}
}
