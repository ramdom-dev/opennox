//go:build !darwin && !linux

package netstr

import (
	"net"
	"net/netip"
)

func enableRecvTime(*net.UDPConn) {}

func readUDP(uc *net.UDPConn, buf []byte) (int, netip.AddrPort, error) {
	n, src, err := uc.ReadFrom(buf)
	return n, GetAddr(src), err
}
