// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

var (
	awsRoleTypes      = []string{"aws_iam_role"}
	awsUserTypes      = []string{"aws_iam_user", "aws_iam_access_key"}
	azureGrantTypes   = []string{"azurerm_user_assigned_identity", "azurerm_role_definition", "azuread_group"}
	azureAppTypes     = []string{"azuread_application", "azuread_service_principal", "azuread_application_password", "azuread_service_principal_password", "azuread_application_certificate"}
	googleGrantTypes  = []string{"google_service_account", "google_project_iam_custom_role", "google_organization_iam_custom_role", "google_iam_workload_identity_pool"}
	identityTypes     = slices.Concat(awsRoleTypes, []string{"aws_iam_user", "aws_iam_group", "aws_iam_instance_profile", "aws_iam_openid_connect_provider", "aws_iam_saml_provider", "azuread_application", "azuread_service_principal"}, azureGrantTypes, googleGrantTypes)
	awsSecretTypes    = []string{"aws_secretsmanager_secret", "aws_ssm_parameter"}
	azureSecretTypes  = []string{"azurerm_key_vault", "azurerm_key_vault_secret"}
	googleSecretTypes = []string{"google_secret_manager_secret", "google_secret_manager_regional_secret"}
	secretTypes       = slices.Concat(awsSecretTypes, azureSecretTypes, googleSecretTypes)
	keyTypes          = []string{"aws_kms_key", "aws_kms_replica_key", "azurerm_key_vault_key", "google_kms_crypto_key"}
	accessKeyTypes    = []string{"aws_iam_access_key", "google_service_account_key", "azuread_application_password", "azuread_service_principal_password", "azuread_application_certificate"}
	awsCertTypes      = []string{"aws_acm_certificate"}
	azureCertTypes    = []string{"azurerm_key_vault_certificate", "azurerm_app_service_certificate", "azurerm_app_service_managed_certificate"}
	googleSSLTypes    = []string{"google_compute_managed_ssl_certificate", "google_compute_ssl_certificate"}
	googleCMTypes     = []string{"google_certificate_manager_certificate"}
	certTypes         = slices.Concat(awsCertTypes, []string{"aws_iam_server_certificate", "aws_acmpca_certificate_authority"}, azureCertTypes, googleSSLTypes, googleCMTypes)
)

var (
	identityCommands = []command{
		{awsRoleTypes, runbook.AWSRoles}, {awsRoleTypes, runbook.AWSRoleLastUsed},
		{azureGrantTypes, runbook.AzureRoleGrants}, {googleGrantTypes, runbook.GoogleRoleGrants},
	}
	secretCommands = []command{
		{awsSecretTypes, runbook.AWSSecrets}, {azureSecretTypes, runbook.AzureSecrets}, {googleSecretTypes, runbook.GoogleSecrets},
	}
	accessKeyCommands = []command{
		{awsUserTypes, runbook.AWSAccessKeys}, {azureAppTypes, runbook.AzureAppSecrets},
		{[]string{"google_service_account_key"}, runbook.GoogleSAKeys},
	}
	certCommands = []command{
		{awsCertTypes, runbook.AWSCertificates}, {azureCertTypes, runbook.AzureCertificates},
		{googleSSLTypes, runbook.GoogleSSLCerts}, {googleCMTypes, runbook.GoogleCMCerts},
	}
)

func (h *handbook) access() string {
	var b strings.Builder
	section := func(heading, intro string, types []string, commands []command, procedures ...string) {
		rs := h.ofTypes(types...)
		if len(rs) == 0 {
			return
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", heading, intro)
		h.resourceTable(&b, rs, procedures...)
		shellBlock(&b, commandsFor(h.rs, commands))
	}
	section("Roles and service identities",
		"Who the software and the pipelines act as. Nothing rotates a role: review what it may do and whether it is still used.",
		identityTypes, identityCommands)
	section("Secret stores", "The commands list what each store holds, never a value.",
		secretTypes, secretCommands, runbook.SecretRotate)
	section("Encryption keys", "A key with no procedure is listed with a dash.",
		keyTypes, nil, runbook.KeyRotate)
	section("Long-lived credentials",
		"Keys and client secrets that do not expire on their own. No procedure covers them: create the new one, move what uses it, then delete the old one.",
		accessKeyTypes, accessKeyCommands)
	section("Certificates", "The commands show what expires and when.",
		certTypes, certCommands, runbook.CertRenew)
	if b.Len() == 0 {
		return ""
	}
	return withValues(fmt.Sprintf("# Access: %s\n\nThe identities, secret stores, keys and certificates the code of %s declares, each with what refers to it in the code. What was made by hand is not here.\n\n%s",
		md.Code(h.env.Name), md.Code(h.env.Name), b.String()))
}
