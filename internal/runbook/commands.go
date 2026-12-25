// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"regexp"
	"strings"
	"sync"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// Command templates. A template is one shell line. It has two kinds of hole:
//
//   - {address}, {instance}, {root}, {region} and {account} are filled from the
//     resource the step is about, so a rendered command names this estate's
//     resources. {instance} is the address of one instance: for a resource
//     declared with count or for_each, directly or through its module call, it
//     ends each such segment in [<INSTANCE_KEY>], because state rm, import and
//     state show on the bare address act on every instance (or none).
//   - <UPPER_SNAKE> placeholders stay in the output. They stand for values the
//     model does not carry (cloud identifiers, timestamps, file names) and are
//     explained in the "Values to fill in" table, see Placeholders.
//
// Every command a runbook emits comes from CommandTemplates, and package verify
// accepts a command in a document only if MatchCommand does.
const (
	// Terraform. -chdir is the resource's root module directory.
	tfPlanTarget   = `terraform -chdir={root} plan -target={address}`
	tfPlanReplace  = `terraform -chdir={root} plan -replace={address}`
	tfApplyReplace = `terraform -chdir={root} apply -replace={address}`
	tfPlanExitcode = `terraform -chdir={root} plan -detailed-exitcode`
	tfStateShow    = `terraform -chdir={root} state show {instance}`
	tfStateRm      = `terraform -chdir={root} state rm {instance}`
	tfImport       = `terraform -chdir={root} import {instance} <IMPORT_ID>`

	// AWS RDS and Aurora.
	awsRDSDescribe        = `aws rds describe-db-instances --region {region} --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text`
	awsRDSSnapshot        = `aws rds create-db-snapshot --region {region} --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>`
	awsRDSListSnapshots   = `aws rds describe-db-snapshots --region {region} --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table`
	awsRDSRestorePITR     = `aws rds restore-db-instance-to-point-in-time --region {region} --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>`
	awsRDSRestoreSnapshot = `aws rds restore-db-instance-from-db-snapshot --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>`
	awsRDSWaitInstance    = `aws rds wait db-instance-available --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID>`
	awsRDSEndpoint        = `aws rds describe-db-instances --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text`

	awsAuroraDescribe        = `aws rds describe-db-clusters --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime]" --output text`
	awsAuroraSnapshot        = `aws rds create-db-cluster-snapshot --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>`
	awsAuroraListSnapshots   = `aws rds describe-db-cluster-snapshots --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusterSnapshots[].[DBClusterSnapshotIdentifier,SnapshotCreateTime,Status]" --output table`
	awsAuroraRestorePITR     = `aws rds restore-db-cluster-to-point-in-time --region {region} --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>`
	awsAuroraRestoreSnapshot = `aws rds restore-db-cluster-from-snapshot --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine <ENGINE> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>`
	awsAuroraWaitCluster     = `aws rds wait db-cluster-available --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID>`
	awsAuroraCreateInstance  = `aws rds create-db-instance --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine <ENGINE>`
	awsAuroraEndpoint        = `aws rds describe-db-clusters --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].Endpoint" --output text`

	// Azure SQL, PostgreSQL and MySQL.
	azSQLEarliest  = `az sql db show --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --query earliestRestoreDate --output tsv`
	azSQLRestore   = `az sql db restore --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>`
	azSQLStatus    = `az sql db show --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv`
	azPGBackup     = `az postgres flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml`
	azPGRestore    = `az postgres flexible-server restore --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>`
	azPGStatus     = `az postgres flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml`
	azMySQLBackup  = `az mysql flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml`
	azMySQLRestore = `az mysql flexible-server restore --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>`
	azMySQLStatus  = `az mysql flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml`

	// Google Cloud SQL.
	gcSQLDescribe = `gcloud sql instances describe <INSTANCE_NAME> --project {account} --format="yaml(state,settings.backupConfiguration)"`
	gcSQLBackups  = `gcloud sql backups list --instance <INSTANCE_NAME> --project {account}`
	gcSQLClone    = `gcloud sql instances clone <INSTANCE_NAME> <CLONE_INSTANCE_NAME> --point-in-time <RESTORE_TIME_UTC> --project {account}`
	gcSQLRestore  = `gcloud sql backups restore <BACKUP_ID> --restore-instance <SCRATCH_INSTANCE_NAME> --backup-instance <INSTANCE_NAME> --project {account}`
	gcSQLStatus   = `gcloud sql instances describe <CLONE_INSTANCE_NAME> --project {account} --format="value(state,connectionName)"`
	gcSQLScratch  = `gcloud sql instances describe <SCRATCH_INSTANCE_NAME> --project {account} --format="value(state,connectionName)"`

	// Object storage.
	awsS3Versioning = `aws s3api get-bucket-versioning --region {region} --bucket <BUCKET_NAME>`
	awsS3Versions   = `aws s3api list-object-versions --region {region} --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX>`
	awsS3Markers    = `aws s3api list-object-versions --region {region} --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX> --query "DeleteMarkers[].[Key,VersionId,IsLatest,LastModified]" --output table`
	awsS3Undelete   = `aws s3api delete-object --region {region} --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <DELETE_MARKER_VERSION_ID>`
	awsS3CopyBack   = `aws s3api copy-object --region {region} --bucket <BUCKET_NAME> --key <OBJECT_KEY> --copy-source '<BUCKET_NAME>/<OBJECT_KEY>?versionId=<VERSION_ID>'`
	awsS3Head       = `aws s3api head-object --region {region} --bucket <BUCKET_NAME> --key <OBJECT_KEY>`

	azBlobProps    = `az storage account blob-service-properties show --subscription {account} --resource-group <RESOURCE_GROUP> --account-name <STORAGE_ACCOUNT_NAME> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy,pointInTime:restorePolicy}"`
	azBlobList     = `az storage blob list --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --prefix <BLOB_NAME_PREFIX> --include dsv --auth-mode login --output table`
	azBlobUndelete = `az storage blob undelete --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login`
	azBlobCopyBack = `az storage blob copy start --account-name <STORAGE_ACCOUNT_NAME> --destination-container <CONTAINER_NAME> --destination-blob <BLOB_NAME> --source-uri <BLOB_VERSION_URI> --auth-mode login`
	azBlobShow     = `az storage blob show --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login --query "{size:properties.contentLength,modified:properties.lastModified}"`

	gcsDescribe = `gcloud storage buckets describe gs://<BUCKET_NAME> --project {account}`
	gcsVersions = `gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>`
	gcsDeleted  = `gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>`
	gcsRestore  = `gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>`
	gcsCopyBack = `gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>`
	gcsObjectLs = `gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>`

	// Secrets.
	awsSecretDescribe = `aws secretsmanager describe-secret --region {region} --secret-id <SECRET_ID> --query "{rotation:RotationEnabled,lastRotated:LastRotatedDate,versions:VersionIdsToStages}"`
	awsSecretRotate   = `aws secretsmanager rotate-secret --region {region} --secret-id <SECRET_ID>`
	awsSecretPut      = `aws secretsmanager put-secret-value --region {region} --secret-id <SECRET_ID> --secret-string file://<NEW_SECRET_FILE>`
	awsSecretVersions = `aws secretsmanager list-secret-version-ids --region {region} --secret-id <SECRET_ID>`
	awsSecretRevert   = `aws secretsmanager update-secret-version-stage --region {region} --secret-id <SECRET_ID> --version-stage AWSCURRENT --move-to-version-id <PREVIOUS_VERSION_ID> --remove-from-version-id <CURRENT_VERSION_ID>`

	azKVVersions = `az keyvault secret list-versions --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --query "[].{id:id,enabled:attributes.enabled,created:attributes.created}" --output table`
	azKVSet      = `az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <NEW_SECRET_FILE> --query id --output tsv`
	azKVDownload = `az keyvault secret download --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --version <PREVIOUS_VERSION_ID> --file <PREVIOUS_SECRET_FILE>`
	azKVRevert   = `az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <PREVIOUS_SECRET_FILE> --query id --output tsv`

	gcSecretVersions = `gcloud secrets versions list <SECRET_ID> --project {account}`
	gcSecretAdd      = `gcloud secrets versions add <SECRET_ID> --data-file <NEW_SECRET_FILE> --project {account}`
	gcSecretAccess   = `gcloud secrets versions access <PREVIOUS_VERSION_ID> --secret <SECRET_ID> --out-file <PREVIOUS_SECRET_FILE> --project {account}`
	gcSecretRevert   = `gcloud secrets versions add <SECRET_ID> --data-file <PREVIOUS_SECRET_FILE> --project {account}`
	gcSecretDisable  = `gcloud secrets versions disable <BAD_VERSION_ID> --secret <SECRET_ID> --project {account}`

	// Keys.
	awsKMSStatus    = `aws kms get-key-rotation-status --region {region} --key-id <KMS_KEY_ID>`
	awsKMSEnable    = `aws kms enable-key-rotation --region {region} --key-id <KMS_KEY_ID>`
	awsKMSRotate    = `aws kms rotate-key-on-demand --region {region} --key-id <KMS_KEY_ID>`
	awsKMSRotations = `aws kms list-key-rotations --region {region} --key-id <KMS_KEY_ID>`
	awsKMSDisable   = `aws kms disable-key-rotation --region {region} --key-id <KMS_KEY_ID>`

	azKeyPolicy   = `az keyvault key rotation-policy show --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>`
	azKeyVersions = `az keyvault key list-versions --vault-name <KEY_VAULT_NAME> --name <KEY_NAME> --query "[].{kid:kid,enabled:attributes.enabled,created:attributes.created}" --output table`
	azKeyRotate   = `az keyvault key rotate --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>`

	gcKeyDescribe = `gcloud kms keys describe <KEY_NAME> --keyring <KEY_RING> --location {region} --project {account} --format="yaml(primary,rotationPeriod,nextRotationTime)"`
	gcKeyVersions = `gcloud kms keys versions list --key <KEY_NAME> --keyring <KEY_RING> --location {region} --project {account}`
	gcKeyRotate   = `gcloud kms keys versions create --key <KEY_NAME> --keyring <KEY_RING> --location {region} --project {account} --primary`
	gcKeyRevert   = `gcloud kms keys update <KEY_NAME> --keyring <KEY_RING> --location {region} --project {account} --primary-version <PREVIOUS_VERSION_ID>`

	// Certificates.
	awsACMDescribe = `aws acm describe-certificate --region {region} --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"`
	awsACMRenew    = `aws acm renew-certificate --region {region} --certificate-arn <CERTIFICATE_ARN>`

	azCertList   = `az webapp config ssl list --subscription {account} --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table`
	azCertImport = `az webapp config ssl import --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --key-vault <KEY_VAULT_NAME> --key-vault-certificate-name <KEY_VAULT_CERTIFICATE_NAME>`
	azCertBind   = `az webapp config ssl bind --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --certificate-thumbprint <THUMBPRINT> --ssl-type SNI`

	gcCertDescribe    = `gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location {region} --project {account}`
	gcCertAuthz       = `gcloud certificate-manager dns-authorizations describe <DNS_AUTHORIZATION_NAME> --location {region} --project {account}`
	gcSSLCertDescribe = `gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project {account} --format="yaml(managed,expireTime)"`

	// Scaling.
	awsASGDescribe   = `aws autoscaling describe-auto-scaling-groups --region {region} --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].[MinSize,DesiredCapacity,MaxSize]" --output text`
	awsASGBounds     = `aws autoscaling update-auto-scaling-group --region {region} --auto-scaling-group-name <ASG_NAME> --min-size <MIN_SIZE> --max-size <MAX_SIZE>`
	awsASGDesired    = `aws autoscaling set-desired-capacity --region {region} --auto-scaling-group-name <ASG_NAME> --desired-capacity <DESIRED_CAPACITY>`
	awsECSDescribe   = `aws ecs describe-services --region {region} --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text`
	awsECSUpdate     = `aws ecs update-service --region {region} --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --desired-count <DESIRED_COUNT>`
	awsECSWait       = `aws ecs wait services-stable --region {region} --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>`
	awsAppASDescribe = `aws application-autoscaling describe-scalable-targets --region {region} --service-namespace ecs --resource-ids service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --query "ScalableTargets[0].[MinCapacity,MaxCapacity]" --output text`
	awsAppASRegister = `aws application-autoscaling register-scalable-target --region {region} --service-namespace ecs --scalable-dimension ecs:service:DesiredCount --resource-id service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --min-capacity <MIN_CAPACITY> --max-capacity <MAX_CAPACITY>`

	azAKSShow   = `az aks nodepool show --subscription {account} --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"`
	azAKSScale  = `az aks nodepool scale --subscription {account} --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>`
	azAKSBounds = `az aks nodepool update --subscription {account} --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>`
	azPlanShow  = `az appservice plan show --subscription {account} --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --query "{sku:sku.name,workers:sku.capacity}"`
	azPlanScale = `az appservice plan update --subscription {account} --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --number-of-workers <WORKER_COUNT>`

	gcGKEDescribe = `gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location {region} --project {account} --format="yaml(initialNodeCount,autoscaling)"`
	gcGKEResize   = `gcloud container clusters resize <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --num-nodes <NUM_NODES> --location {region} --project {account}`
	gcGKEBounds   = `gcloud container clusters update <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --enable-autoscaling --min-nodes <MIN_NODES> --max-nodes <MAX_NODES> --location {region} --project {account}`
	gcRunDescribe = `gcloud run services describe <SERVICE_NAME> --region {region} --project {account} --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"`
	gcRunUpdate   = `gcloud run services update <SERVICE_NAME> --region {region} --project {account} --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>`

	// Region failover.
	awsRDSPromote     = `aws rds promote-read-replica --region {region} --db-instance-identifier <DB_INSTANCE_ID>`
	awsAuroraPromote  = `aws rds promote-read-replica-db-cluster --region {region} --db-cluster-identifier <DB_CLUSTER_ID>`
	awsDNSList        = `aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --query "ResourceRecordSets[?Name=='<RECORD_FQDN>']"`
	awsDNSChange      = `aws route53 change-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --change-batch file://<CHANGE_BATCH_FILE>`
	awsDNSChangeState = `aws route53 wait resource-record-sets-changed --id <CHANGE_ID>`
	awsRDSPromoted    = `aws rds describe-db-instances --region {region} --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,ReadReplicaSourceDBInstanceIdentifier]" --output text`
	awsAuroraPromoted = `aws rds describe-db-clusters --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,ReplicationSourceIdentifier]" --output text`
	awsDNSAnswer      = `aws route53 test-dns-answer --hosted-zone-id <HOSTED_ZONE_ID> --record-name <RECORD_FQDN> --record-type <RECORD_TYPE>`

	azTMShow    = `az network traffic-manager profile show --subscription {account} --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table`
	azTMDisable = `az network traffic-manager endpoint update --subscription {account} --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Disabled`
	azTMEnable  = `az network traffic-manager endpoint update --subscription {account} --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Enabled`

	gcDNSList   = `gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project {account}`
	gcDNSUpdate = `gcloud dns record-sets update <RECORD_FQDN> --zone <MANAGED_ZONE> --type <RECORD_TYPE> --ttl <TTL_SECONDS> --rrdatas <STANDBY_ADDRESS> --project {account}`

	// Database promotion on failover. A fail-back line has no --allow-data-loss.
	azSQLLinks      = `az sql db replica list-links --subscription {account} --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --query "[].{role:role,partner:partnerServer,state:replicationState}" --output table`
	azSQLPromote    = `az sql db replica set-primary --subscription {account} --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --allow-data-loss`
	azSQLFailBack   = `az sql db replica set-primary --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME>`
	azGroupRole     = `az sql failover-group show --subscription {account} --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME> --query replicationRole --output tsv`
	azGroupPromote  = `az sql failover-group set-primary --subscription {account} --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME> --allow-data-loss`
	azGroupFailBack = `az sql failover-group set-primary --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME>`
	azPGPromote     = `az postgres flexible-server replica promote --subscription {account} --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --promote-mode standalone --promote-option forced`
	azPGPromoted    = `az postgres flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml`
	azMySQLPromote  = `az mysql flexible-server replica stop-replication --subscription {account} --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME>`
	azMySQLPromoted = `az mysql flexible-server show --subscription {account} --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml`
	gcSQLPromote    = `gcloud sql instances promote-replica <REPLICA_INSTANCE_NAME> --project {account}`
	gcSQLPromoted   = `gcloud sql instances describe <REPLICA_INSTANCE_NAME> --project {account} --format="value(state,instanceType,masterInstanceName)"`
	gcAlloyPromote  = `gcloud alloydb clusters promote <SECONDARY_CLUSTER_ID> --region {region} --project {account}`
	gcAlloyPromoted = `gcloud alloydb clusters describe <SECONDARY_CLUSTER_ID> --region {region} --project {account} --format="value(clusterType,state)"`
)

