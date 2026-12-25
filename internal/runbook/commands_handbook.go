// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import "github.com/arkwarden-io/arkwarden-runbooks/internal/estate"

// Commands of the handbook pages (delivery, access, monitoring, network and
// maintenance). Apart from TFInit, TFPlanOut and TFApplyPlan, which change the
// estate on purpose, each only reads.
const (
	TFInit       = `terraform -chdir={root} init`
	TFPlanOut    = `terraform -chdir={root} plan -out=<PLAN_FILE>`
	TFPlanOutVar = `terraform -chdir={root} plan -var-file=<VAR_FILE> -out=<PLAN_FILE>`
	TFApplyPlan  = `terraform -chdir={root} apply <PLAN_FILE>`
	TFProviders  = `terraform -chdir={root} providers`
	TFStateList  = `terraform -chdir={root} state list`
	// TFDrift is the plan the restore procedures already run.
	TFDrift = tfPlanExitcode

	// Network: what exists, with the address ranges the documents do not hold.
	AWSVPCs           = `aws ec2 describe-vpcs --region {region} --query "Vpcs[].{id:VpcId,range:CidrBlock,name:Tags[?Key=='Name']|[0].Value}" --output table`
	AWSSubnets        = `aws ec2 describe-subnets --region {region} --query "Subnets[].{id:SubnetId,vpc:VpcId,zone:AvailabilityZone,range:CidrBlock}" --output table`
	AWSRouteTables    = `aws ec2 describe-route-tables --region {region} --query "RouteTables[].{id:RouteTableId,vpc:VpcId,routes:Routes[].[DestinationCidrBlock,GatewayId,NatGatewayId]}" --output json`
	AWSPeerings       = `aws ec2 describe-vpc-peering-connections --region {region} --query "VpcPeeringConnections[].{id:VpcPeeringConnectionId,from:RequesterVpcInfo.CidrBlock,to:AccepterVpcInfo.CidrBlock,status:Status.Code}" --output table`
	AWSTransit        = `aws ec2 describe-transit-gateway-attachments --region {region} --output table`
	AWSNATGateways    = `aws ec2 describe-nat-gateways --region {region} --query "NatGateways[].{id:NatGatewayId,subnet:SubnetId,state:State,public:NatGatewayAddresses[0].PublicIp}" --output table`
	AWSVPNs           = `aws ec2 describe-vpn-connections --region {region} --query "VpnConnections[].{id:VpnConnectionId,state:State}" --output table`
	AWSEndpoints      = `aws ec2 describe-vpc-endpoints --region {region} --query "VpcEndpoints[].{id:VpcEndpointId,vpc:VpcId,service:ServiceName,state:State}" --output table`
	AWSZones          = `aws route53 list-hosted-zones --output table`
	AzureVNets        = `az network vnet list --subscription {account} --query "[].{name:name,group:resourceGroup,ranges:addressSpace.addressPrefixes}" --output yaml`
	AzureSubnets      = `az network vnet subnet list --subscription {account} --resource-group <RESOURCE_GROUP> --vnet-name <VNET_NAME> --output table`
	AzureRouteTables  = `az network route-table list --subscription {account} --resource-group <RESOURCE_GROUP> --output table`
	AzurePeerings     = `az network vnet peering list --subscription {account} --resource-group <RESOURCE_GROUP> --vnet-name <VNET_NAME> --output table`
	AzureNATGateways  = `az network nat gateway list --subscription {account} --output table`
	AzureVNetGateways = `az network vnet-gateway list --subscription {account} --resource-group <RESOURCE_GROUP> --output table`
	AzureEndpoints    = `az network private-endpoint list --subscription {account} --output table`
	AzureDNSZones     = `az network dns zone list --subscription {account} --output table`
	AzurePrivateZones = `az network private-dns zone list --subscription {account} --output table`
	GoogleNetworks    = `gcloud compute networks list --project {account}`
	GoogleSubnets     = `gcloud compute networks subnets list --project {account}`
	GoogleRoutes      = `gcloud compute routes list --project {account}`
	GooglePeerings    = `gcloud compute networks peerings list --project {account}`
	GoogleRouters     = `gcloud compute routers list --project {account}`
	GoogleVPNs        = `gcloud compute vpn-tunnels list --project {account}`
	GoogleAddresses   = `gcloud compute addresses list --project {account}`
	GoogleForwarding  = `gcloud compute forwarding-rules list --project {account}`
	GoogleDNSZones    = `gcloud dns managed-zones list --project {account}`

	// Access.
	AWSRoles          = `aws iam list-roles --query "Roles[].{name:RoleName,created:CreateDate}" --output table`
	AWSRoleLastUsed   = `aws iam get-role --role-name <ROLE_NAME> --query Role.RoleLastUsed`
	AWSAccessKeys     = `aws iam list-access-keys --user-name <USER_NAME> --output table`
	AWSSecrets        = `aws secretsmanager list-secrets --region {region} --query "SecretList[].{name:Name,rotation:RotationEnabled,lastRotated:LastRotatedDate}" --output table`
	AWSCertificates   = `aws acm list-certificates --region {region} --query "CertificateSummaryList[].{domain:DomainName,expires:NotAfter,status:Status}" --output table`
	AzureRoleGrants   = `az role assignment list --all --subscription {account} --query "[].{who:principalName,role:roleDefinitionName,scope:scope}" --output table`
	AzureAppSecrets   = `az ad app credential list --id <APPLICATION_ID> --output table`                                                           //nolint:gosec // G101: a command, not a credential
	AzureSecrets      = `az keyvault secret list --vault-name <KEY_VAULT_NAME> --query "[].{name:name,expires:attributes.expires}" --output table` //nolint:gosec // G101: a command, not a credential
	AzureCertificates = `az keyvault certificate list --vault-name <KEY_VAULT_NAME> --query "[].{name:name,expires:attributes.expires}" --output table`
	GoogleRoleGrants  = `gcloud projects get-iam-policy {account}`
	GoogleSAKeys      = `gcloud iam service-accounts keys list --iam-account <SERVICE_ACCOUNT_EMAIL> --project {account}`
	GoogleSecrets     = `gcloud secrets list --project {account}`
	GoogleSSLCerts    = `gcloud compute ssl-certificates list --project {account}`
	GoogleCMCerts     = `gcloud certificate-manager certificates list --project {account}`

	// Monitoring.
	AWSAlarmStates = `aws cloudwatch describe-alarms --region {region} --query "MetricAlarms[].{name:AlarmName,state:StateValue,actions:AlarmActions}" --output table`
	AWSLogKeptEver = `aws logs describe-log-groups --region {region} --query "logGroups[?retentionInDays==null].logGroupName" --output table`
	AzureAlerts    = `az monitor metrics alert list --subscription {account} --output table`
	AzureLogStores = `az monitor log-analytics workspace list --subscription {account} --query "[].{name:name,days:retentionInDays}" --output table`
	GoogleAlerts   = `gcloud monitoring policies list --project {account}`
	GoogleLogStore = `gcloud logging buckets list --project {account}`
)

