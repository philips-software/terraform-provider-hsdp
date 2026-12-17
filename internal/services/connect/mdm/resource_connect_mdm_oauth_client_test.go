package mdm_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/philips-software/terraform-provider-hsdp/internal/services/connect/mdm"
)

// TestResourceConnectMDMOAuthClient_RedirectionURIsRejectEmpty guards against
// https://github.com/philips-software/terraform-provider-hsdp/issues/437: the
// backend silently drops empty-string redirection URIs, which used to make
// `redirection_uris = [""]` destroy and recreate the resource on every apply
// because state could never match that config. Reject it at plan time instead.
func TestResourceConnectMDMOAuthClient_RedirectionURIsRejectEmpty(t *testing.T) {
	r := mdm.ResourceConnectMDMOAuthClient()
	elem, ok := r.Schema["redirection_uris"].Elem.(*schema.Schema)
	if !ok {
		t.Fatalf("expected redirection_uris.Elem to be *schema.Schema")
	}
	if elem.ValidateFunc == nil {
		t.Fatalf("expected redirection_uris.Elem to have a ValidateFunc")
	}

	if _, errs := elem.ValidateFunc("", "redirection_uris"); len(errs) == 0 {
		t.Errorf("expected an empty redirection_uri to be rejected")
	}
	if _, errs := elem.ValidateFunc("https://example.com/callback", "redirection_uris"); len(errs) != 0 {
		t.Errorf("expected a valid redirection_uri to be accepted, got errors: %v", errs)
	}
}
