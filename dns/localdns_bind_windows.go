//go:build windows

package dns

import (
	"encoding/binary"
	"net"
	"syscall"

	"golang.org/x/sys/windows"
)

// IP_UNICAST_IF and IPV6_UNICAST_IF from ws2ipdef.h.
const (
	ipUnicastIf   = 31
	ipv6UnicastIf = 31
)

func bindToInterface(iface *net.Interface, ipv6 bool) func(string, string, syscall.RawConn) error {
	level, opt, value := int32(windows.IPPROTO_IPV6), int32(ipv6UnicastIf), uint32(iface.Index)
	if !ipv6 {
		// IP_UNICAST_IF takes the index in network byte order.
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(iface.Index))
		level, opt, value = windows.IPPROTO_IP, ipUnicastIf, binary.NativeEndian.Uint32(b[:])
	}
	return func(_, _ string, c syscall.RawConn) error {
		var bindErr error
		if err := c.Control(func(fd uintptr) {
			bindErr = windows.SetsockoptInt(windows.Handle(fd), int(level), int(opt), int(value))
		}); err != nil {
			return err
		}
		return bindErr
	}
}
