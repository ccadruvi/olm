//go:build darwin && !ios

package dns

import (
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

func bindToInterface(iface *net.Interface, ipv6 bool) func(string, string, syscall.RawConn) error {
	index := iface.Index
	level, opt := unix.IPPROTO_IP, unix.IP_BOUND_IF
	if ipv6 {
		level, opt = unix.IPPROTO_IPV6, unix.IPV6_BOUND_IF
	}
	return func(_, _ string, c syscall.RawConn) error {
		var bindErr error
		if err := c.Control(func(fd uintptr) {
			bindErr = unix.SetsockoptInt(int(fd), level, opt, index)
		}); err != nil {
			return err
		}
		return bindErr
	}
}