// CommandTemplates is every command line the runbooks can emit, as templates.
// Package verify checks the commands in a document against this list.
var CommandTemplates = []string{
	tfPlanTarget, tfPlanReplace, tfApplyReplace, tfPlanExitcode, tfStateShow, tfStateRm, tfImport,

	awsRDSDescribe, awsRDSSnapshot, awsRDSListSnapshots, awsRDSRestorePITR, awsRDSRestoreSnapshot, awsRDSWaitInstance, awsRDSEndpoint,
	awsAuroraDescribe, awsAuroraSnapshot, awsAuroraListSnapshots, awsAuroraRestorePITR, awsAuroraRestoreSnapshot,
	awsAuroraWaitCluster, awsAuroraCreateInstance, awsAuroraEndpoint,
	azSQLEarliest, azSQLRestore, azSQLStatus, azPGBackup, azPGRestore, azPGStatus, azMySQLBackup, azMySQLRestore, azMySQLStatus,
	gcSQLDescribe, gcSQLBackups, gcSQLClone, gcSQLRestore, gcSQLStatus, gcSQLScratch,

	awsS3Versioning, awsS3Versions, awsS3Markers, awsS3Undelete, awsS3CopyBack, awsS3Head,
	azBlobProps, azBlobList, azBlobUndelete, azBlobCopyBack, azBlobShow,
	gcsDescribe, gcsVersions, gcsDeleted, gcsRestore, gcsCopyBack, gcsObjectLs,

	awsSecretDescribe, awsSecretRotate, awsSecretPut, awsSecretVersions, awsSecretRevert,
	azKVVersions, azKVSet, azKVDownload, azKVRevert,
	gcSecretVersions, gcSecretAdd, gcSecretAccess, gcSecretRevert, gcSecretDisable,

	awsKMSStatus, awsKMSEnable, awsKMSRotate, awsKMSRotations, awsKMSDisable,
	azKeyPolicy, azKeyVersions, azKeyRotate,
	gcKeyDescribe, gcKeyVersions, gcKeyRotate, gcKeyRevert,

	awsACMDescribe, awsACMRenew,
	azCertList, azCertImport, azCertBind,
	gcCertDescribe, gcCertAuthz, gcSSLCertDescribe,

	awsASGDescribe, awsASGBounds, awsASGDesired, awsECSDescribe, awsECSUpdate, awsECSWait, awsAppASDescribe, awsAppASRegister,
	azAKSShow, azAKSScale, azAKSBounds, azPlanShow, azPlanScale,
	gcGKEDescribe, gcGKEResize, gcGKEBounds, gcRunDescribe, gcRunUpdate,

	awsRDSPromote, awsAuroraPromote, awsRDSPromoted, awsAuroraPromoted, awsDNSList, awsDNSChange, awsDNSChangeState, awsDNSAnswer,
	azTMShow, azTMDisable, azTMEnable,
	gcDNSList, gcDNSUpdate,

	azSQLLinks, azSQLPromote, azSQLFailBack, azGroupRole, azGroupPromote, azGroupFailBack,
	azPGPromote, azPGPromoted, azMySQLPromote, azMySQLPromoted,
	gcSQLPromote, gcSQLPromoted, gcAlloyPromote, gcAlloyPromoted,
}

