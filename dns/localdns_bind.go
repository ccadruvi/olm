package dns

import (
	"net"
	"time"
)

// localDNSDialer returns a dialer bound to the interface whose own network
// contains server, so a query to a DNS server on a directly connected network
// leaves through that interface even when a tunnel route covers the address.
// Returns nil when no connected network contains server or the platform
// cannot bind a socket to an interface.
func localDNSDialer(server string, timeout time.Duration) *net.Dialer {
	host, _, err := net.SplitHostPort(server)
	if err != nil {
		host = server
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return nil
	}
	iface := connectedInterface(ip)
	if iface == nil {
		return nil
	}
	control := bindToInterface(iface, ip.To4() == nil)
	if control == nil {
		return nil
	}
	return &net.Dialer{Timeout: timeout, Control: control}
}

// connectedInterface returns the up, non-loopback interface with an address
// whose network contains ip.
func connectedInterface(ip net.IP) *net.Interface {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for i := range ifaces {
		iface := &ifaces[i]
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok && ipNet.Contains(ip) {
				return iface
			}
		}
	}
	return nil
}
