package main

import (
	"net"
	"testing"
)

func TestChooseLAN(t *testing.T) {
	home := adapter{net.ParseIP("192.168.0.220"), "Wi-Fi", true, 30}
	other := adapter{net.ParseIP("172.19.0.1"), "Ethernet", false, 1}
	vpn := adapter{net.ParseIP("192.168.5.1"), "VPN", true, 1}
	if chooseLAN([]adapter{other, vpn, home}) != "192.168.0.220" {
		t.Fatal("wrong network")
	}
	other.gateway = true
	if chooseLAN([]adapter{other}) != "172.19.0.1" {
		t.Fatal("private LAN")
	}
	if chooseLAN([]adapter{{ip: net.ParseIP("8.8.8.8")}}) != "" {
		t.Fatal("public")
	}
}