// Placeholders explains every <PLACEHOLDER> a command template contains.
var Placeholders = map[string]string{ //nolint:gosec // G101: CLI placeholder descriptions, not credentials
	"<INSTANCE_KEY>":               "The index of the instance, inside the brackets: a number for count, such as 0, or a quoted key for for_each, such as \"eu\". The address is in single quotes, so the quotes of a key stay as written.",
	"<IMPORT_ID>":                  "The ID the provider's Import section documents for this resource type.",
	"<DB_INSTANCE_ID>":             "Identifier of the RDS instance, from the console or `aws rds describe-db-instances`.",
	"<DB_CLUSTER_ID>":              "Identifier of the database cluster.",
	"<RESTORED_DB_INSTANCE_ID>":    "Name for the restored instance. It must not exist yet.",
	"<RESTORED_DB_CLUSTER_ID>":     "Name for the restored cluster. It must not exist yet.",
	"<BEFORE_RESTORE_SNAPSHOT_ID>": "Name for the safety snapshot of the live database.",
	"<SNAPSHOT_ID>":                "Snapshot to restore from, taken from the snapshot list.",
	"<RESTORE_TIME_UTC>":           "UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window.",
	"<DB_SUBNET_GROUP>":            "DB subnet group of the live database. A restore otherwise uses the default group.",
	"<SECURITY_GROUP_IDS>":         "VPC security group IDs of the live database. A restore otherwise uses the default group.",
	"<DB_PARAMETER_GROUP>":         "DB parameter group of the live database. A restore otherwise uses the default group.",
	"<DB_CLUSTER_PARAMETER_GROUP>": "DB cluster parameter group of the live cluster. A restore otherwise uses the default group.",
	"<DB_INSTANCE_CLASS>":          "Instance class for the restored cluster's writer, the same as the live one.",
	"<ENGINE>":                     "Engine of the live cluster, such as aurora-postgresql, redis or valkey.",
	"<RESOURCE_GROUP>":             "Azure resource group that holds the resource.",
	"<SQL_SERVER_NAME>":            "Name of the Azure SQL logical server.",
	"<DATABASE_NAME>":              "Name of the live database.",
	"<RESTORED_DATABASE_NAME>":     "Name for the restored database. It must not exist yet.",
	"<SERVER_NAME>":                "Name of the live flexible server.",
	"<RESTORED_SERVER_NAME>":       "Name for the restored flexible server. It must not exist yet.",
	"<INSTANCE_NAME>":              "Cloud SQL instance ID of the live instance.",
	"<CLONE_INSTANCE_NAME>":        "Cloud SQL instance ID for the clone. It must not exist yet.",
	"<SCRATCH_INSTANCE_NAME>":      "Cloud SQL instance you create for the restore, with the same database version and at least as much storage as the live one. The backup overwrites it. Never the live instance.",
	"<BACKUP_ID>":                  "ID of the backup to restore from, from the backup list.",
	"<BUCKET_NAME>":                "Name of the bucket.",
	"<OBJECT_KEY_PREFIX>":          "Key prefix of the objects to look for.",
	"<OBJECT_KEY>":                 "Key of the object to restore.",
	"<OBJECT_NAME>":                "Name of the object to restore.",
	"<DELETE_MARKER_VERSION_ID>":   "Version ID of the delete marker, from the DeleteMarkers list, never the ID of an object version: delete-object with --version-id deletes that version permanently.",
	"<VERSION_ID>":                 "Version ID of the object version to bring back, from the version list.",
	"<STORAGE_ACCOUNT_NAME>":       "Name of the storage account.",
	"<CONTAINER_NAME>":             "Blob container name.",
	"<BLOB_NAME_PREFIX>":           "Name prefix of the blobs to look for.",
	"<BLOB_NAME>":                  "Name of the blob to restore.",
	"<BLOB_VERSION_URI>":           "URI of the blob version or snapshot to bring back, with its versionid or snapshot query, from the blob list.",
	"<GENERATION>":                 "Generation number of the object version, shown after # in the listing.",
	"<SECRET_ID>":                  "Name of the secret; on AWS its ARN works too.",
	"<NEW_SECRET_FILE>":            "Path of a file, readable only by you, that holds the new secret value. Delete it afterwards.",
	"<PREVIOUS_SECRET_FILE>":       "Path of a file, readable only by you, for the previous secret value. Delete it afterwards.",
	"<PREVIOUS_VERSION_ID>":        "The version that was current before the change, noted from the version list.",
	"<CURRENT_VERSION_ID>":         "The version that is current now, from the version list.",
	"<BAD_VERSION_ID>":             "The version to disable, from the version list.",
	"<KEY_VAULT_NAME>":             "Name of the Key Vault.",
	"<SECRET_NAME>":                "Name of the Key Vault secret.",
	"<KMS_KEY_ID>":                 "Key ID, key ARN or alias of the KMS key.",
	"<KEY_NAME>":                   "Name of the key.",
	"<KEY_RING>":                   "Name of the Cloud KMS key ring.",
	"<CERTIFICATE_ARN>":            "ARN of the ACM certificate.",
	"<WEBAPP_NAME>":                "Name of the App Service app the certificate is bound to.",
	"<KEY_VAULT_CERTIFICATE_NAME>": "Name of the certificate in Key Vault.",
	"<THUMBPRINT>":                 "Thumbprint of the new certificate, from the certificate list.",
	"<CERTIFICATE_NAME>":           "Name of the certificate.",
	"<DNS_AUTHORIZATION_NAME>":     "Name of the DNS authorization the certificate uses.",
	"<ASG_NAME>":                   "Name of the Auto Scaling group.",
	"<MIN_SIZE>":                   "Minimum group size to set. Keep it at or below the desired capacity.",
	"<MAX_SIZE>":                   "Maximum group size to set. Keep it at or above the desired capacity.",
	"<DESIRED_CAPACITY>":           "Number of instances to run.",
	"<ECS_CLUSTER_NAME>":           "Name of the ECS cluster.",
	"<ECS_SERVICE_NAME>":           "Name of the ECS service.",
	"<DESIRED_COUNT>":              "Number of tasks to run.",
	"<MIN_CAPACITY>":               "Minimum number of tasks autoscaling keeps. Keep it at or below the maximum.",
	"<MAX_CAPACITY>":               "Maximum number of tasks autoscaling starts. Keep it at or above the minimum.",
	"<AKS_CLUSTER_NAME>":           "Name of the AKS cluster.",
	"<NODEPOOL_NAME>":              "Name of the node pool.",
	"<NODE_COUNT>":                 "Number of nodes to run.",
	"<NUM_NODES>":                  "Number of nodes to run in the pool. On a regional cluster it is per zone.",
	"<MIN_COUNT>":                  "Minimum node count for the autoscaler.",
	"<MAX_COUNT>":                  "Maximum node count for the autoscaler.",
	"<APP_SERVICE_PLAN_NAME>":      "Name of the App Service plan.",
	"<WORKER_COUNT>":               "Number of workers (instances) for the plan.",
	"<NODE_POOL_NAME>":             "Name of the GKE node pool.",
	"<CLUSTER_NAME>":               "Name of the GKE cluster.",
	"<MIN_NODES>":                  "Minimum node count for the autoscaler, per zone.",
	"<MAX_NODES>":                  "Maximum node count for the autoscaler, per zone.",
	"<SERVICE_NAME>":               "Name of the Cloud Run service.",
	"<MIN_INSTANCES>":              "Minimum instances to keep warm.",
	"<MAX_INSTANCES>":              "Maximum instances.",
	"<HOSTED_ZONE_ID>":             "ID of the Route 53 hosted zone that holds the record.",
	"<RECORD_FQDN>":                "Record name that clients use, with the trailing dot, such as api.example.com.",
	"<CHANGE_BATCH_FILE>":          "JSON change batch that UPSERTs the record to the surviving region.",
	"<CHANGE_ID>":                  "Change ID that change-resource-record-sets returned.",
	"<RECORD_TYPE>":                "DNS record type, such as A, AAAA or CNAME.",
	"<TRAFFIC_MANAGER_PROFILE>":    "Name of the Traffic Manager profile in front of the service.",
	"<ENDPOINT_TYPE>":              "azureEndpoints, externalEndpoints or nestedEndpoints, as the endpoint list shows.",
	"<ENDPOINT_NAME>":              "Name of the Traffic Manager endpoint for the failed region.",
	"<MANAGED_ZONE>":               "Name of the Cloud DNS managed zone.",
	"<TTL_SECONDS>":                "TTL in seconds, the same as the current record or lower.",
	"<STANDBY_ADDRESS>":            "Address of the surviving region's endpoint.",
	"<SECONDARY_SQL_SERVER_NAME>":  "Azure SQL logical server that holds the secondary, which becomes the primary.",
	"<FAILOVER_GROUP_NAME>":        "Name of the Azure SQL failover group.",
	"<REPLICA_SERVER_NAME>":        "Name of the flexible server read replica in the surviving region.",
	"<REPLICA_INSTANCE_NAME>":      "Cloud SQL instance ID of the read replica in the surviving region.",
	"<SECONDARY_CLUSTER_ID>":       "ID of the AlloyDB secondary cluster in the surviving region.",
	"<REGION>":                     "Region of the resource; the model does not carry one for it.",
	"<SUBSCRIPTION_ID>":            "Azure subscription ID or name; the model does not carry one for this resource.",
	"<PROJECT_ID>":                 "Google Cloud project ID; the model does not carry one for this resource.",
}

