package netguard

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func stubResolver(t *testing.T, addresses ...string) {
	t.Helper()
	previous := lookupIP
	lookupIP = func(context.Context, string, string) ([]net.IP, error) {
		var ips []net.IP
		for _, address := range addresses {
			ips = append(ips, net.ParseIP(address))
		}
		return ips, nil
	}
	t.Cleanup(func() { lookupIP = previous })
}

func TestDialRefusesAnAddressThePolicyBlocks(t *testing.T) {
	stubResolver(t, "127.0.0.1")
	dial := Dial(func(ip net.IP) bool { return ip.IsLoopback() })

	if _, err := dial(context.Background(), "tcp", "internal.test:80"); err == nil {
		t.Fatal("dial: want a refusal, got a connection")
	}
}

func TestDialPinsTheResolvedAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)
	_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	stubResolver(t, "127.0.0.1")
	dial := Dial(func(net.IP) bool { return false })

	conn, err := dial(context.Background(), "tcp", "pinned.test:"+port)
	if err != nil {
		t.Fatalf("dial: %v; the pinned address was not used", err)
	}
	conn.Close()
}

func TestDialUsesAnIPLiteralDirectly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(server.Close)
	dial := Dial(func(net.IP) bool { return true })

	conn, err := dial(context.Background(), "tcp", strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	conn.Close()
}
