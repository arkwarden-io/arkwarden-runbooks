// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

// Command templates of the state, data restore, diagnosis, restart, DNS and
// decommission procedures. They follow the rules of commands.go.
const ( //nolint:gosec // G101: command templates with placeholders, not credentials

	// Terraform state and plans.
	tfInit             = TFInit // a page prints these four too
	tfWorkspace        = `terraform -chdir={root} workspace show`
	tfStateList        = TFStateList
	tfStatePull        = `terraform -chdir={root} state pull > <STATE_COPY_FILE>`
	tfStatePushForce   = `terraform -chdir={root} state push -force <STATE_VERSION_FILE>`
	tfForceUnlock      = `terraform -chdir={root} force-unlock <LOCK_ID>`
	tfPlanOut          = TFPlanOut
	tfApplyPlan        = TFApplyPlan
	localStateCopy     = `cp {root}/terraform.tfstate <STATE_COPY_FILE>`
	localStateRestore  = `cp {root}/terraform.tfstate.backup {root}/terraform.tfstate`
	localStateRollback = `cp <STATE_COPY_FILE> {root}/terraform.tfstate`
	gitGrep            = `git grep -n <SEARCH_NAME>`

	// State in an S3 backend.
	awsStateVersioning = `aws s3api get-bucket-versioning --region <STATE_REGION> --bucket <STATE_BUCKET>`
	awsStateCopy       = `aws s3api get-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> <STATE_COPY_FILE>`
	awsStateVersions   = `aws s3api list-object-versions --region <STATE_REGION> --bucket <STATE_BUCKET> --prefix <STATE_KEY>`
	awsStateGetVersion = `aws s3api get-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --version-id <STATE_VERSION_ID> <STATE_VERSION_FILE>`
	awsStateRestore    = `aws s3api put-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --body <STATE_VERSION_FILE>`
	awsStateRollback   = `aws s3api put-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --body <STATE_COPY_FILE>`
	awsStateDigestGet  = `aws dynamodb get-item --region <STATE_REGION> --table-name <LOCK_TABLE> --key '{"LockID":{"S":"<STATE_BUCKET>/<STATE_KEY>-md5"}}'`
	awsStateDigestPut  = `aws dynamodb put-item --region <STATE_REGION> --table-name <LOCK_TABLE> --item '{"LockID":{"S":"<STATE_BUCKET>/<STATE_KEY>-md5"},"Digest":{"S":"<STATE_DIGEST>"}}'`

	// State in an azurerm backend.
	azStateProps      = `az storage account blob-service-properties show --account-name <STATE_STORAGE_ACCOUNT> --resource-group <STATE_RESOURCE_GROUP> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy}"`
	azStateCopy       = `az storage blob download --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_COPY_FILE> --auth-mode login`
	azStateVersions   = `az storage blob list --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --prefix <STATE_KEY> --include dsv --auth-mode login --query "[].{name:name,snapshot:snapshot,version:versionId,current:isCurrentVersion,deleted:deleted,modified:properties.lastModified}" --output table`
	azStateUndelete   = `az storage blob undelete --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --auth-mode login`
	azStateGetVersion = `az storage blob download --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --version-id <STATE_VERSION_ID> --file <STATE_VERSION_FILE> --auth-mode login`
	azStateRestore    = `az storage blob upload --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_VERSION_FILE> --overwrite true --auth-mode login`
	azStateRollback   = `az storage blob upload --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_COPY_FILE> --overwrite true --auth-mode login`

	// State in a gcs backend.
	gcStateDescribe   = `gcloud storage buckets describe gs://<STATE_BUCKET> --format="yaml(versioning_enabled,soft_delete_policy)"`
	gcStateCopy       = `gcloud storage cp gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate <STATE_COPY_FILE>`
	gcStateVersions   = `gcloud storage ls --all-versions gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate`
	gcStateDeleted    = `gcloud storage ls --soft-deleted gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate`
	gcStateUndelete   = `gcloud storage restore gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate#<STATE_VERSION_ID>`
	gcStateGetVersion = `gcloud storage cp gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate#<STATE_VERSION_ID> <STATE_VERSION_FILE>`
	gcStateRestore    = `gcloud storage cp <STATE_VERSION_FILE> gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate`
	gcStateRollback   = `gcloud storage cp <STATE_COPY_FILE> gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate`

	// DynamoDB.
	awsDDBPITR          = `aws dynamodb describe-continuous-backups --region {region} --table-name <TABLE_NAME>`
	awsDDBBackup        = `aws dynamodb create-backup --region {region} --table-name <TABLE_NAME> --backup-name <BACKUP_NAME>`
	awsDDBBackups       = `aws dynamodb list-backups --region {region} --table-name <TABLE_NAME>`
	awsDDBRestorePITR   = `aws dynamodb restore-table-to-point-in-time --region {region} --source-table-name <TABLE_NAME> --target-table-name <RESTORED_TABLE_NAME> --restore-date-time <RESTORE_TIME_UTC>`
	awsDDBRestoreBackup = `aws dynamodb restore-table-from-backup --region {region} --target-table-name <RESTORED_TABLE_NAME> --backup-arn <BACKUP_ARN>`
	awsDDBWait          = `aws dynamodb wait table-exists --region {region} --table-name <RESTORED_TABLE_NAME>`
	awsDDBStatus        = `aws dynamodb describe-table --region {region} --table-name <RESTORED_TABLE_NAME> --query "Table.[TableStatus,ItemCount,TableArn]"`

	// DocumentDB.
	awsDocDBDescribe        = `aws docdb describe-db-clusters --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime,DBSubnetGroup,DBClusterParameterGroup]"`
	awsDocDBSnapshot        = `aws docdb create-db-cluster-snapshot --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>`
	awsDocDBSnapshots       = `aws docdb describe-db-cluster-snapshots --region {region} --db-cluster-identifier <DB_CLUSTER_ID>`
	awsDocDBRestorePITR     = `aws docdb restore-db-cluster-to-point-in-time --region {region} --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS>`
	awsDocDBRestoreSnapshot = `aws docdb restore-db-cluster-from-snapshot --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine docdb --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>`
	awsDocDBParameters      = `aws docdb modify-db-cluster --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP> --apply-immediately`
	awsDocDBInstance        = `aws docdb create-db-instance --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine docdb`
	awsDocDBWait            = `aws docdb wait db-instance-available --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID>`
	awsDocDBStatus          = `aws docdb describe-db-clusters --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"`

	// Neptune.
	awsNeptuneDescribe        = `aws neptune describe-db-clusters --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime,DBSubnetGroup,DBClusterParameterGroup]"`
	awsNeptuneSnapshot        = `aws neptune create-db-cluster-snapshot --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>`
	awsNeptuneSnapshots       = `aws neptune describe-db-cluster-snapshots --region {region} --db-cluster-identifier <DB_CLUSTER_ID>`
	awsNeptuneRestorePITR     = `aws neptune restore-db-cluster-to-point-in-time --region {region} --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>`
	awsNeptuneRestoreSnapshot = `aws neptune restore-db-cluster-from-snapshot --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine neptune --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>`
	awsNeptuneInstance        = `aws neptune create-db-instance --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine neptune`
	awsNeptuneWait            = `aws neptune wait db-instance-available --region {region} --db-instance-identifier <RESTORED_DB_INSTANCE_ID>`
	awsNeptuneStatus          = `aws neptune describe-db-clusters --region {region} --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"`

	// Redshift.
	awsRedshiftSnapshots    = `aws redshift describe-cluster-snapshots --region {region} --cluster-identifier <REDSHIFT_CLUSTER_ID>`
	awsRedshiftSnapshot     = `aws redshift create-cluster-snapshot --region {region} --cluster-identifier <REDSHIFT_CLUSTER_ID> --snapshot-identifier <SAFETY_SNAPSHOT_ID>`
	awsRedshiftSnapshotWait = `aws redshift wait snapshot-available --region {region} --snapshot-identifier <SAFETY_SNAPSHOT_ID>`
	awsRedshiftRestore      = `aws redshift restore-from-cluster-snapshot --region {region} --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --cluster-subnet-group-name <CLUSTER_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --cluster-parameter-group-name <CLUSTER_PARAMETER_GROUP>`
	awsRedshiftWait         = `aws redshift wait cluster-restored --region {region} --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID>`
	awsRedshiftStatus       = `aws redshift describe-clusters --region {region} --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID> --query "Clusters[0].[ClusterStatus,Endpoint.Address]"`

	// ElastiCache.
	awsCacheGroupSnapshots = `aws elasticache describe-snapshots --region {region} --replication-group-id <REPLICATION_GROUP_ID>`
	awsCacheGroupSnapshot  = `aws elasticache create-snapshot --region {region} --replication-group-id <REPLICATION_GROUP_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>`
	awsCacheGroupRestore   = `aws elasticache create-replication-group --region {region} --replication-group-id <RESTORED_REPLICATION_GROUP_ID> --replication-group-description <DESCRIPTION> --snapshot-name <SNAPSHOT_ID> --cache-subnet-group-name <CACHE_SUBNET_GROUP> --security-group-ids <SECURITY_GROUP_IDS> --cache-parameter-group-name <CACHE_PARAMETER_GROUP>`
	awsCacheGroupWait      = `aws elasticache wait replication-group-available --region {region} --replication-group-id <RESTORED_REPLICATION_GROUP_ID>` //nolint:gosec // G101: a command template, not a credential
	awsCacheGroupStatus    = `aws elasticache describe-replication-groups --region {region} --replication-group-id <RESTORED_REPLICATION_GROUP_ID>`
	awsCacheSnapshots      = `aws elasticache describe-snapshots --region {region} --cache-cluster-id <CACHE_CLUSTER_ID>`
	awsCacheSnapshot       = `aws elasticache create-snapshot --region {region} --cache-cluster-id <CACHE_CLUSTER_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>`
	awsCacheRestore        = `aws elasticache create-cache-cluster --region {region} --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID> --snapshot-name <SNAPSHOT_ID> --engine <ENGINE> --cache-subnet-group-name <CACHE_SUBNET_GROUP> --security-group-ids <SECURITY_GROUP_IDS> --cache-parameter-group-name <CACHE_PARAMETER_GROUP>`
	awsCacheWait           = `aws elasticache wait cache-cluster-available --region {region} --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID>`
	awsCacheStatus         = `aws elasticache describe-cache-clusters --region {region} --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID> --show-cache-node-info`

	// OpenSearch.
	awsSearchDescribe = `aws opensearch describe-domain --region {region} --domain-name <DOMAIN_NAME> --query "DomainStatus.[Processing,EngineVersion,Endpoint,Endpoints]"`

	// EBS.
	awsVolumeDescribe     = `aws ec2 describe-volumes --region {region} --volume-ids <VOLUME_ID> --query "Volumes[0].[AvailabilityZone,VolumeType,Size,Iops,Throughput,Attachments]"`
	awsVolumeSnapshot     = `aws ec2 create-snapshot --region {region} --volume-id <VOLUME_ID> --description <DESCRIPTION>`
	awsVolumeSnapshotWait = `aws ec2 wait snapshot-completed --region {region} --snapshot-ids <SAFETY_SNAPSHOT_ID>`
	awsVolumeSnapshots    = `aws ec2 describe-snapshots --region {region} --filters Name=volume-id,Values=<VOLUME_ID> --query "Snapshots[].[SnapshotId,StartTime,State]" --output table`
	awsVolumeCreate       = `aws ec2 create-volume --region {region} --snapshot-id <SNAPSHOT_ID> --availability-zone <AVAILABILITY_ZONE> --volume-type <VOLUME_TYPE>`
	awsVolumeWait         = `aws ec2 wait volume-available --region {region} --volume-ids <NEW_VOLUME_ID>`
	awsVolumeDetach       = `aws ec2 detach-volume --region {region} --volume-id <VOLUME_ID>`
	awsVolumeAttach       = `aws ec2 attach-volume --region {region} --volume-id <NEW_VOLUME_ID> --instance-id <INSTANCE_ID> --device <DEVICE_NAME>`
	awsVolumeDetachWait   = `aws ec2 wait volume-available --region {region} --volume-ids <VOLUME_ID>`
	awsVolumeDetachNew    = `aws ec2 detach-volume --region {region} --volume-id <NEW_VOLUME_ID>`
	awsVolumeReattach     = `aws ec2 attach-volume --region {region} --volume-id <VOLUME_ID> --instance-id <INSTANCE_ID> --device <DEVICE_NAME>`

	// EFS, through AWS Backup.
	awsEFSPoints        = `aws backup list-recovery-points-by-resource --region {region} --resource-arn <FILE_SYSTEM_ARN>`
	awsEFSBackup        = `aws backup start-backup-job --region {region} --backup-vault-name <BACKUP_VAULT_NAME> --resource-arn <FILE_SYSTEM_ARN> --iam-role-arn <BACKUP_ROLE_ARN>`
	awsEFSBackupStatus  = `aws backup describe-backup-job --region {region} --backup-job-id <BACKUP_JOB_ID>`
	awsEFSMetadata      = `aws backup get-recovery-point-restore-metadata --region {region} --backup-vault-name <BACKUP_VAULT_NAME> --recovery-point-arn <RECOVERY_POINT_ARN>`
	awsEFSRestore       = `aws backup start-restore-job --region {region} --recovery-point-arn <RECOVERY_POINT_ARN> --iam-role-arn <BACKUP_ROLE_ARN> --metadata file://<RESTORE_METADATA_FILE>`
	awsEFSRestoreStatus = `aws backup describe-restore-job --region {region} --restore-job-id <RESTORE_JOB_ID>`

	// Cosmos DB.
	azCosmosShow       = `az cosmosdb show --subscription {account} --resource-group <RESOURCE_GROUP> --name <COSMOS_ACCOUNT_NAME> --query backupPolicy`
	azCosmosRestorable = `az cosmosdb restorable-database-account list --subscription {account} --account-name <COSMOS_ACCOUNT_NAME>`
	azCosmosRestore    = `az cosmosdb restore --subscription {account} --resource-group <RESOURCE_GROUP> --account-name <COSMOS_ACCOUNT_NAME> --target-database-account-name <RESTORED_COSMOS_ACCOUNT_NAME> --restore-timestamp <RESTORE_TIME_UTC> --location <RESOURCE_LOCATION>`
	azCosmosStatus     = `az cosmosdb show --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_COSMOS_ACCOUNT_NAME> --query "{state:provisioningState,endpoint:documentEndpoint}"`

	// Managed disks.
	azDiskShow      = `az disk show --subscription {account} --resource-group <RESOURCE_GROUP> --name <DISK_NAME> --query "{sku:sku.name,size:diskSizeGB,location:location,zones:zones,attachedTo:managedBy}"`
	azDiskSnapshot  = `az snapshot create --subscription {account} --resource-group <RESOURCE_GROUP> --name <SAFETY_SNAPSHOT_ID> --source <DISK_NAME>`
	azDiskSnapshots = `az snapshot list --subscription {account} --resource-group <RESOURCE_GROUP> --output table`
	azDiskCreate    = `az disk create --subscription {account} --resource-group <RESOURCE_GROUP> --name <NEW_DISK_NAME> --source <SNAPSHOT_ID> --sku <DISK_SKU> --location <RESOURCE_LOCATION> --zone <ZONE>`
	azDiskDetach    = `az vm disk detach --subscription {account} --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <DISK_NAME>`
	azDiskAttach    = `az vm disk attach --subscription {account} --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <NEW_DISK_NAME>`
	azDiskDetachNew = `az vm disk detach --subscription {account} --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <NEW_DISK_NAME>`
	azDiskReattach  = `az vm disk attach --subscription {account} --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <DISK_NAME>`

	// SQL Managed Instance.
	azMIDatabases = `az sql midb list --subscription {account} --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --output table`
	azMIRestore   = `az sql midb restore --subscription {account} --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>`
	azMIStatus    = `az sql midb show --subscription {account} --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv`

	// Azure Cache for Redis.
	azRedisShow   = `az redis show --subscription {account} --resource-group <RESOURCE_GROUP> --name <REDIS_NAME> --query "{sku:sku.name,state:provisioningState,version:redisVersion}"`
	azRedisExport = `az redis export --subscription {account} --resource-group <RESOURCE_GROUP> --name <REDIS_NAME> --prefix <EXPORT_PREFIX> --container <BLOB_CONTAINER_URL> --preferred-data-archive-auth-method ManagedIdentity`
	azRedisImport = `az redis import --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_REDIS_NAME> --files <EXPORT_BLOB_URL> --preferred-data-archive-auth-method ManagedIdentity`
	azRedisStatus = `az redis show --subscription {account} --resource-group <RESOURCE_GROUP> --name <RESTORED_REDIS_NAME> --query "{state:provisioningState,host:hostName}"`

	// AlloyDB.
	gcAlloyBackups       = `gcloud alloydb backups list --region {region} --project {account}`
	gcAlloyBackup        = `gcloud alloydb backups create <SAFETY_SNAPSHOT_ID> --cluster <ALLOYDB_CLUSTER_ID> --region {region} --project {account}`
	gcAlloyRestorePITR   = `gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --source-cluster <ALLOYDB_CLUSTER_ID> --point-in-time <RESTORE_TIME_UTC> --network <VPC_NETWORK> --region {region} --project {account}`
	gcAlloyRestoreBackup = `gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --backup <BACKUP_ID> --network <VPC_NETWORK> --region {region} --project {account}`
	gcAlloyInstance      = `gcloud alloydb instances create <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --instance-type PRIMARY --cpu-count <CPU_COUNT> --region {region} --project {account}`
	gcAlloyStatus        = `gcloud alloydb instances describe <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --region {region} --project {account} --format="value(state,ipAddress)"`

	// BigQuery.
	bqList     = `bq --project_id={account} ls <DATASET_ID>`
	bqSnapshot = `bq --project_id={account} cp --snapshot --no_clobber <DATASET_ID>.<TABLE_ID> <DATASET_ID>.<SNAPSHOT_TABLE_ID>`
	bqRestore  = `bq --project_id={account} cp --no_clobber <DATASET_ID>.<TABLE_ID>@<RESTORE_TIME_MS> <DATASET_ID>.<RESTORED_TABLE_ID>`
	bqShow     = `bq --project_id={account} show <DATASET_ID>.<RESTORED_TABLE_ID>`
	bqCopyOut  = `bq --project_id={account} cp --no_clobber <DATASET_ID>.<TABLE_ID> <BACKUP_DATASET_ID>.<TABLE_ID>`

	// Bigtable.
	gcBigtableBackups = `gcloud bigtable backups list --instance <BIGTABLE_INSTANCE_ID> --cluster <BIGTABLE_CLUSTER_ID> --project {account}`
	gcBigtableBackup  = `gcloud bigtable backups create <SAFETY_SNAPSHOT_ID> --instance <BIGTABLE_INSTANCE_ID> --cluster <BIGTABLE_CLUSTER_ID> --table <TABLE_ID> --retention-period <RETENTION> --project {account}`
	gcBigtableCopy    = `gcloud bigtable backups copy --source-backup <SAFETY_SNAPSHOT_ID> --source-instance <BIGTABLE_INSTANCE_ID> --source-cluster <BIGTABLE_CLUSTER_ID> --destination-backup <SAFETY_SNAPSHOT_ID> --destination-instance <BACKUP_INSTANCE_ID> --destination-cluster <BACKUP_CLUSTER_ID> --retention-period <RETENTION> --project {account}`
	gcBigtableRestore = `gcloud bigtable instances tables restore --source <BACKUP_ID> --source-instance <BIGTABLE_INSTANCE_ID> --source-cluster <BIGTABLE_CLUSTER_ID> --destination <RESTORED_TABLE_ID> --destination-instance <BIGTABLE_INSTANCE_ID> --project {account}`
	gcBigtableStatus  = `gcloud bigtable instances tables describe <RESTORED_TABLE_ID> --instance <BIGTABLE_INSTANCE_ID> --project {account}`

	// Persistent disks.
	gcDiskDescribe  = `gcloud compute disks describe <DISK_NAME> --zone <ZONE> --project {account}`
	gcDiskSnapshot  = `gcloud compute disks snapshot <DISK_NAME> --snapshot-names <SAFETY_SNAPSHOT_ID> --zone <ZONE> --project {account}`
	gcDiskSnapshots = `gcloud compute snapshots list --filter "sourceDisk~<DISK_NAME>" --project {account}`
	gcDiskCreate    = `gcloud compute disks create <NEW_DISK_NAME> --source-snapshot <SNAPSHOT_ID> --type <DISK_TYPE> --zone <ZONE> --project {account}`
	gcDiskDetach    = `gcloud compute instances detach-disk <VM_NAME> --disk <DISK_NAME> --zone <ZONE> --project {account}`
	gcDiskAttach    = `gcloud compute instances attach-disk <VM_NAME> --disk <NEW_DISK_NAME> --zone <ZONE> --project {account}`
	gcDiskDetachNew = `gcloud compute instances detach-disk <VM_NAME> --disk <NEW_DISK_NAME> --zone <ZONE> --project {account}`
	gcDiskReattach  = `gcloud compute instances attach-disk <VM_NAME> --disk <DISK_NAME> --zone <ZONE> --project {account}`

	// Filestore.
	gcFileBackups = `gcloud filestore backups list --region {region} --project {account}`
	gcFileBackup  = `gcloud filestore backups create <SAFETY_SNAPSHOT_ID> --instance <FILESTORE_INSTANCE_ID> --instance-zone <ZONE> --file-share <SHARE_NAME> --region {region} --project {account}`
	gcFileRestore = `gcloud filestore instances create <RESTORED_FILESTORE_ID> --zone <ZONE> --tier <TIER> --network=name=<VPC_NETWORK> --file-share=name=<SHARE_NAME>,capacity=<CAPACITY>,source-backup=<BACKUP_ID>,source-backup-region={region} --project {account}`
	gcFileStatus  = `gcloud filestore instances describe <RESTORED_FILESTORE_ID> --zone <ZONE> --project {account} --format="yaml(state,networks)"`

	// Firestore.
	gcFirestoreDescribe = `gcloud firestore databases describe --database <DATABASE_ID> --project {account}`
	gcFirestoreExport   = `gcloud firestore export gs://<BUCKET_NAME>/<EXPORT_PREFIX> --database <DATABASE_ID> --project {account}`
	gcFirestoreBackups  = `gcloud firestore backups list --location {region} --project {account}`
	gcFirestoreClone    = `gcloud firestore databases clone --source-database <DATABASE_RESOURCE_NAME> --snapshot-time <RESTORE_TIME_UTC> --destination-database <RESTORED_DATABASE_ID> --project {account}`
	gcFirestoreRestore  = `gcloud firestore databases restore --source-backup <BACKUP_ID> --destination-database <RESTORED_DATABASE_ID> --project {account}`
	gcFirestoreStatus   = `gcloud firestore databases describe --database <RESTORED_DATABASE_ID> --project {account}`

	// Memorystore for Redis.
	gcRedisDescribe = `gcloud redis instances describe <REDIS_NAME> --region {region} --project {account}`                                                               //nolint:gosec // G101: a command template, not a credential
	gcRedisExport   = `gcloud redis instances export gs://<BUCKET_NAME>/<DUMP_FILE> <REDIS_NAME> --region {region} --project {account}`                                  //nolint:gosec // G101: a command template, not a credential
	gcRedisCreate   = `gcloud redis instances create <RESTORED_REDIS_NAME> --size <SIZE_GB> --tier <TIER> --region {region} --network <VPC_NETWORK> --project {account}` //nolint:gosec // G101: a command template, not a credential
	gcRedisImport   = `gcloud redis instances import gs://<BUCKET_NAME>/<DUMP_FILE> <RESTORED_REDIS_NAME> --region {region} --project {account}`                         //nolint:gosec // G101: a command template, not a credential
	gcRedisStatus   = `gcloud redis instances describe <RESTORED_REDIS_NAME> --region {region} --project {account} --format="value(state,host,port)"`                    //nolint:gosec // G101: a command template, not a credential

	// Spanner.
	gcSpannerBackups = `gcloud spanner backups list --instance <SPANNER_INSTANCE_ID> --project {account}`
	gcSpannerBackup  = `gcloud spanner backups create <SAFETY_SNAPSHOT_ID> --instance <SPANNER_INSTANCE_ID> --database <DATABASE_ID> --retention-period <RETENTION> --project {account}`
	gcSpannerCopy    = `gcloud spanner backups copy --source-backup <SAFETY_SNAPSHOT_ID> --source-instance <SPANNER_INSTANCE_ID> --destination-backup <SAFETY_SNAPSHOT_ID> --destination-instance <BACKUP_INSTANCE_ID> --retention-period <RETENTION> --project {account}`
	gcSpannerRestore = `gcloud spanner databases restore --source-backup <BACKUP_ID> --source-instance <SPANNER_INSTANCE_ID> --destination-database <RESTORED_DATABASE_ID> --destination-instance <SPANNER_INSTANCE_ID> --project {account}`
	gcSpannerStatus  = `gcloud spanner databases describe <RESTORED_DATABASE_ID> --instance <SPANNER_INSTANCE_ID> --project {account}`

	// Kubernetes.
	awsEKSDescribe   = `aws eks describe-cluster --region {region} --name <EKS_CLUSTER_NAME> --query "cluster.[status,version,health]"`
	awsEKSKubeconfig = `aws eks update-kubeconfig --region {region} --name <EKS_CLUSTER_NAME>`
	azAKSPower       = `az aks show --subscription {account} --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME> --query "{power:powerState.code,state:provisioningState}"`
	azAKSCredentials = `az aks get-credentials --subscription {account} --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME>` //nolint:gosec // G101: a command template, not a credential
	gcGKEStatus      = `gcloud container clusters describe <CLUSTER_NAME> --location {region} --project {account} --format="value(status,currentMasterVersion)"`
	gcGKECredentials = `gcloud container clusters get-credentials <CLUSTER_NAME> --location {region} --project {account}`
	kubePods         = `kubectl get pods --namespace <NAMESPACE>`
	kubeEvents       = `kubectl get events --namespace <NAMESPACE> --sort-by=.lastTimestamp`
	kubeDescribe     = `kubectl describe pod <POD_NAME> --namespace <NAMESPACE>`
	kubeLogs         = `kubectl logs <POD_NAME> --namespace <NAMESPACE> --previous`
	kubeRestart      = `kubectl rollout restart deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>`
	kubeStatus       = `kubectl rollout status deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>`

	// AWS services: first checks and restart.
	awsECSEvents         = `aws ecs describe-services --region {region} --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].events[:10].[createdAt,message]" --output text`
	awsECSStopped        = `aws ecs list-tasks --region {region} --cluster <ECS_CLUSTER_NAME> --service-name <ECS_SERVICE_NAME> --desired-status STOPPED`
	awsECSTasks          = `aws ecs describe-tasks --region {region} --cluster <ECS_CLUSTER_NAME> --tasks <TASK_ARN> --query "tasks[].[stoppedReason,containers[].reason]"`
	awsLogsTail          = `aws logs tail <LOG_GROUP_NAME> --region {region} --since 1h`
	awsLambdaState       = `aws lambda get-function-configuration --region {region} --function-name <FUNCTION_NAME> --query "[State,LastUpdateStatus,LastUpdateStatusReason,LastModified]"`
	awsASGActivities     = `aws autoscaling describe-scaling-activities --region {region} --auto-scaling-group-name <ASG_NAME> --max-items 10`
	awsASGInstances      = `aws autoscaling describe-auto-scaling-groups --region {region} --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].Instances[].[InstanceId,LifecycleState,HealthStatus]" --output table`
	awsEC2Status         = `aws ec2 describe-instance-status --region {region} --instance-ids <INSTANCE_ID> --include-all-instances`
	awsEC2Console        = `aws ec2 get-console-output --region {region} --instance-id <INSTANCE_ID> --latest --output text`
	awsLBState           = `aws elbv2 describe-load-balancers --region {region} --load-balancer-arns <LOAD_BALANCER_ARN> --query "LoadBalancers[0].State"`
	awsTargetHealth      = `aws elbv2 describe-target-health --region {region} --target-group-arn <TARGET_GROUP_ARN>`
	awsECSTaskDefinition = `aws ecs describe-services --region {region} --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].taskDefinition" --output text`
	awsECSRestart        = `aws ecs update-service --region {region} --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --force-new-deployment`
	awsECSRevert         = `aws ecs update-service --region {region} --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --task-definition <PREVIOUS_TASK_DEFINITION> --force-new-deployment`
	awsEC2Reboot         = `aws ec2 reboot-instances --region {region} --instance-ids <INSTANCE_ID>`
	awsEC2Wait           = `aws ec2 wait instance-status-ok --region {region} --instance-ids <INSTANCE_ID>`
	awsEC2Stop           = `aws ec2 stop-instances --region {region} --instance-ids <INSTANCE_ID>`
	awsEC2Stopped        = `aws ec2 wait instance-stopped --region {region} --instance-ids <INSTANCE_ID>`
	awsEC2Start          = `aws ec2 start-instances --region {region} --instance-ids <INSTANCE_ID>`
	awsASGRefresh        = `aws autoscaling start-instance-refresh --region {region} --auto-scaling-group-name <ASG_NAME>`
	awsASGRefreshStatus  = `aws autoscaling describe-instance-refreshes --region {region} --auto-scaling-group-name <ASG_NAME>`
	awsASGRefreshCancel  = `aws autoscaling cancel-instance-refresh --region {region} --auto-scaling-group-name <ASG_NAME>`

	// Azure services.
	azActivity           = `az monitor activity-log list --subscription {account} --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table`
	azWebShow            = `az webapp show --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"`
	azWebLogs            = `az webapp log tail --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>`
	azWebRestart         = `az webapp restart --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>`
	azWebStart           = `az webapp start --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>`
	azFuncShow           = `az functionapp show --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"`
	azFuncRestart        = `az functionapp restart --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>`
	azFuncStart          = `az functionapp start --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>`
	azContainerRevisions = `az containerapp revision list --subscription {account} --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --all --output table`
	azContainerLogs      = `az containerapp logs show --subscription {account} --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --tail 100`
	azContainerRestart   = `az containerapp revision restart --subscription {account} --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --revision <REVISION_NAME>`
	azContainerActivate  = `az containerapp revision activate --subscription {account} --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --revision <REVISION_NAME>`
	azVMStatus           = `az vm get-instance-view --subscription {account} --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"`
	azVMBootLog          = `az vm boot-diagnostics get-boot-log --subscription {account} --resource-group <RESOURCE_GROUP> --name <VM_NAME>`
	azVMRestart          = `az vm restart --subscription {account} --resource-group <RESOURCE_GROUP> --name <VM_NAME>`
	azVMStart            = `az vm start --subscription {account} --resource-group <RESOURCE_GROUP> --name <VM_NAME>`
	azVMSSInstances      = `az vmss list-instances --subscription {account} --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table`
	azVMSSRestart        = `az vmss restart --subscription {account} --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>`
	azVMSSStart          = `az vmss start --subscription {account} --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>`

	// Google Cloud services.
	gcRunRevisions     = `gcloud run revisions list --service <SERVICE_NAME> --region {region} --project {account}`
	gcRunLogs          = `gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="<SERVICE_NAME>" AND severity>=ERROR' --freshness 1h --limit 50 --project {account}`
	gcRunRestart       = `gcloud run services update <SERVICE_NAME> --region {region} --project {account} --update-labels restarted-at=<RESTART_LABEL>`
	gcRunTraffic       = `gcloud run services update-traffic <SERVICE_NAME> --region {region} --project {account} --to-revisions <REVISION_NAME>=100`
	gcRunLatest        = `gcloud run services update-traffic <SERVICE_NAME> --region {region} --project {account} --to-latest`
	gcVMStatus         = `gcloud compute instances describe <VM_NAME> --zone <ZONE> --project {account} --format="value(status,lastStartTimestamp)"`
	gcVMSerial         = `gcloud compute instances get-serial-port-output <VM_NAME> --zone <ZONE> --project {account}`
	gcVMReset          = `gcloud compute instances reset <VM_NAME> --zone <ZONE> --project {account}`
	gcVMStart          = `gcloud compute instances start <VM_NAME> --zone <ZONE> --project {account}`
	gcMIGList          = `gcloud compute instance-groups managed list-instances <MIG_NAME> --zone <ZONE> --project {account}`
	gcMIGErrors        = `gcloud compute instance-groups managed list-errors <MIG_NAME> --zone <ZONE> --project {account}`
	gcMIGRestart       = `gcloud compute instance-groups managed rolling-action restart <MIG_NAME> --zone <ZONE> --project {account}`
	gcMIGWait          = `gcloud compute instance-groups managed wait-until <MIG_NAME> --stable --zone <ZONE> --project {account}`
	gcMIGStop          = `gcloud compute instance-groups managed rolling-action stop-proactive-update <MIG_NAME> --zone <ZONE> --project {account}`
	gcRegionMIGList    = `gcloud compute instance-groups managed list-instances <MIG_NAME> --region {region} --project {account}`
	gcRegionMIGErrors  = `gcloud compute instance-groups managed list-errors <MIG_NAME> --region {region} --project {account}`
	gcRegionMIGRestart = `gcloud compute instance-groups managed rolling-action restart <MIG_NAME> --region {region} --project {account}`
	gcRegionMIGWait    = `gcloud compute instance-groups managed wait-until <MIG_NAME> --stable --region {region} --project {account}`
	gcRegionMIGStop    = `gcloud compute instance-groups managed rolling-action stop-proactive-update <MIG_NAME> --region {region} --project {account}`
	gcFunctionDescribe = `gcloud functions describe <FUNCTION_NAME> --region {region} --project {account} --format="value(state,updateTime)"`
	gcFunctionLogs     = `gcloud functions logs read <FUNCTION_NAME> --gen2 --region {region} --project {account} --limit 50`

	// DNS.
	awsZoneBackup       = `aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> > <ZONE_BACKUP_FILE>`
	azZoneBackup        = `az network dns zone export --subscription {account} --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>`
	azRecordList        = `az network dns record-set list --subscription {account} --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"`
	azPrivateZoneBackup = `az network private-dns zone export --subscription {account} --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>`
	azPrivateRecordList = `az network private-dns record-set list --subscription {account} --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"`
	gcZoneBackup        = `gcloud dns record-sets export <ZONE_BACKUP_FILE> --zone <MANAGED_ZONE> --zone-file-format --project {account}`
	digAnswer           = `dig <RECORD_FQDN> <RECORD_TYPE> +short`

	// Backups taken before a resource is removed.
	awsRDSFinal        = `aws rds create-db-snapshot --region {region} --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <FINAL_SNAPSHOT_ID>`
	awsRDSFinalWait    = `aws rds wait db-snapshot-available --region {region} --db-snapshot-identifier <FINAL_SNAPSHOT_ID>`
	awsAuroraFinal     = `aws rds create-db-cluster-snapshot --region {region} --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>`
	awsAuroraFinalWait = `aws rds wait db-cluster-snapshot-available --region {region} --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>`
	azSQLCopy          = `az sql db copy --subscription {account} --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-server <BACKUP_SERVER_NAME> --dest-name <BACKUP_DATABASE_NAME>`
	pgDump             = `pg_dump --host <DB_HOST> --username <DB_USER> --format custom --file <DUMP_FILE> <DATABASE_NAME>`
	mysqlDump          = `mysqldump -h <DB_HOST> -u <DB_USER> -p --single-transaction --result-file=<DUMP_FILE> <DATABASE_NAME>`
	gcSQLExport        = `gcloud sql export sql <INSTANCE_NAME> gs://<BACKUP_BUCKET_NAME>/<DUMP_FILE> --database <DATABASE_NAME> --project {account}`
	awsS3Sync          = `aws s3 sync s3://<BUCKET_NAME> <BACKUP_DIR> --region {region}`
	azBlobDownloadAll  = `az storage blob download-batch --account-name <STORAGE_ACCOUNT_NAME> --source <CONTAINER_NAME> --destination <BACKUP_DIR> --auth-mode login`
	gcsDownloadAll     = `gcloud storage cp --recursive gs://<BUCKET_NAME> <BACKUP_DIR> --project {account}`
	awsECSExport       = `aws ecs describe-services --region {region} --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> > <CONFIG_BACKUP_FILE>`
	awsLambdaExport    = `aws lambda get-function --region {region} --function-name <FUNCTION_NAME> > <CONFIG_BACKUP_FILE>`
	awsASGExport       = `aws autoscaling describe-auto-scaling-groups --region {region} --auto-scaling-group-names <ASG_NAME> > <CONFIG_BACKUP_FILE>`
	awsEC2Image        = `aws ec2 create-image --region {region} --instance-id <INSTANCE_ID> --name <IMAGE_NAME>`
	awsEC2ImageWait    = `aws ec2 wait image-available --region {region} --image-ids <IMAGE_ID>`
	azVMDisks          = `az vm show --subscription {account} --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "storageProfile.{os:osDisk.name,data:dataDisks[].name}"`
	azWebExport        = `az webapp show --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONFIG_BACKUP_FILE>`
	azFuncExport       = `az functionapp show --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONFIG_BACKUP_FILE>`
	azWebSettings      = `az webapp config appsettings list --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <SETTINGS_BACKUP_FILE>`
	azWebConnections   = `az webapp config connection-string list --subscription {account} --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONNECTIONS_BACKUP_FILE>`
	azFuncSettings     = `az functionapp config appsettings list --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <SETTINGS_BACKUP_FILE>`
	azFuncConnections  = `az webapp config connection-string list --subscription {account} --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONNECTIONS_BACKUP_FILE>`
	azContainerExport  = `az containerapp show --subscription {account} --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --output yaml > <CONFIG_BACKUP_FILE>`
	gcVMImage          = `gcloud compute machine-images create <IMAGE_NAME> --source-instance <VM_NAME> --source-instance-zone <ZONE> --project {account}`
	gcRunExport        = `gcloud run services describe <SERVICE_NAME> --region {region} --project {account} --format=export > <CONFIG_BACKUP_FILE>`
)

