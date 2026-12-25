// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

// permissions are what the identity running each command needs: IAM actions on
// AWS, role actions on Azure, IAM permissions on Google Cloud. Every template
// in CommandTemplates that a procedure uses has an entry (a test holds that), so the list printed on a
// procedure is complete for its commands. Terraform's needs depend on the
// backend and the providers, so they are said in words.
var permissions = map[string][]string{
	tfPlanTarget:   {tfStateRead, tfRead},
	tfPlanExitcode: {tfStateRead, tfRead},
	tfPlanReplace:  {tfStateRead, tfRead},
	tfApplyReplace: {tfStateWrite, tfRead, tfApply},
	tfStateShow:    {tfStateRead},
	tfStateRm:      {tfStateWrite},
	tfImport:       {tfStateWrite, tfRead},

	awsRDSDescribe:           {"rds:DescribeDBInstances"},
	awsRDSSnapshot:           {"rds:CreateDBSnapshot", rdsTag},
	awsRDSListSnapshots:      {"rds:DescribeDBSnapshots"},
	awsRDSRestorePITR:        {"rds:RestoreDBInstanceToPointInTime", rdsTag},
	awsRDSRestoreSnapshot:    {"rds:RestoreDBInstanceFromDBSnapshot", rdsTag},
	awsRDSWaitInstance:       {"rds:DescribeDBInstances"},
	awsRDSEndpoint:           {"rds:DescribeDBInstances"},
	awsAuroraDescribe:        {"rds:DescribeDBClusters"},
	awsAuroraSnapshot:        {"rds:CreateDBClusterSnapshot", rdsTag},
	awsAuroraListSnapshots:   {"rds:DescribeDBClusterSnapshots"},
	awsAuroraRestorePITR:     {"rds:RestoreDBClusterToPointInTime", rdsRole},
	awsAuroraRestoreSnapshot: {"rds:RestoreDBClusterFromSnapshot", rdsRole},
	awsAuroraWaitCluster:     {"rds:DescribeDBClusters"},
	awsAuroraCreateInstance:  {"rds:CreateDBInstance", rdsTag},
	awsAuroraEndpoint:        {"rds:DescribeDBClusters"},
	azSQLEarliest:            {"Microsoft.Sql/servers/databases/read"},
	azSQLRestore:             {"Microsoft.Sql/servers/read", "Microsoft.Sql/servers/databases/read", "Microsoft.Sql/servers/databases/write"},
	azSQLStatus:              {"Microsoft.Sql/servers/databases/read"},
	azPGBackup:               {"Microsoft.DBforPostgreSQL/flexibleServers/read"},
	azPGRestore:              {"Microsoft.DBforPostgreSQL/flexibleServers/read", "Microsoft.DBforPostgreSQL/flexibleServers/write", "Microsoft.DBforPostgreSQL/checkNameAvailability/action"},
	azPGStatus:               {"Microsoft.DBforPostgreSQL/flexibleServers/read"},
	azMySQLBackup:            {"Microsoft.DBforMySQL/flexibleServers/read"},
	azMySQLRestore:           {"Microsoft.DBforMySQL/flexibleServers/read", "Microsoft.DBforMySQL/flexibleServers/write", "Microsoft.DBforMySQL/locations/capabilities/read", "Microsoft.DBforMySQL/locations/checkNameAvailability/action"},
	azMySQLStatus:            {"Microsoft.DBforMySQL/flexibleServers/read"},
	gcSQLDescribe:            {"cloudsql.instances.get"},
	gcSQLBackups:             {"cloudsql.backupRuns.list"},
	gcSQLClone:               {"cloudsql.instances.clone", "cloudsql.instances.create"},
	gcSQLRestore:             {"cloudsql.backupRuns.get", "cloudsql.instances.restoreBackup"},
	gcSQLStatus:              {"cloudsql.instances.get"},
	gcSQLScratch:             {"cloudsql.instances.get"},

	awsS3Versioning: {"s3:GetBucketVersioning"},
	awsS3Versions:   {"s3:ListBucketVersions"},
	awsS3Markers:    {"s3:ListBucketVersions"},
	awsS3Undelete:   {"s3:DeleteObjectVersion"},
	awsS3CopyBack:   {"s3:GetObjectVersion", "s3:PutObject"},
	awsS3Head:       {"s3:GetObject"},
	azBlobProps:     {"Microsoft.Storage/storageAccounts/blobServices/read"},
	azBlobList:      {azBlobRead},
	azBlobUndelete:  {"Microsoft.Storage/storageAccounts/blobServices/containers/write"},
	azBlobCopyBack:  {azBlobRead, azBlobWrite},
	azBlobShow:      {azBlobRead},
	gcsDescribe:     {"storage.buckets.get"},
	gcsVersions:     {"storage.objects.list"},
	gcsDeleted:      {"storage.objects.list"},
	gcsRestore:      {"storage.objects.create", "storage.objects.delete", "storage.objects.restore"},
	gcsCopyBack:     {"storage.objects.create", "storage.objects.delete", "storage.objects.get", "storage.objects.list"},
	gcsObjectLs:     {"storage.objects.get"},

	awsSecretDescribe: {"secretsmanager:DescribeSecret"},
	awsSecretRotate:   {"secretsmanager:RotateSecret", "lambda:InvokeFunction (on the rotation function)"},
	awsSecretPut:      {"secretsmanager:PutSecretValue"},
	awsSecretVersions: {"secretsmanager:ListSecretVersionIds"},
	awsSecretRevert:   {"secretsmanager:UpdateSecretVersionStage"},
	azKVVersions:      {"Microsoft.KeyVault/vaults/secrets/readMetadata/action"},
	azKVSet:           {azSecretSet},
	azKVDownload:      {"Microsoft.KeyVault/vaults/secrets/getSecret/action"},
	azKVRevert:        {azSecretSet},
	gcSecretVersions:  {"secretmanager.versions.list"},
	gcSecretAdd:       {"secretmanager.versions.add"},
	gcSecretAccess:    {"secretmanager.versions.access"},
	gcSecretRevert:    {"secretmanager.versions.add"},
	gcSecretDisable:   {"secretmanager.versions.disable"},

	awsKMSStatus:    {"kms:GetKeyRotationStatus"},
	awsKMSEnable:    {"kms:EnableKeyRotation"},
	awsKMSRotate:    {"kms:RotateKeyOnDemand"},
	awsKMSRotations: {"kms:ListKeyRotations"},
	awsKMSDisable:   {"kms:DisableKeyRotation"},
	azKeyPolicy:     {"Microsoft.KeyVault/vaults/keyrotationpolicies/read"},
	azKeyVersions:   {"Microsoft.KeyVault/vaults/keys/versions/read"},
	azKeyRotate:     {"Microsoft.KeyVault/vaults/keys/rotate/action"},
	gcKeyDescribe:   {"cloudkms.cryptoKeys.get"},
	gcKeyVersions:   {"cloudkms.cryptoKeyVersions.list"},
	gcKeyRotate:     {"cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeys.update"},
	gcKeyRevert:     {"cloudkms.cryptoKeys.update"},

	awsACMDescribe:    {"acm:DescribeCertificate"},
	awsACMRenew:       {"acm:RenewCertificate"},
	azCertList:        {"Microsoft.Web/certificates/read"},
	azCertImport:      {"Microsoft.Web/certificates/write", "Microsoft.Web/sites/read", "Microsoft.KeyVault/vaults/read"},
	azCertBind:        {"Microsoft.Web/certificates/read", "Microsoft.Web/sites/read", "Microsoft.Web/sites/write", "Microsoft.Web/sites/config/read", "Microsoft.Web/sites/publishxml/action", "Microsoft.Web/sites/hostNameBindings/read (for a certificate with a wildcard or several names)"},
	gcCertDescribe:    {"certificatemanager.certs.get"},
	gcCertAuthz:       {"certificatemanager.dnsauthorizations.get"},
	gcSSLCertDescribe: {"compute.sslCertificates.get"},

	awsASGDescribe:   {"autoscaling:DescribeAutoScalingGroups"},
	awsASGBounds:     {"autoscaling:UpdateAutoScalingGroup"},
	awsASGDesired:    {"autoscaling:SetDesiredCapacity"},
	awsECSDescribe:   {"ecs:DescribeServices"},
	awsECSUpdate:     {"ecs:UpdateService"},
	awsECSWait:       {"ecs:DescribeServices"},
	awsAppASDescribe: {"application-autoscaling:DescribeScalableTargets"},
	awsAppASRegister: {"application-autoscaling:RegisterScalableTarget"},
	azAKSShow:        {"Microsoft.ContainerService/managedClusters/agentPools/read"},
	azAKSScale:       {"Microsoft.ContainerService/managedClusters/agentPools/read", "Microsoft.ContainerService/managedClusters/agentPools/write"},
	azAKSBounds:      {"Microsoft.ContainerService/managedClusters/agentPools/read", "Microsoft.ContainerService/managedClusters/agentPools/write"},
	azPlanShow:       {"Microsoft.Web/serverfarms/read"},
	azPlanScale:      {"Microsoft.Web/serverfarms/read", "Microsoft.Web/serverfarms/write"},
	gcGKEDescribe:    {"container.clusters.get"},
	gcGKEResize:      {"container.clusters.get", "container.clusters.update", "container.operations.get"},
	gcGKEBounds:      {"container.clusters.update", "container.operations.get"},
	gcRunDescribe:    {"run.services.get"},
	gcRunUpdate:      {"run.services.get", "run.services.update", "iam.serviceAccounts.actAs"},

	awsRDSPromote:     {"rds:PromoteReadReplica", rdsTag},
	awsAuroraPromote:  {"rds:PromoteReadReplicaDBCluster"},
	awsRDSPromoted:    {"rds:DescribeDBInstances"},
	awsAuroraPromoted: {"rds:DescribeDBClusters"},
	awsDNSList:        {"route53:ListResourceRecordSets"},
	awsDNSChange:      {"route53:ChangeResourceRecordSets"},
	awsDNSChangeState: {"route53:GetChange"},
	awsDNSAnswer:      {"route53:TestDNSAnswer"},
	azTMShow:          {"Microsoft.Network/trafficManagerProfiles/read"},
	azTMDisable:       {azTMRead, azTMWrite},
	azTMEnable:        {azTMRead, azTMWrite},
	gcDNSList:         {"dns.resourceRecordSets.list"},
	gcDNSUpdate:       {"dns.changes.create", "dns.resourceRecordSets.update"},

	azSQLLinks:      {"Microsoft.Sql/servers/databases/replicationLinks/read"},
	azSQLPromote:    {"Microsoft.Sql/servers/databases/replicationLinks/read", "Microsoft.Sql/servers/databases/replicationLinks/forceFailoverAllowDataLoss/action"},
	azSQLFailBack:   {"Microsoft.Sql/servers/databases/replicationLinks/read", "Microsoft.Sql/servers/databases/replicationLinks/failover/action"},
	azGroupRole:     {"Microsoft.Sql/servers/failoverGroups/read"},
	azGroupPromote:  {"Microsoft.Sql/servers/failoverGroups/read", "Microsoft.Sql/servers/failoverGroups/forceFailoverAllowDataLoss/action"},
	azGroupFailBack: {"Microsoft.Sql/servers/failoverGroups/read", "Microsoft.Sql/servers/failoverGroups/failover/action"},
	azPGPromote:     {"Microsoft.DBforPostgreSQL/flexibleServers/read", "Microsoft.DBforPostgreSQL/flexibleServers/write"},
	azPGPromoted:    {"Microsoft.DBforPostgreSQL/flexibleServers/read"},
	azMySQLPromote:  {"Microsoft.DBforMySQL/flexibleServers/read", "Microsoft.DBforMySQL/flexibleServers/write"},
	azMySQLPromoted: {"Microsoft.DBforMySQL/flexibleServers/read"},
	gcSQLPromote:    {"cloudsql.instances.promoteReplica"},
	gcSQLPromoted:   {"cloudsql.instances.get"},
	gcAlloyPromote:  {"alloydb.clusters.promote"},
	gcAlloyPromoted: {"alloydb.clusters.get"},
}

const (
	tfStateRead  = "read the state"
	tfStateWrite = "read and write the state"
	tfRead       = "read the root module's resources through its providers"
	tfApply      = "create, change and delete the resource being replaced, and what its change updates"
	azBlobRead   = "Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read"
	azBlobWrite  = "Microsoft.Storage/storageAccounts/blobServices/containers/blobs/write"
	azSecretSet  = "Microsoft.KeyVault/vaults/secrets/setSecret/action"
	azTMRead     = "Microsoft.Network/trafficManagerProfiles/externalEndpoints/read (or azureEndpoints or nestedEndpoints, as the endpoint is)"
	rdsTag       = "rds:AddTagsToResource"
	rdsRole      = "rds:AddRoleToDBCluster"
	azTMWrite    = "Microsoft.Network/trafficManagerProfiles/externalEndpoints/write (or azureEndpoints or nestedEndpoints, as the endpoint is)"
)
