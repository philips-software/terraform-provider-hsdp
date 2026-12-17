---
subcategory: "Provisioning"
---

# Data Source: hsdp_connect_iot_provisioning_orgconfiguration

Retrieves an existing Connect IoT Provisioning organization configuration.

## Example Usage

```hcl
data "hsdp_connect_iot_provisioning_orgconfiguration" "myconfig" {
  organization_guid = var.organization_guid
}

output "public_key" {
  value = data.hsdp_connect_iot_provisioning_orgconfiguration.myconfig.bootstrap_signature[0].public_key
}
```

## Argument Reference

The following arguments are required:

* `organization_guid` - (Required) The organization GUID to look up.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The ID of the organization configuration.
* `service_account` - Service account configuration block containing:
  * `service_account_id` - The service account ID.
  * `service_account_key` - (Sensitive) The service account private key.
* `bootstrap_signature` - Bootstrap signature configuration block containing:
  * `algorithm` - The signing algorithm used (e.g. "RSA-SHA256").
  * `public_key` - The public key for signature verification.
  * `config` - Additional configuration block containing:
    * `type` - The signature type (e.g. "RSA", "ECC", "DSA").
    * `padding` - The padding type (e.g. "RSA_PKCS1_PSS_PADDING").
    * `salt_length` - The salt length configuration (e.g. "RSA_PSS_SALTLEN_MAX_SIGN").
