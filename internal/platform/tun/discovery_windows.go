//go:build windows

package tun

import (
	"errors"
	"github.com/xzcode/network-core-ex/pkg/protocol"
	"net/netip"
	"strconv"
)

// Windows Wintun is an IPv4 L3 adapter, not a transparent Ethernet bridge.
// Only the room's directed /24 broadcast is eligible. Never redirect
// 255.255.255.255, multicast, IPX, or the physical LAN.
func ValidateDiscovery(local netip.Addr, rules []protocol.DiscoveryRule) error {
	if len(rules) == 0 {
		return nil
	}
	if !local.Is4() {
		return errors.New("IPv4 discovery required")
	}
	b := local.As4()
	b[3] = 255
	broadcast := netip.AddrFrom4(b)
	for _, r := range rules {
		if r.Destination != broadcast.String() || r.Port == 0 {
			return errors.New("Windows discovery requires the room directed broadcast")
		}
	}
	return nil
}
func roomTargets(local netip.Addr) []netip.Addr {
	b := local.As4()
	targets := make([]netip.Addr, 0, 256)
	for i := 0; i < 256; i++ {
		b[3] = byte(i)
		targets = append(targets, netip.AddrFrom4(b))
	}
	return targets
}
func PreflightDiscovery(name string, local netip.Addr, rules []protocol.DiscoveryRule) error {
	if len(rules) == 0 {
		return nil
	}
	if e := ValidateDiscovery(local, rules); e != nil {
		return e
	}
	return PreflightRoomNetwork(name, local)
}

// PreflightRoomNetwork checks every address in the dedicated room subnet,
// not merely the current peer IPs. It does not enable discovery.
func PreflightRoomNetwork(name string, local netip.Addr) error {
	if !local.Is4() {
		return errors.New("IPv4 connected room required")
	}
	return winOverlap(0, roomTargets(local))
}
func ConfigureDiscovery(name string, local netip.Addr, rules []protocol.DiscoveryRule) error {
	if len(rules) == 0 {
		return nil
	}
	if e := ValidateDiscovery(local, rules); e != nil {
		return e
	}
	return ConfigureRoomNetwork(name, local)
}

// ConfigureRoomNetwork changes only the prefix of our already-owned address.
// A connected subnet is an OS route, not a grant to arbitrary room members.
func ConfigureRoomNetwork(name string, local netip.Addr) error {
	if !local.Is4() {
		return errors.New("IPv4 connected room required")
	}
	winOwned.Lock()
	owned, ok := winOwned.m[name]
	winOwned.Unlock()
	if !ok || owned.address != local.String() {
		return errors.New("room interface not owned by engine")
	}
	if e := winOverlap(owned.index, roomTargets(local)); e != nil {
		return e
	}
	// A /24 address gives Windows an on-link route for this dedicated
	// room subnet. The
	// existing WireGuard/guard peers still enforce exact /32 authorization.
	_, e := ps("Set-NetIPAddress -InterfaceIndex " + strconv.Itoa(owned.index) + " -IPAddress '" + local.String() + "' -PrefixLength 24 -AddressFamily IPv4 -PolicyStore ActiveStore")
	return e
}
