//go:build linux && !android

package dns

import (
	"net"
	"syscall"
)

func bindToInterface(iface *net.Interface, _ bool) func(string, string, syscall.RawConn) error {
	name := iface.Name
	return func(_, _ string, c syscall.RawConn) error {
		var bindErr error
		if err := c.Control(func(fd uintptr) {
			bindErr = syscall.BindToDevice(int(fd), name)
		}); err != nil {
			return err
		}
		return bindErr
	}
}
