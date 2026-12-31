package model

import (
	"net/netip"
	"strconv"
)

// NetworkBound describes the bind address, not firewall reachability.
// A single process can have a different binding on each port.
func (t Target) NetworkBound(port int) bool {
	for _, e := range t.Endpoints {
		if e.Port == port {
			if ip, err := netip.ParseAddr(e.Address); err == nil && !ip.Unmap().IsLoopback() {
				return true
			}
		}
	}
	return false
}

// WebURL mirrors the Mac inspector. Never navigate to a wildcard or a
// nonlocal address, or infer HTTP from a port number alone.
func (t Target) WebURL(port int) string {
	if !t.Web || port < 1 || port > 65535 {
		return ""
	}
	for _, e := range t.Endpoints {
		if e.Port != port {
			continue
		}
		switch e.Address {
		case "127.0.0.1", "0.0.0.0":
			return "http://127.0.0.1:" + strconv.Itoa(port) + "/"
		case "::1", "::":
			return "http://[::1]:" + strconv.Itoa(port) + "/"
		}
	}
	return ""
}

func (t Target) CopyAddress(port int) string {
	if url := t.WebURL(port); url != "" {
		return url
	}
	for _, e := range t.Endpoints {
		if e.Port == port {
			return e.String()
		}
	}
	return ""
}
