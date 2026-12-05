// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package controls

// The control table. Every id below was checked against the text of the source
// named for its framework; none is invented. Titles are the official wording,
// shortened only by quoting a part of a provision; a bracket after an article
// title says which paragraph the id points at.
//
// NIS2, Directive (EU) 2022/2555, Article 21 "Cybersecurity risk-management
// measures", paragraph 2 points (a) to (j):
//
//	https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32022L2555
//
// DORA, Regulation (EU) 2022/2554, Articles 7 "ICT systems, protocols and
// tools", 9 "Protection and prevention", 11 "Response and recovery" and 12
// "Backup policies and procedures, restoration and recovery procedures and
// methods":
//
//	https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32022R2554
//
// CRA, Regulation (EU) 2024/2847, Annex I "Essential cybersecurity
// requirements", Part I (properties of products with digital elements) and
// Part II (vulnerability handling). The Regulation binds manufacturers of
// products with digital elements, so these rows matter when the estate hosts
// such a product, not for the estate as infrastructure:
//
//	https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32024R2847
//
// ISO/IEC 27001:2022, Annex A. The standard is sold by ISO and its site refuses
// automated readers, so the control numbers and titles (those of ISO/IEC
// 27002:2022) were checked against four independent public listings of Annex A
// that agree with each other (hicomply.com, dataguard.com, scrut.io and
// secureframe.com annex A pages); check them against the purchased text before
// quoting them in an audit:
//
//	https://www.iso.org/standard/27001

// Framework names, as they appear in Control.Framework.
const (
	NIS2     = "NIS2"
	DORA     = "DORA"
	CRA      = "CRA"
	ISO27001 = "ISO27001"
)

// frameworks lists the frameworks in the order the document shows them.
var frameworks = []framework{
	{NIS2, "NIS2 Directive (EU) 2022/2555, Article 21(2)", ""},
	{DORA, "DORA Regulation (EU) 2022/2554", ""},
	{CRA, "Cyber Resilience Act, Regulation (EU) 2024/2847, Annex I",
		"The Regulation binds manufacturers of products with digital elements: these rows apply where this environment hosts such a product."},
	{ISO27001, "ISO/IEC 27001:2022, Annex A", ""},
}

type framework struct {
	name  string
	title string
	note  string // shown under the heading, if any
}

// Procedure ids, shared with the runbook package.
const (
	dbRestore      = "db-restore"
	storageRestore = "storage-restore"
	secretRotate   = "secret-rotate"
	keyRotate      = "key-rotate"
	certRenew      = "cert-renew"
	serviceScale   = "service-scale"
	regionFailover = "region-failover"
	findingRespond = "finding-respond"
)

// procedureIDs are the valid ids, in the order of the architecture table.
var procedureIDs = []string{
	dbRestore, storageRestore, secretRotate, keyRotate,
	certRenew, serviceScale, regionFailover, findingRespond,
}

type entry struct {
	Control
	procedures []string
}

func e(framework, id, title string, procedures ...string) entry {
	return entry{Control{Framework: framework, ID: id, Title: title}, procedures}
}

