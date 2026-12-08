//go:build linux

package dns

import (
	"net"
	"syscall"
	"time"
)

// localDNSDialer returns a dialer bound to the interface whose own network
// contains server, so a query to a DNS server on a directly connected network
// leaves through that interface even when a tunnel route covers the address.
// Returns nil when no connected network contains server.
func localDNSDialer(server string, timeout time.Duration) *net.Dialer {
	host, _, err := net.SplitHostPort(server)
	if err != nil {
		host = server
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return nil
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || !ipNet.Contains(ip) {
				continue
			}
			name := iface.Name
			return &net.Dialer{
				Timeout: timeout,
				Control: func(_, _ string, c syscall.RawConn) error {
					var bindErr error
					if err := c.Control(func(fd uintptr) {
						bindErr = syscall.BindToDevice(int(fd), name)
					}); err != nil {
						return err
					}
					return bindErr
				},
			}
		}
	}
	return nil
}