var moreTemplates = []string{
	tfWorkspace, tfStatePull, tfStatePushForce, tfForceUnlock,
	localStateCopy, localStateRestore, localStateRollback, gitGrep,
	awsStateVersioning, awsStateCopy, awsStateVersions, awsStateGetVersion, awsStateRestore, awsStateRollback,
	awsStateDigestGet, awsStateDigestPut, azStateProps, azStateCopy, azStateVersions, azStateUndelete,
	azStateGetVersion, azStateRestore, azStateRollback, gcStateDescribe, gcStateCopy, gcStateVersions,
	gcStateDeleted, gcStateUndelete, gcStateGetVersion, gcStateRestore, gcStateRollback, awsDDBPITR,
	awsDDBBackup, awsDDBBackups, awsDDBRestorePITR, awsDDBRestoreBackup, awsDDBWait, awsDDBStatus,
	awsDocDBDescribe, awsDocDBSnapshot, awsDocDBSnapshots, awsDocDBRestorePITR, awsDocDBRestoreSnapshot, awsDocDBParameters, awsDocDBInstance,
	awsDocDBWait, awsDocDBStatus, awsNeptuneDescribe, awsNeptuneSnapshot, awsNeptuneSnapshots, awsNeptuneRestorePITR,
	awsNeptuneRestoreSnapshot, awsNeptuneInstance, awsNeptuneWait, awsNeptuneStatus, awsRedshiftSnapshots, awsRedshiftSnapshot,
	awsRedshiftSnapshotWait, awsRedshiftRestore, awsRedshiftWait, awsRedshiftStatus, awsCacheGroupSnapshots, awsCacheGroupSnapshot,
	awsCacheGroupRestore, awsCacheGroupWait, awsCacheGroupStatus, awsCacheSnapshots, awsCacheSnapshot, awsCacheRestore,
	awsCacheWait, awsCacheStatus, awsSearchDescribe, awsVolumeDescribe, awsVolumeSnapshot, awsVolumeSnapshotWait,
	awsVolumeSnapshots, awsVolumeCreate, awsVolumeWait, awsVolumeDetach, awsVolumeAttach, awsVolumeDetachNew, awsVolumeReattach,
	awsEFSPoints, awsEFSBackup, awsEFSBackupStatus, awsEFSMetadata, awsEFSRestore, awsEFSRestoreStatus,
	azCosmosShow, azCosmosRestorable, azCosmosRestore, azCosmosStatus, azDiskShow, azDiskSnapshot,
	azDiskSnapshots, azDiskCreate, azDiskDetach, azDiskAttach, azDiskDetachNew, azDiskReattach, azMIDatabases,
	azMIRestore, azMIStatus, azRedisShow, azRedisExport, azRedisImport, azRedisStatus,
	gcAlloyBackups, gcAlloyBackup, gcAlloyRestorePITR, gcAlloyRestoreBackup, gcAlloyInstance, gcAlloyStatus,
	bqList, bqSnapshot, bqRestore, bqShow, bqCopyOut, gcBigtableBackups,
	gcBigtableBackup, gcBigtableCopy, gcBigtableRestore, gcBigtableStatus, gcDiskDescribe, gcDiskSnapshot,
	gcDiskSnapshots, gcDiskCreate, gcDiskDetach, gcDiskAttach, gcDiskDetachNew, gcDiskReattach, gcFileBackups,
	gcFileBackup, gcFileRestore, gcFileStatus, gcFirestoreDescribe, gcFirestoreExport, gcFirestoreBackups,
	gcFirestoreClone, gcFirestoreRestore, gcFirestoreStatus, gcRedisDescribe, gcRedisExport, gcRedisCreate,
	gcRedisImport, gcRedisStatus, gcSpannerBackups, gcSpannerBackup, gcSpannerCopy, gcSpannerRestore,
	gcSpannerStatus, awsEKSDescribe, awsEKSKubeconfig, azAKSPower, azAKSCredentials, gcGKEStatus,
	gcGKECredentials, kubePods, kubeEvents, kubeDescribe, kubeLogs, kubeRestart,
	kubeStatus, awsECSEvents, awsECSStopped, awsECSTasks, awsLogsTail,
	awsLambdaState, awsASGActivities, awsASGInstances, awsEC2Status, awsEC2Console, awsLBState,
	awsTargetHealth, awsECSTaskDefinition, awsECSRestart, awsECSRevert, awsEC2Reboot, awsEC2Wait,
	awsEC2Stop, awsEC2Stopped, awsEC2Start, awsASGRefresh, awsASGRefreshStatus, awsASGRefreshCancel,
	azActivity, azWebShow, azWebLogs, azWebRestart, azWebStart, azFuncShow,
	azFuncRestart, azFuncStart, azContainerRevisions, azContainerLogs, azContainerRestart, azContainerActivate,
	azVMStatus, azVMBootLog, azVMRestart, azVMStart, azVMSSInstances, azVMSSRestart,
	azVMSSStart, gcRunRevisions, gcRunLogs, gcRunRestart, gcRunTraffic, gcRunLatest,
	gcVMStatus, gcVMSerial, gcVMReset, gcVMStart, gcMIGList, gcMIGErrors,
	gcMIGRestart, gcMIGWait, gcMIGStop, gcRegionMIGList, gcRegionMIGErrors, gcRegionMIGRestart,
	gcRegionMIGWait, gcRegionMIGStop, gcFunctionDescribe, gcFunctionLogs, awsZoneBackup, azZoneBackup,
	azRecordList, azPrivateZoneBackup, azPrivateRecordList, gcZoneBackup, digAnswer, awsRDSFinal,
	awsRDSFinalWait, awsAuroraFinal, awsAuroraFinalWait, azSQLCopy, pgDump, mysqlDump,
	gcSQLExport, awsS3Sync, azBlobDownloadAll, gcsDownloadAll, awsECSExport, awsLambdaExport,
	awsASGExport, awsEC2Image, awsEC2ImageWait, azVMDisks, azWebExport, azFuncExport,
	azContainerExport, gcVMImage, gcRunExport, azWebSettings, azWebConnections, azFuncSettings,
	azFuncConnections, awsVolumeDetachWait,
}

