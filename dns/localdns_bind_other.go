//go:build !linux

package dns

import (
	"net"
	"time"
)

func localDNSDialer(string, time.Duration) *net.Dialer { return nil }