var placeholderRE = regexp.MustCompile(`<[A-Z][A-Z0-9_]*>`)

// PlaceholdersIn returns the distinct <PLACEHOLDER> tokens in s, sorted.
func PlaceholdersIn(s string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range placeholderRE.FindAllString(s, -1) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sortStrings(out)
	return out
}

// shellWord is the form of a value in a command: bare when safe, single-quoted
// otherwise. A value that starts with "-" is quoted too, so it is never a bare
// word a command could read as a flag.
func shellWord(v string) string {
	if v != "" && v[0] != '-' && strings.Trim(v, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_@%+=:,./-") == "" {
		return v
	}
	return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
}

// The forms a filled hole can take: exactly what shellWord produces, and for
// {region} and {account} also the placeholder that stands in for a value the
// model does not carry.
const (
	bareRE       = `[A-Za-z0-9_@%+=:,./][A-Za-z0-9_@%+=:,./-]*`
	quotedRE     = `'(?:[^'\r\n]|'\\'')+'`
	valueRE      = `(?:` + quotedRE + `|` + bareRE + `)`
	fallbackRE   = `<(?:REGION|ACCOUNT|SUBSCRIPTION_ID|PROJECT_ID)>`
	placeValueRE = `(?:` + quotedRE + `|` + bareRE + `|` + fallbackRE + `)`
)