func init() {
	CommandTemplates = append(CommandTemplates, moreTemplates...)
	for k, v := range morePlaceholders {
		Placeholders[k] = v
	}
}

var morePlaceholders = map[string]string{ //nolint:gosec // G101: CLI placeholder descriptions, not credentials
	"<ALLOYDB_CLUSTER_ID>":            "ID of the live AlloyDB cluster.",
	"<ALLOYDB_INSTANCE_ID>":           "ID for the primary instance of the restored cluster.",
	"<AVAILABILITY_ZONE>":             "Availability zone for the new volume, the same as the instance that will use it.",
	"<BACKUP_ARN>":                    "ARN of the backup, from the backup list.",
	"<BACKUP_BUCKET_NAME>":            "Bucket for the export. It must not be one that is being removed.",
	"<BACKUP_CLUSTER_ID>":             "Cluster of the instance that keeps the backup copy.",
	"<BACKUP_DATABASE_NAME>":          "Name for the copy of the database.",
	"<BACKUP_DATASET_ID>":             "Dataset that keeps the copies. It must not be one that is being removed.",
	"<BACKUP_DIR>":                    "Local directory for the copy, with enough free space. Keep it private.",
	"<BACKUP_INSTANCE_ID>":            "Instance that keeps the backup copy. It must not be one that is being removed.",
	"<BACKUP_JOB_ID>":                 "Job ID that start-backup-job returned.",
	"<BACKUP_NAME>":                   "Name for the backup.",
	"<BACKUP_ROLE_ARN>":               "ARN of the IAM role AWS Backup uses.",
	"<BACKUP_SERVER_NAME>":            "SQL server that keeps the copy. It must not be one that is being removed.",
	"<BACKUP_VAULT_NAME>":             "Name of the backup vault.",
	"<BIGTABLE_CLUSTER_ID>":           "ID of the Bigtable cluster.",
	"<BIGTABLE_INSTANCE_ID>":          "ID of the Bigtable instance.",
	"<BLOB_CONTAINER_URL>":            "URL of the blob container for the export, without a SAS token.",
	"<CACHE_CLUSTER_ID>":              "ID of the live cache cluster.",
	"<CACHE_PARAMETER_GROUP>":         "Parameter group of the live cache. A restore that names none can get the default one.",
	"<CACHE_SUBNET_GROUP>":            "Cache subnet group of the live cache.",
	"<CAPACITY>":                      "Size of the file share, with its unit, such as 1TB.",
	"<CLUSTER_PARAMETER_GROUP>":       "Parameter group of the live data warehouse cluster.",
	"<CLUSTER_SUBNET_GROUP>":          "Subnet group of the live data warehouse cluster.",
	"<CONNECTIONS_BACKUP_FILE>":       "New file for the connection strings. It holds secrets: keep it private and out of the repository.",
	"<CONFIG_BACKUP_FILE>":            "File for the saved settings. It can hold environment variables: keep it private and out of the repository.",
	"<CONTAINER_APP_NAME>":            "Name of the container app.",
	"<COSMOS_ACCOUNT_NAME>":           "Name of the live Cosmos DB account.",
	"<CPU_COUNT>":                     "Number of vCPUs of the primary instance, the same as the live one.",
	"<DATABASE_ID>":                   "ID of the database.",
	"<DATABASE_RESOURCE_NAME>":        "Full name of the live database: projects/, the project ID, /databases/ and the database ID.",
	"<DATASET_ID>":                    "ID of the dataset.",
	"<DB_HOST>":                       "Host name of the database server.",
	"<DB_USER>":                       "Database user that may read every table. The tool asks for the password; never put it on the command line.",
	"<DEPLOYMENT_NAME>":               "Name of the Kubernetes deployment.",
	"<DESCRIPTION>":                   "A short description, in quotes.",
	"<DEVICE_NAME>":                   "Device name the volume had, such as /dev/sdf.",
	"<DISK_NAME>":                     "Name of the live disk.",
	"<DNS_ZONE_NAME>":                 "Name of the DNS zone, such as example.com.",
	"<DOMAIN_NAME>":                   "Name of the search domain.",
	"<DUMP_FILE>":                     "Name of the dump file. It must not exist yet.",
	"<EKS_CLUSTER_NAME>":              "Name of the EKS cluster.",
	"<EXPORT_BLOB_URL>":               "URL of the exported .rdb blob, without a SAS token.",
	"<EXPORT_PREFIX>":                 "Name prefix for the exported files.",
	"<FILESTORE_INSTANCE_ID>":         "ID of the live file server instance.",
	"<FILE_SYSTEM_ARN>":               "ARN of the file system.",
	"<FINAL_SNAPSHOT_ID>":             "Name for the last snapshot before removal.",
	"<FUNCTION_APP_NAME>":             "Name of the function app.",
	"<FUNCTION_NAME>":                 "Name of the function.",
	"<IMAGE_ID>":                      "ID of the image that create-image returned.",
	"<IMAGE_NAME>":                    "Name for the image. It must not exist yet.",
	"<INSTANCE_ID>":                   "ID of the virtual machine instance.",
	"<LOAD_BALANCER_ARN>":             "ARN of the load balancer.",
	"<LOCK_ID>":                       "The ID under Lock Info in the error message.",
	"<LOCK_TABLE>":                    "DynamoDB table the backend uses for locking.",
	"<LOG_GROUP_NAME>":                "Name of the log group the service writes to.",
	"<MANAGED_INSTANCE_NAME>":         "Name of the SQL managed instance.",
	"<MIG_NAME>":                      "Name of the managed instance group.",
	"<NAMESPACE>":                     "Kubernetes namespace of the service.",
	"<NEW_DISK_NAME>":                 "Name for the restored disk. It must not exist yet.",
	"<NEW_VOLUME_ID>":                 "ID of the volume that create-volume returned.",
	"<PLAN_FILE>":                     "File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards.",
	"<POD_NAME>":                      "Name of a failing pod, from the pod list.",
	"<PREVIOUS_TASK_DEFINITION>":      "Task definition revision to deploy, such as web:41.",
	"<RECORD_NAME>":                   "Name of the record inside the zone, such as www, or @ for the zone itself.",
	"<RECOVERY_POINT_ARN>":            "ARN of the recovery point to restore, from the list.",
	"<REDIS_NAME>":                    "Name of the live Redis instance.",
	"<REDSHIFT_CLUSTER_ID>":           "Identifier of the live data warehouse cluster.",
	"<REPLICATION_GROUP_ID>":          "ID of the live replication group.",
	"<RESOURCE_LOCATION>":             "Azure location of the resource, such as uksouth.",
	"<DISK_SKU>":                      "SKU of the old disk, such as Premium_LRS, from the first look at it.",
	"<DISK_TYPE>":                     "Type of the old disk, such as pd-ssd or pd-balanced, from the first look at it.",
	"<RESTART_LABEL>":                 "A new label value, such as the date and time in lower case.",
	"<RESTORED_CACHE_CLUSTER_ID>":     "ID for the restored cache cluster. It must not exist yet.",
	"<RESTORED_CLUSTER_ID>":           "ID for the restored cluster. It must not exist yet.",
	"<RESTORED_COSMOS_ACCOUNT_NAME>":  "Name for the restored account. It must not exist yet.",
	"<RESTORED_DATABASE_ID>":          "ID for the restored database. It must not exist yet.",
	"<RESTORED_FILESTORE_ID>":         "ID for the restored file server instance. It must not exist yet.",
	"<RESTORED_REDIS_NAME>":           "Name of the new Redis instance the data is loaded into. Never the live one: an import overwrites it.",
	"<RESTORED_REDSHIFT_CLUSTER_ID>":  "Identifier for the restored cluster. It must not exist yet.",
	"<RESTORED_REPLICATION_GROUP_ID>": "ID for the restored replication group. It must not exist yet.",
	"<RESTORED_TABLE_ID>":             "ID for the restored table. It must not exist yet.",
	"<RESTORED_TABLE_NAME>":           "Name for the restored table. It must not exist yet.",
	"<RESTORE_JOB_ID>":                "Job ID that start-restore-job returned.",
	"<RESTORE_METADATA_FILE>":         "JSON file with the restore metadata, edited from the recovery point's own.",
	"<RESTORE_TIME_MS>":               "Time to restore to, in milliseconds since 1970, inside the time travel window.",
	"<RETENTION>":                     "How long to keep the backup, such as 30d.",
	"<REVISION_NAME>":                 "Name of the revision, from the revision list.",
	"<SAFETY_SNAPSHOT_ID>":            "Name for the backup you take before changing anything. It must not exist yet.",
	"<SEARCH_NAME>":                   "The resource's name in the cloud, as applications would write it.",
	"<SETTINGS_BACKUP_FILE>":          "New file for the app settings. It can hold secrets: keep it private and out of the repository.",
	"<SHARE_NAME>":                    "Name of the file share.",
	"<SIZE_GB>":                       "Memory in GiB, the same as the live instance.",
	"<SNAPSHOT_TABLE_ID>":             "Name for the table snapshot. It must not exist yet.",
	"<SPANNER_INSTANCE_ID>":           "ID of the Spanner instance.",
	"<STATE_BUCKET>":                  "Bucket of the backend, from the backend block of the root module.",
	"<STATE_CONTAINER>":               "Blob container of the backend, from the backend block.",
	"<STATE_COPY_FILE>":               "New file for the copy of the current state. State holds secrets: keep it out of the repository and delete it afterwards.",
	"<STATE_DIGEST>":                  "The checksum the error message gives. When rolling back, the one you recorded.",
	"<STATE_KEY>":                     "Path of the state object: the key in the backend block. In a workspace other than default, the s3 backend puts `env:/<workspace>/` before it (unless `workspace_key_prefix` says otherwise) and the azurerm backend adds `env:<workspace>` after it.",
	"<STATE_PREFIX>":                  "The prefix in the backend block.",
	"<STATE_REGION>":                  "Region of the state bucket, from the backend block.",
	"<STATE_RESOURCE_GROUP>":          "Resource group of the state storage account.",
	"<STATE_STORAGE_ACCOUNT>":         "Storage account of the backend, from the backend block.",
	"<STATE_VERSION_FILE>":            "New file for the older state version. State holds secrets: delete it afterwards.",
	"<STATE_VERSION_ID>":              "The version to bring back, from the version list.",
	"<STATE_WORKSPACE>":               "Name of the workspace, as the workspace step prints it.",
	"<TABLE_ID>":                      "ID of the table.",
	"<TABLE_NAME>":                    "Name of the live table.",
	"<TARGET_GROUP_ARN>":              "ARN of the target group.",
	"<TASK_ARN>":                      "ARN of a stopped task, from the list.",
	"<TIER>":                          "Service tier, the same as the live instance, spelled as the create command takes it: such as basic-hdd for Filestore BASIC_HDD, or basic or standard for Memorystore (standard is STANDARD_HA).",
	"<VMSS_NAME>":                     "Name of the virtual machine scale set.",
	"<VM_NAME>":                       "Name of the virtual machine.",
	"<VOLUME_ID>":                     "ID of the live volume.",
	"<VOLUME_TYPE>":                   "Type of the live volume, such as gp3.",
	"<VPC_NETWORK>":                   "Name of the VPC network the live resource is in.",
	"<ZONE>":                          "Zone of the resource, such as europe-west2-a.",
	"<ZONE_BACKUP_FILE>":              "File for the copy of the zone's records.",
}
