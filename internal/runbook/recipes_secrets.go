// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import "github.com/arkwarden-io/arkwarden-runbooks/internal/estate"

var secretRecipes = map[string]recipe{
	"aws_secretsmanager_secret":    awsSecret,
	"azurerm_key_vault_secret":     azureSecret,
	"google_secret_manager_secret": googleSecret,
}

func awsSecret(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the current version and its stages. Note RotationEnabled.", awsSecretDescribe),
		cmd(r, "If rotation is enabled, rotate now. The rotation function must be healthy: check its last run first.", awsSecretRotate),
		cmd(r, "If rotation is not set up, write the new value from a file, which keeps it out of the shell history. It replaces the current value for every consumer.", awsSecretPut),
		cmd(r, "Check the new version holds AWSCURRENT and the old one holds AWSPREVIOUS. A rotation runs in the background: repeat until no other version holds AWSPENDING.", awsSecretVersions),
		note(r, "Restart or refresh every consumer that caches the value, then check it authenticates with the new one."),
		cmd(r, "Terraform: expect no changes on the secret. If the code also manages a version of it, it must ignore the secret string, or the next apply reverts the rotation.", tfPlanTarget),
		cmd(r, "Rollback: move AWSCURRENT back to the previous version. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.", awsSecretRevert),
	}
}

func azureSecret(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the current version. It is the last part of the id.", azKVVersions),
		cmd(r, "Write the new value from a file as a new version. Only its ID is printed, never the value.", azKVSet),
		cmd(r, "Check the new version is enabled and newest.", azKVVersions),
		note(r, "Consumers that read the secret without a version get the new one on their next read. Restart those that cache it, then check they authenticate."),
		cmd(r, "Terraform: expect no changes. If the code sets the value, it will overwrite your rotation on the next apply: make the code ignore the value, or change it there instead.", tfPlanTarget),
		cmd(r, "Rollback: fetch the previous version's value into a file.", azKVDownload),
		cmd(r, "Rollback: write it back as the newest version, then delete the file. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.", azKVRevert),
	}
}

func googleSecret(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the current version number.", gcSecretVersions),
		cmd(r, "Add the new value from a file as a new version.", gcSecretAdd),
		cmd(r, "Check the new version is enabled.", gcSecretVersions),
		note(r, "Consumers that read the latest alias get the new version on their next read. Those pinned to a version number need the new number. Restart those that cache it, then check they authenticate."),
		cmd(r, "Terraform: expect no changes. If the code manages a version of this secret, it will conflict with yours: make it ignore the data.", tfPlanTarget),
		cmd(r, "Rollback: read the previous version's value into a file.", gcSecretAccess),
		cmd(r, "Rollback: add it back as the newest version, then delete the file. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.", gcSecretRevert),
		cmd(r, "Rollback: once consumers are healthy, disable the bad version.", gcSecretDisable),
	}
}

var keyRecipes = map[string]recipe{
	"aws_kms_key":           awsKey,
	"azurerm_key_vault_key": azureKey,
	"google_kms_crypto_key": googleKey,
}

func awsKey(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Check whether automatic rotation is on. It applies to symmetric encryption keys only.", awsKMSStatus),
		cmd(r, "If it is off, turn it on, and set it in the code too.", awsKMSEnable),
		cmd(r, "Rotate now.", awsKMSRotate),
		cmd(r, "Check the new rotation is listed.", awsKMSRotations),
		note(r, "The key ID and ARN do not change and old ciphertext still decrypts: no consumer needs a change."),
		cmd(r, "Terraform: expect no changes. A diff on key rotation means the code disagrees with the key: set it in the code.", tfPlanTarget),
		cmd(r, "Rollback: a rotation cannot be undone, and nothing breaks if it stays. To stop automatic rotation, turn it off and set it in the code.", awsKMSDisable),
	}
}

func azureKey(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Read the rotation policy. On-demand rotation follows it.", azKeyPolicy),
		cmd(r, "Record the current versions. The version is the last part of each kid.", azKeyVersions),
		cmd(r, "Rotate now. This creates a new version and makes it the latest.", azKeyRotate),
		cmd(r, "Check the new version exists and is enabled.", azKeyVersions),
		note(r, "Services that use the key by its versionless ID, such as storage encryption with a customer-managed key, or disk encryption with automatic key rotation on, pick up the new version themselves; others need the new version ID."),
		cmd(r, "Terraform: expect no changes. A diff on the rotation policy means the code disagrees with the key: set it in the code.", tfPlanTarget),
		note(r, "Rollback: old versions stay enabled and still decrypt. Point any consumer that broke at the previous version ID. Do not disable or delete versions that hold data."),
	}
}

func googleKey(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Read the primary version and the rotation schedule. <REGION> is the location of the key ring, such as europe-west2 or global.", gcKeyDescribe),
		cmd(r, "Record the current versions.", gcKeyVersions),
		cmd(r, "Create a new version and make it primary. --primary works for symmetric encryption keys only. An asymmetric key has no primary version: run the command without --primary, then give consumers the new version number.", gcKeyRotate),
		cmd(r, "Check the new version is enabled and primary.", gcKeyVersions),
		cmd(r, "Terraform: expect no changes. A diff on the rotation period means the code disagrees with the key: set it in the code.", tfPlanTarget),
		cmd(r, "Rollback: make the previous version primary again. Old versions keep decrypting; do not destroy any.", gcKeyRevert),
	}
}

