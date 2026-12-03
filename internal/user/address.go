package user

import "net/netip"

// AddressKey is the IPv4 address, or the /64 an IPv6 address belongs to, which a single home or server usually gets
// whole. It is the address sign-in locks are kept by.
func AddressKey(a netip.Addr) string {
	a = a.Unmap()
	if a.Is4() {
		return a.String()
	}
	p, _ := a.WithZone("").Prefix(64)
	return p.String()
}
