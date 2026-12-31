package model

import "testing"

func TestListenerBindings(t *testing.T) {
	for _, test := range []struct {
		address string
		network bool
		url     string
	}{
		{"127.0.0.1", false, "http://127.0.0.1:5173/"},
		{"127.0.0.2", false, ""},
		{"::1", false, "http://[::1]:5173/"},
		{"::ffff:127.0.0.1", false, ""},
		{"0.0.0.0", true, "http://127.0.0.1:5173/"},
		{"::", true, "http://[::1]:5173/"},
		{"192.168.1.4", true, ""},
		{"fe80::1%en0", true, ""},
		{"example.org", false, ""},
	} {
		target := Target{Web: true, Endpoints: []Endpoint{
			{"tcp", "::", 4100}, {"tcp", test.address, 5173},
		}}
		if target.NetworkBound(5173) != test.network || target.WebURL(5173) != test.url {
			t.Errorf("%s: network=%t url=%q", test.address, target.NetworkBound(5173), target.WebURL(5173))
		}
		if target.CopyAddress(4100) != "http://[::1]:4100/" || target.CopyAddress(1234) != "" {
			t.Fatal("wrong port for copy")
		}
		target.Web = false
		if target.WebURL(4100) != "" || target.CopyAddress(4100) != "[::]:4100" {
			t.Fatal("non-web listener treated as HTTP")
		}
	}
}

func TestMultipleBindings(t *testing.T) {
	target := Target{Web: true, Endpoints: []Endpoint{
		{"tcp", "127.0.0.1", 80}, {"tcp", "::", 80}, {"tcp", "::1", 443},
	}}
	if !target.NetworkBound(80) || target.NetworkBound(443) || target.CopyAddress(80) != "http://127.0.0.1:80/" {
		t.Fatal(target)
	}
}