var tokenRE = regexp.MustCompile(`\{(address|instance|root|region|account)\}`)

type compiled struct {
	tpl   string
	re    *regexp.Regexp
	holes []string // the kind of each capture group, in order
	text  []string // the fixed text around the holes, in order
}

// may reports whether line can match: it is far cheaper than the expression,
// which most lines and templates never reach.
func (c compiled) may(line string) bool {
	if !strings.HasPrefix(line, c.text[0]) || !strings.HasSuffix(line, c.text[len(c.text)-1]) {
		return false
	}
	for _, t := range c.text {
		if !strings.Contains(line, t) {
			return false
		}
	}
	return true
}

var (
	compileOnce sync.Once
	patterns    []compiled
)

func compileTemplates() {
	for _, tpl := range CommandTemplates {
		var sb strings.Builder
		c := compiled{tpl: tpl}
		sb.WriteString("^")
		last := 0
		for _, m := range tokenRE.FindAllStringSubmatchIndex(tpl, -1) {
			sb.WriteString(regexp.QuoteMeta(tpl[last:m[0]]))
			c.text = append(c.text, tpl[last:m[0]])
			kind := tpl[m[2]:m[3]]
			c.holes = append(c.holes, kind)
			if kind == "region" || kind == "account" {
				sb.WriteString("(" + placeValueRE + ")")
			} else {
				sb.WriteString("(" + valueRE + ")")
			}
			last = m[1]
		}
		sb.WriteString(regexp.QuoteMeta(tpl[last:]))
		c.text = append(c.text, tpl[last:])
		sb.WriteString("$")
		c.re = regexp.MustCompile(sb.String())
		patterns = append(patterns, c)
	}
}

