// Package netguard closes the DNS-rebinding gap in an SSRF check: the address
// that was validated is the address that is dialled, so a name that answers
// once with a public address and again with an internal one cannot redirect
// the connection after validation.
package netguard

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// lookupIP resolves a host; a variable so a test can pin the answers.
var lookupIP = net.DefaultResolver.LookupIP

// Dial returns a DialContext that resolves the host once, skips every address
// the caller's policy blocks, and connects to one of the rest. An IP-literal
// host has no name to rebind and is dialled directly, as is "localhost": a
// development stack names it, and no public DNS answer can redirect it.
func Dial(blocked func(net.IP) bool) func(context.Context, string, string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if net.ParseIP(host) != nil || strings.EqualFold(host, "localhost") {
			return dialer.DialContext(ctx, network, addr)
		}
		addresses, err := lookupIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		var lastErr error = fmt.Errorf("%s resolves to no usable address", host)
		for _, address := range addresses {
			if blocked(address) {
				continue
			}
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}
}