var certRecipes = map[string]recipe{
	"aws_acm_certificate":                     awsCert,
	"azurerm_app_service_certificate":         azureCert,
	"azurerm_app_service_managed_certificate": azureManagedCert,
	"google_certificate_manager_certificate":  googleCert,
	"google_compute_managed_ssl_certificate":  googleClassicCert,
}

func awsCert(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Read status, renewal eligibility, expiry and each domain's validation status.", awsACMDescribe),
		note(r, "A public certificate renews itself while its DNS validation record exists. A validation status other than SUCCESS means the record is missing: recreate it in Terraform before anything else."),
		cmd(r, "Renew by hand only a certificate that has been exported; the API renews nothing else.", awsACMRenew),
		cmd(r, "Check the new expiry and renewal status.", awsACMDescribe),
		cmd(r, "Terraform: expect no changes. A diff on validation records is the usual cause of a stuck renewal.", tfPlanTarget),
		cmd(r, "If it cannot renew, plan a replacement. The new certificate has a new ARN; listeners and distributions must switch to it, so the code needs create_before_destroy, and they should take the ARN from an `aws_acm_certificate_validation`, so they move only once it is issued.", tfPlanReplace),
		cmd(r, "Apply the replacement. It replaces the certificate, so read the plan first.", tfApplyReplace),
		cmd(r, "Check the new certificate is ISSUED, then that the listeners serve it. <CERTIFICATE_ARN> here is the new one.", awsACMDescribe),
		note(r, "Rollback: a renewal keeps the ARN and cannot be undone. A replacement deletes the old certificate in the same apply, so there is none to go back to: replace only a certificate that cannot renew."),
	}
}

func azureCert(r estate.Resource) []Step {
	return []Step{
		cmd(r, "List the certificates with thumbprint, expiry and host names.", azCertList),
		note(r, "Renew the certificate at its source first: a new version in Key Vault, or a new PFX in the code. A Key Vault certificate syncs to App Service within about a day; import it to force the change now."),
		cmd(r, "Import the new version from Key Vault.", azCertImport),
		cmd(r, "Bind the new thumbprint to the host name.", azCertBind),
		cmd(r, "Check the new certificate and its expiry.", azCertList),
		cmd(r, "Terraform: the certificate and its binding change together. Expect a diff on the thumbprint until the code carries the new certificate.", tfPlanTarget),
		note(r, "Rollback: bind the old thumbprint again. It stays in the list until you delete it."),
	}
}

func azureManagedCert(r estate.Resource) []Step {
	return []Step{
		cmd(r, "List the certificates with thumbprint, expiry and host names.", azCertList),
		note(r, "App Service renews managed certificates itself. Renewal fails when the custom domain no longer validates: the CNAME or TXT record is gone, or the app is not reachable from the internet. Fix that first."),
		cmd(r, "Terraform: expect no changes. If the domain binding changed, this plan shows it.", tfPlanTarget),
		cmd(r, "If it will not renew, plan a replacement once the domain validates.", tfPlanReplace),
		cmd(r, "Apply the replacement.", tfApplyReplace),
		cmd(r, "Check the new certificate and its expiry.", azCertList),
		note(r, "Rollback: a managed certificate cannot be restored once replaced. Until the replacement is bound, the old one keeps serving."),
	}
}

func googleCert(r estate.Resource) []Step {
	return googleReplaceCert(r,
		st{"Read the certificate's state, expiry and provisioning issues.", gcCertDescribe},
		st{"If it is not ACTIVE, check the DNS authorization it uses. The CNAME it needs must exist and resolve.", gcCertAuthz},
		st{"Terraform: expect no changes. A diff on the DNS authorization record is the usual cause.", tfPlanTarget},
		st{"If it will not renew, replace it in two changes: with -replace, the map entry moves to a certificate that may not be provisioned yet. First add a second certificate in code, with a new name and a DNS authorization (one with load balancer authorization provisions only once it is in use), and leave the map entry on this one.", ""},
		st{"Then move the certificate map entry to the new certificate and remove the old one from the code, in a second change planned and applied the same way.", ""},
		gcCertDescribe)
}

func googleClassicCert(r estate.Resource) []Step {
	return googleReplaceCert(r,
		st{"Read the certificate's status, domain status and expiry.", gcSSLCertDescribe},
		st{"A Google-managed certificate renews while its domain points at the load balancer's IP address. PROVISIONING_FAILED_PERMANENTLY or FAILED_NOT_VISIBLE means the DNS record is wrong.", ""},
		st{"Terraform: expect no changes.", tfPlanTarget},
		st{"If it will not renew, replace it in two changes: with -replace, the target proxy moves to a certificate that is still provisioning, and HTTPS can fail for up to an hour. First add a second certificate in code, with a new name, and list both on the target proxy.", ""},
		st{"Then remove the old certificate from the proxy and the code, in a second change planned and applied the same way.", ""},
		gcSSLCertDescribe)
}

// googleReplaceCert frames a replacement beside the old certificate, which
// serves until the new one is ACTIVE.
func googleReplaceCert(r estate.Resource, read, cause, plan, add, remove st, describe string) []Step {
	return stepsFor(r, read, cause, plan, add,
		st{"Plan and save the plan. It must destroy nothing.", tfPlanOut},
		st{"Apply exactly that plan.", tfApplyPlan},
		st{"Wait until the new certificate is ACTIVE; this can take an hour. <CERTIFICATE_NAME> here is the new one.", describe},
		remove,
		st{"Rollback: until the second change, the old certificate is still there: revert the first change to remove the new one.", ""},
	)
}
