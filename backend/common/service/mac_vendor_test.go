package service

import "testing"

func TestLookupMACVendor(t *testing.T) {
	tests := []struct {
		name string
		mac  string
		want string
	}{
		{name: "colon separated", mac: "00:0C:29:88:38:D6", want: "VMware, Inc."},
		{name: "dash separated", mac: "00-0C-29-88-38-D6", want: "VMware, Inc."},
		{name: "lowercase", mac: "00:0c:29:88:38:d6", want: "VMware, Inc."},
		{name: "unregistered prefix", mac: "AA:BB:CC:DD:EE:01", want: ""},
		{name: "empty", mac: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lookupMACVendor(tt.mac); got != tt.want {
				t.Fatalf("lookupMACVendor(%q) = %q, want %q", tt.mac, got, tt.want)
			}
		})
	}
}
