package mail

import "net/netip"

var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("fc00::/7"),
}

type AddressPolicy func(addr netip.Addr) bool

func PublicAddressesOnly(addr netip.Addr) bool {
	addr = addr.Unmap()

	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() || addr.IsInterfaceLocalMulticast() {
		return false
	}

	for _, blocked := range nonPublicPrefixes {
		if blocked.Contains(addr) {
			return false
		}
	}

	return true
}

func AnyAddress(netip.Addr) bool {
	return true
}
