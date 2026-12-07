//go:build darwin || linux

package netstr

import (
	"net"
	"net/netip"
	"syscall"
	"unsafe"
)

// recvOOB is a stack buffer for one SCM_TIMESTAMP control message. The int64 field keeps it aligned.
type recvOOB struct {
	_   [0]int64
	buf [48]byte
}

// enableRecvTime asks the kernel to stamp each received packet with its arrival time.
func enableRecvTime(c *net.UDPConn) {
	rc, err := c.SyscallConn()
	if err != nil {
		return
	}
	_ = rc.Control(func(fd uintptr) {
		_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_TIMESTAMP, 1)
	})
}

// parseRecvTime returns the arrival time (a timeval, microseconds) from the control data, or zero time if there is none.
func parseRecvTime(oob []byte) syscall.Timeval {
	var tv syscall.Timeval
	if len(oob) < syscall.SizeofCmsghdr {
		return tv
	}
	h := (*syscall.Cmsghdr)(unsafe.Pointer(&oob[0]))
	data := oob[syscall.CmsgLen(0):]
	if h.Level != syscall.SOL_SOCKET || h.Type != syscall.SCM_TIMESTAMP || len(data) < int(unsafe.Sizeof(tv)) {
		return tv
	}
	return *(*syscall.Timeval)(unsafe.Pointer(&data[0]))
}

func readUDP(uc *net.UDPConn, buf []byte) (int, netip.AddrPort, error) {
	var oob recvOOB
	n, oobn, _, ap, err := uc.ReadMsgUDPAddrPort(buf, oob.buf[:])
	if err != nil {
		lastRecv.Store(0)
		return n, ap, err
	}
	tv := parseRecvTime(oob.buf[:oobn])
	if tv.Sec == 0 && tv.Usec == 0 {
		lastRecv.Store(0)
	} else {
		lastRecv.Store(syscall.TimevalToNsec(tv))
	}
	return n, ap, nil
}
