package mail

import (
	"net/netip"
	"testing"
)

func TestPublicAddressesOnly(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.5", "192.168.1.1", "172.16.0.1", "169.254.169.254", "100.64.0.1", "::1", "fd00::1", "::ffff:10.0.0.1", "0.0.0.0"} {
		t.Run(raw, func(t *testing.T) {
			if PublicAddressesOnly(netip.MustParseAddr(raw)) {
				t.Fatalf("%s should be refused", raw)
			}
		})
	}

	for _, raw := range []string{"142.250.80.5", "2607:f8b0:4004:c1b::6c"} {
		t.Run(raw, func(t *testing.T) {
			if !PublicAddressesOnly(netip.MustParseAddr(raw)) {
				t.Fatalf("%s should be allowed", raw)
			}
		})
	}
}
