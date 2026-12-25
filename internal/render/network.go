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

var networkSections = []struct {
	heading string
	types   []string
}{
	{"Networks", []string{"aws_vpc", "aws_default_vpc", "azurerm_virtual_network", "azurerm_virtual_wan", "azurerm_virtual_hub", "google_compute_network"}},
	{"Subnets", []string{"aws_subnet", "aws_default_subnet", "azurerm_subnet", "google_compute_subnetwork"}},
	{"Routes", []string{"aws_route_table", "aws_default_route_table", "aws_route", "azurerm_route_table", "azurerm_route", "google_compute_route", "google_compute_router"}},
	{"Peering and transit", []string{"aws_vpc_peering_connection", "aws_vpc_peering_connection_accepter", "aws_ec2_transit_gateway", "aws_ec2_transit_gateway_vpc_attachment", "azurerm_virtual_network_peering", "azurerm_virtual_hub_connection", "google_compute_network_peering"}},
	{"Gateways", []string{
		"aws_internet_gateway", "aws_egress_only_internet_gateway", "aws_nat_gateway", "aws_vpn_gateway", "aws_customer_gateway",
		"aws_vpn_connection", "aws_dx_gateway", "azurerm_nat_gateway", "azurerm_virtual_network_gateway", "azurerm_local_network_gateway",
		"azurerm_application_gateway", "azurerm_firewall", "google_compute_router_nat", "google_compute_vpn_gateway",
		"google_compute_ha_vpn_gateway", "google_compute_vpn_tunnel",
	}},
	{"Private endpoints", []string{"aws_vpc_endpoint", "aws_vpc_endpoint_service", "azurerm_private_endpoint", "azurerm_private_link_service", "google_service_networking_connection", "google_vpc_access_connector", "google_compute_service_attachment"}},
	{"DNS zones", []string{"aws_route53_zone", "azurerm_dns_zone", "azurerm_private_dns_zone", "google_dns_managed_zone"}},
}

var networkCommands = []command{
	{[]string{"aws_vpc", "aws_default_vpc"}, runbook.AWSVPCs},
	{[]string{"aws_subnet", "aws_default_subnet"}, runbook.AWSSubnets},
	{[]string{"aws_route_table", "aws_default_route_table", "aws_route"}, runbook.AWSRouteTables},
	{[]string{"aws_vpc_peering_connection", "aws_vpc_peering_connection_accepter"}, runbook.AWSPeerings},
	{[]string{"aws_ec2_transit_gateway", "aws_ec2_transit_gateway_vpc_attachment"}, runbook.AWSTransit},
	{[]string{"aws_nat_gateway"}, runbook.AWSNATGateways},
	{[]string{"aws_vpn_gateway", "aws_customer_gateway", "aws_vpn_connection"}, runbook.AWSVPNs},
	{[]string{"aws_vpc_endpoint"}, runbook.AWSEndpoints},
	{[]string{"aws_route53_zone"}, runbook.AWSZones},
	{[]string{"azurerm_virtual_network"}, runbook.AzureVNets},
	{[]string{"azurerm_subnet"}, runbook.AzureSubnets},
	{[]string{"azurerm_route_table", "azurerm_route"}, runbook.AzureRouteTables},
	{[]string{"azurerm_virtual_network_peering"}, runbook.AzurePeerings},
	{[]string{"azurerm_nat_gateway"}, runbook.AzureNATGateways},
	{[]string{"azurerm_virtual_network_gateway"}, runbook.AzureVNetGateways},
	{[]string{"azurerm_private_endpoint"}, runbook.AzureEndpoints},
	{[]string{"azurerm_dns_zone"}, runbook.AzureDNSZones},
	{[]string{"azurerm_private_dns_zone"}, runbook.AzurePrivateZones},
	{[]string{"google_compute_network"}, runbook.GoogleNetworks},
	{[]string{"google_compute_subnetwork"}, runbook.GoogleSubnets},
	{[]string{"google_compute_route"}, runbook.GoogleRoutes},
	{[]string{"google_compute_network_peering"}, runbook.GooglePeerings},
	{[]string{"google_compute_router", "google_compute_router_nat"}, runbook.GoogleRouters},
	{[]string{"google_compute_vpn_tunnel", "google_compute_vpn_gateway", "google_compute_ha_vpn_gateway"}, runbook.GoogleVPNs},
	{[]string{"google_compute_network", "google_service_networking_connection"}, runbook.GoogleAddresses},
	{[]string{"google_compute_service_attachment"}, runbook.GoogleForwarding},
	{[]string{"google_dns_managed_zone"}, runbook.GoogleDNSZones},
}

func (h *handbook) network() string {
	var b strings.Builder
	var types []string
	for _, s := range networkSections {
		if rs := h.ofTypes(s.types...); len(rs) > 0 {
			fmt.Fprintf(&b, "## %s\n\n", s.heading)
			h.resourceTable(&b, rs)
			types = slices.Concat(types, s.types)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	if lines := commandsFor(h.ofTypes(types...), networkCommands); len(lines) > 0 {
		b.WriteString("## Address ranges and live settings\n\nThe documents hold no address range. These commands only read.\n\n")
		shellBlock(&b, lines)
	}
	env := md.Code(h.env.Name)
	return withValues(fmt.Sprintf("# Network: %s\n\nThe network resources the code of %s declares, each with what refers to it in the code.\n\n%s", env, env, b.String()))
}
