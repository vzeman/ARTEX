package traffic

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestHTTPProxyDialerConnectsToPinnedAddress(t *testing.T) {
	proxyURL, err := url.Parse("http://proxy.example:3128")
	if err != nil {
		t.Fatal(err)
	}
	want := "203.0.113.7:80"
	seen := make(chan string, 1)
	connect := func(context.Context, string, string) (net.Conn, error) {
		client, proxy := net.Pipe()
		go func() {
			defer proxy.Close()
			req, err := http.ReadRequest(bufio.NewReader(proxy))
			if err != nil {
				seen <- "read error: " + err.Error()
				return
			}
			seen <- req.Host
			_, _ = proxy.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
		}()
		return client, nil
	}

	conn, err := dialHTTPUpstreamProxy(t.Context(), proxyURL, want, connect, false)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if got := <-seen; got != want {
		t.Fatalf("HTTP proxy CONNECT target = %q, want pinned address %q", got, want)
	}
}

func TestProxyHostPortDefaults(t *testing.T) {
	for raw, want := range map[string]string{
		"http://proxy.example":          "proxy.example:80",
		"https://proxy.example":         "proxy.example:443",
		"socks5://proxy.example":        "proxy.example:1080",
		"http://[2001:db8::1]":          "[2001:db8::1]:80",
		"http://u:p@proxy.example:3128": "proxy.example:3128",
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := proxyHostPort(u); got != want {
			t.Errorf("%s: %q, want %q", raw, got, want)
		}
	}
}

// With capture off the panel verifies the proxy's certificate: the proxy
// credentials travel over that connection.
func TestProxyDialerVerifiesHTTPSProxy(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the request reached a proxy with an untrusted certificate")
	}))
	defer srv.Close()
	dial, err := ProxyDialer("https://user:secret@" + srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := dial(t.Context(), "tcp", "203.0.113.7:80"); err == nil {
		conn.Close()
		t.Fatal("dialled through a proxy whose certificate does not verify")
	}
}