// table is sorted by framework (as in frameworks), then by id in natural order;
// a test keeps it that way.
var table = []entry{
	// NIS2 Article 21(2).
	e(NIS2, "Art. 21(2)(c)", "Business continuity, such as backup management and disaster recovery, and crisis management",
		dbRestore, storageRestore, serviceScale, regionFailover),
	e(NIS2, "Art. 21(2)(e)", "Security in network and information systems acquisition, development and maintenance, including vulnerability handling and disclosure",
		findingRespond),
	e(NIS2, "Art. 21(2)(f)", "Policies and procedures to assess the effectiveness of cybersecurity risk-management measures",
		findingRespond),
	e(NIS2, "Art. 21(2)(h)", "Policies and procedures regarding the use of cryptography and, where appropriate, encryption",
		keyRotate, certRenew),
	e(NIS2, "Art. 21(2)(i)", "Human resources security, access control policies and asset management",
		secretRotate),

	// DORA.
	e(DORA, "Art. 7(c)", "ICT systems, protocols and tools (sufficient capacity to deal with peak volumes)",
		serviceScale),
	e(DORA, "Art. 9(1)", "Protection and prevention (continuously monitor and control the security and functioning of ICT systems)",
		findingRespond),
	e(DORA, "Art. 9(3)(a)", "Protection and prevention (ensure the security of the means of transfer of data)",
		certRenew),
	e(DORA, "Art. 9(4)(c)", "Protection and prevention (limit access to information assets and ICT assets to what is required)",
		secretRotate),
	e(DORA, "Art. 9(4)(d)", "Protection and prevention (strong authentication mechanisms and protection of cryptographic keys)",
		secretRotate, keyRotate, certRenew),
	e(DORA, "Art. 9(4)(e)", "Protection and prevention (ICT change management)",
		findingRespond),
	e(DORA, "Art. 11", "Response and recovery",
		dbRestore, storageRestore, regionFailover),
	e(DORA, "Art. 12", "Backup policies and procedures, restoration and recovery procedures and methods",
		dbRestore, storageRestore),
	e(DORA, "Art. 12(4)", "Backup policies and procedures, restoration and recovery procedures and methods (redundant ICT capacities)",
		regionFailover),

	// CRA Annex I.
	e(CRA, "Annex I, Part I, (2)(d)", "Protection from unauthorised access by appropriate control mechanisms",
		secretRotate),
	e(CRA, "Annex I, Part I, (2)(e)", "Protect the confidentiality of stored, transmitted or otherwise processed data, such as by encrypting",
		keyRotate, certRenew),
	e(CRA, "Annex I, Part I, (2)(f)", "Protect the integrity of stored, transmitted or otherwise processed data",
		storageRestore),
	e(CRA, "Annex I, Part I, (2)(h)", "Protect the availability of essential and basic functions, also after an incident",
		dbRestore, serviceScale, regionFailover),
	e(CRA, "Annex I, Part II, (2)", "Address and remediate vulnerabilities without delay",
		findingRespond),
	e(CRA, "Annex I, Part II, (3)", "Apply effective and regular tests and reviews of the security of the product",
		findingRespond),

	// ISO/IEC 27001:2022 Annex A.
	e(ISO27001, "A.5.17", "Authentication information",
		secretRotate),
	e(ISO27001, "A.5.30", "ICT readiness for business continuity",
		dbRestore, storageRestore, regionFailover),
	e(ISO27001, "A.8.6", "Capacity management",
		serviceScale),
	e(ISO27001, "A.8.8", "Management of technical vulnerabilities",
		findingRespond),
	e(ISO27001, "A.8.9", "Configuration management",
		findingRespond),
	e(ISO27001, "A.8.13", "Information backup",
		dbRestore, storageRestore),
	e(ISO27001, "A.8.14", "Redundancy of information processing facilities",
		regionFailover),
	e(ISO27001, "A.8.24", "Use of cryptography",
		keyRotate, certRenew),
}

// resourceTypes lists the Terraform resource types each procedure applies to.
// region-failover is not here: it applies to a type present in two or more
// regions, and finding-respond applies to the whole environment.
var resourceTypes = map[string][]string{
	dbRestore: {
		"aws_db_instance", "aws_rds_cluster",
		"azurerm_mssql_database", "azurerm_postgresql_flexible_server", "azurerm_mysql_flexible_server",
		"google_sql_database_instance",
	},
	storageRestore: {"aws_s3_bucket", "azurerm_storage_account", "google_storage_bucket"},
	secretRotate:   {"aws_secretsmanager_secret", "azurerm_key_vault_secret", "google_secret_manager_secret"},
	keyRotate:      {"aws_kms_key", "azurerm_key_vault_key", "google_kms_crypto_key"},
	certRenew: {
		"aws_acm_certificate", "azurerm_app_service_certificate",
		"azurerm_app_service_managed_certificate", "google_certificate_manager_certificate",
	},
	serviceScale: {
		"aws_autoscaling_group", "aws_ecs_service",
		"azurerm_kubernetes_cluster", "azurerm_service_plan", "azurerm_linux_web_app", "azurerm_windows_web_app",
		"google_container_cluster", "google_cloud_run_v2_service", "google_cloud_run_service",
	},
}
