//go:build !(linux && !android) && !(darwin && !ios) && !windows

package dns

import (
	"net"
	"syscall"
)

func bindToInterface(*net.Interface, bool) func(string, string, syscall.RawConn) error {
	return nil
}
