package main

import (
	"net"
	"strings"
)

type adapter struct {
	ip      net.IP
	name    string
	gateway bool
	metric  uint32
}

func chooseLAN(all []adapter) string {
	var best adapter
	bestScore := -1
	for _, a := range all {
		ip := a.ip.To4()
		if ip == nil || !ip.IsPrivate() {
			continue
		}
		virtual := false
		for _, part := range []string{"virtual", "vpn", "docker", "wsl", "hyper-v", "vethernet", "tap-windows", "wireguard", "tailscale", "zerotier", "vmware", "hamachi", "wintun"} {
			if strings.Contains(strings.ToLower(a.name), part) {
				virtual = true
				break
			}
		}
		if virtual && !a.gateway {
			continue
		}
		score := 0
		if !virtual {
			score += 4
		}
		if a.gateway {
			score += 2
		}
		if ip[0] == 192 && ip[1] == 168 {
			score++
		}
		if score > bestScore || score == bestScore && a.metric < best.metric {
			best = a
			bestScore = score
		}
	}
	if bestScore < 0 {
		return ""
	}
	return best.ip.String()
}
