//go:build !windows

package tun

import (
	"errors"
	"net/netip"
)

func PreflightRoomNetwork(name string, local netip.Addr) error {
	return errors.New("connected Windows room unsupported on this platform")
}

func ConfigureRoomNetwork(name string, local netip.Addr) error {
	return errors.New("connected Windows room unsupported on this platform")
}
