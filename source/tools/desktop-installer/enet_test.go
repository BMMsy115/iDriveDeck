package main

import (
	"net"
	"net/netip"
	"testing"
)

func TestLocalAdapterMayUseTheLinkLocalEdge(t *testing.T) {
	for _, local := range []string{"169.254.255.232", "169.254.0.7", "169.254.30.82", "192.168.16.20"} {
		if _, err := peerIP(local); err != nil {
			t.Fatalf("%s should be accepted as the computer's adapter: %v", local, err)
		}
	}
	for _, local := range []string{"169.254.255.255", "169.254.0.0", "8.8.8.8", "127.0.0.1", "fe80::1"} {
		if _, err := peerIP(local); err == nil {
			t.Fatalf("%s should be refused", local)
		}
	}
	// Gateway and head-unit addresses keep the stricter rule.
	if _, err := usableIP("169.254.255.232"); err == nil {
		t.Fatal("an edge address should stay unusable as a gateway")
	}
}

func TestEdgeAdapterReachesAnEdgeHeadUnit(t *testing.T) {
	_, network, _ := net.ParseCIDR("169.254.0.0/16")
	adapter := &net.IPNet{IP: net.ParseIP("169.254.255.232"), Mask: network.Mask}
	got, err := onLinkLocal(netip.MustParseAddr("169.254.255.103"), "", []net.Addr{adapter})
	if err != nil || got != "169.254.255.232" {
		t.Fatalf("got %q, %v", got, err)
	}
}
