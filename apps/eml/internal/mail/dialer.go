package mail

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"syscall"
	"time"
)

var ErrAddressNotAllowed = errors.New("address is not public")

func NewDialer(policy AddressPolicy, timeout time.Duration) *net.Dialer {
	return &net.Dialer{
		Timeout: timeout,
		ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("parse %s: %w", address, err)
			}

			if !policy(addrPort.Addr()) {
				return fmt.Errorf("%w: %s", ErrAddressNotAllowed, addrPort.Addr())
			}

			return nil
		},
	}
}