// HandbookTemplates are the templates above that the runbooks do not use
// themselves.
var HandbookTemplates = []string{
	TFInit, TFPlanOut, TFPlanOutVar, TFApplyPlan, TFProviders, TFStateList,
	AWSVPCs, AWSSubnets, AWSRouteTables, AWSPeerings, AWSTransit, AWSNATGateways, AWSVPNs, AWSEndpoints, AWSZones,
	AzureVNets, AzureSubnets, AzureRouteTables, AzurePeerings, AzureNATGateways, AzureVNetGateways, AzureEndpoints,
	AzureDNSZones, AzurePrivateZones,
	GoogleNetworks, GoogleSubnets, GoogleRoutes, GooglePeerings, GoogleRouters, GoogleVPNs, GoogleAddresses,
	GoogleForwarding, GoogleDNSZones,
	AWSRoles, AWSRoleLastUsed, AWSAccessKeys, AWSSecrets, AWSCertificates, AzureRoleGrants, AzureAppSecrets,
	AzureSecrets, AzureCertificates, GoogleRoleGrants, GoogleSAKeys, GoogleSecrets, GoogleSSLCerts, GoogleCMCerts,
	AWSAlarmStates, AWSLogKeptEver, AzureAlerts, AzureLogStores, GoogleAlerts, GoogleLogStore,
}

func init() {
	CommandTemplates = append(CommandTemplates, HandbookTemplates...)
	for name, meaning := range map[string]string{
		"<PLAN_FILE>":             "Path of the saved plan. It can hold secrets: keep it out of the repository and delete it after the apply.",
		"<VAR_FILE>":              "The variable file of this environment.",
		"<VNET_NAME>":             "Name of the virtual network.",
		"<ROLE_NAME>":             "Name of the IAM role.",
		"<USER_NAME>":             "Name of the IAM user.",
		"<APPLICATION_ID>":        "Application (client) ID of the Entra application.",
		"<SERVICE_ACCOUNT_EMAIL>": "Email address of the service account.",
	} {
		Placeholders[name] = meaning
	}
}

// Fill writes a command template for one resource, or for a root module when
// the resource carries only Root.
func Fill(tpl string, r estate.Resource) string { return fill(tpl, r) }
