// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

// DNS changes are made in code; the cloud commands only save and check.

var dnsRecipes = map[string]recipe{
	"aws_route53_record": awsDNSRecipe,
	"aws_route53_zone":   awsDNSRecipe,

	"azurerm_dns_zone":              azurePublicDNS,
	"azurerm_dns_a_record":          azurePublicDNS,
	"azurerm_dns_aaaa_record":       azurePublicDNS,
	"azurerm_dns_caa_record":        azurePublicDNS,
	"azurerm_dns_cname_record":      azurePublicDNS,
	"azurerm_dns_mx_record":         azurePublicDNS,
	"azurerm_dns_ns_record":         azurePublicDNS,
	"azurerm_dns_ptr_record":        azurePublicDNS,
	"azurerm_dns_srv_record":        azurePublicDNS,
	"azurerm_dns_txt_record":        azurePublicDNS,
	"azurerm_private_dns_zone":      azurePrivateDNS,
	"azurerm_private_dns_a_record":  azurePrivateDNS,
	"azurerm_private_dns_mx_record": azurePrivateDNS,

	"azurerm_private_dns_aaaa_record":  azurePrivateDNS,
	"azurerm_private_dns_cname_record": azurePrivateDNS,
	"azurerm_private_dns_ptr_record":   azurePrivateDNS,
	"azurerm_private_dns_srv_record":   azurePrivateDNS,
	"azurerm_private_dns_txt_record":   azurePrivateDNS,

	"google_dns_managed_zone": googleDNS,
	"google_dns_record_set":   googleDNS,
}

// dnsChange frames a change: save, read, edit the code, apply, check, revert.
func dnsChange(save, read, check st) recipe {
	return fixed(
		st{"Confirm Terraform tracks what you are about to change.", tfStateShow},
		save,
		read,
		st{"A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.", ""},
		st{"Change the record in the code. Do not change it in the console: the next apply would undo it.", ""},
		st{"Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.", tfPlanOut},
		st{"Apply exactly that plan.", tfApplyPlan},
		check,
		st{"Rollback: revert the code change and plan again.", tfPlanOut},
		st{"Rollback: apply exactly that plan, which restores the old value, then run the check again.", tfApplyPlan},
	)
}

var (
	awsDNSRecipe = dnsChange(
		st{"Back up the zone's records to a file.", awsZoneBackup},
		st{"Read the record as it is now.", awsDNSList},
		st{"Check what Route 53 answers. Clients may hold the old value until its TTL ends. This works for public zones only: for a private zone, run dig from inside a linked VPC.", awsDNSAnswer},
	)
	azurePublicDNS = dnsChange(
		st{"Back up the zone to a file.", azZoneBackup},
		st{"Read the record as it is now.", azRecordList},
		st{"Check the answer. Clients may hold the old value until its TTL ends.", digAnswer},
	)
	azurePrivateDNS = dnsChange(
		st{"Back up the zone to a file.", azPrivateZoneBackup},
		st{"Read the record as it is now.", azPrivateRecordList},
		st{"Check the answer from a machine inside a linked network: a private zone does not resolve outside it.", digAnswer},
	)
	googleDNS = dnsChange(
		st{"Back up the zone to a file.", gcZoneBackup},
		st{"Read the record as it is now.", gcDNSList},
		st{"Check the answer. Clients may hold the old value until its TTL ends. A private zone resolves only inside its networks.", digAnswer},
	)
)