// Match is what a matched command names, unquoted. Placeholders such as
// <REGION> are not values and are left out.
type Match struct {
	Addresses []string // Terraform addresses
	Roots     []string // -chdir directories
	Regions   []string
	Accounts  []string // accounts, subscriptions or projects
	Class     Class    // what the command does, as ClassOf says
}

// MatchCommand reports whether line is a command one of CommandTemplates can
// produce, and returns the values it fills in.
func MatchCommand(line string) (Match, bool) {
	compileOnce.Do(compileTemplates)
	line = strings.TrimSpace(line)
	for _, c := range patterns {
		if !c.may(line) {
			continue
		}
		m := c.re.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		out := Match{Class: classOf(c.tpl)}
		for i, kind := range c.holes {
			v := unquote(m[i+1])
			if v == "" {
				return Match{}, false
			}
			switch kind {
			case "address":
				out.Addresses = append(out.Addresses, v)
			case "instance":
				out.Addresses = append(out.Addresses, strings.ReplaceAll(v, estate.InstanceKey, ""))
			case "root":
				out.Roots = append(out.Roots, v)
			case "region":
				if !isFallback(m[i+1]) {
					out.Regions = append(out.Regions, v)
				}
			case "account":
				if !isFallback(m[i+1]) {
					out.Accounts = append(out.Accounts, v)
				}
			}
		}
		return out, true
	}
	return Match{}, false
}

// templateOf returns the template a command was filled from.
func templateOf(line string) (string, bool) {
	compileOnce.Do(compileTemplates)
	for _, c := range patterns {
		if c.may(line) && c.re.MatchString(line) {
			return c.tpl, true
		}
	}
	return "", false
}

func isFallback(v string) bool { return strings.HasPrefix(v, "<") }

func unquote(v string) string {
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], `'\''`, "'")
	}
	return v
}
