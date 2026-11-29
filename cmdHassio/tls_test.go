package cmdHassio

import (
	"crypto/tls"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMQTTVerifiedTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, host, ca string
		wantError      bool
	}{
		{"trusted", "127.0.0.1", ca, false},
		{"hostname mismatch", "wrong.example", ca, true},
		{"untrusted", "127.0.0.1", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(Mqtt{Host: tc.host, TLS: true, CAFile: tc.ca})
			if m.GetError() != nil {
				t.Fatal(m.GetError())
			}
			if m.tlsConfig.InsecureSkipVerify || m.tlsConfig.MinVersion != tls.VersionTLS12 || m.url.Scheme != "ssl" {
				t.Fatal("TLS verification weakened")
			}
			conn, err := tls.Dial("tcp", server.Listener.Addr().String(), m.tlsConfig)
			if conn != nil {
				conn.Close()
			}
			if (err != nil) != tc.wantError {
				t.Fatalf("TLS handshake error=%v, want failure=%t", err, tc.wantError)
			}
		})
	}
	m := New(Mqtt{Host: "127.0.0.1", TLS: true, CAFile: ca})
	if m.GetError() != nil {
		t.Fatal(m.GetError())
	}
	m.tlsConfig.Time = func() time.Time { return server.Certificate().NotAfter.Add(time.Hour) }
	conn, err := tls.Dial("tcp", server.Listener.Addr().String(), m.tlsConfig)
	if conn != nil {
		conn.Close()
	}
	if err == nil {
		t.Fatal("expired server certificate accepted")
	}
}

func TestMQTTTransportConfiguration(t *testing.T) {
	invalid := filepath.Join(t.TempDir(), "invalid.pem")
	if err := os.WriteFile(invalid, []byte("not a certificate"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, req := range []struct {
		tls bool
		ca  string
	}{{false, invalid}, {true, invalid}, {true, invalid + "missing"}} {
		if New(Mqtt{Host: "broker", TLS: req.tls, CAFile: req.ca}).GetError() == nil {
			t.Fatal("invalid CA configuration accepted")
		}
	}
	m := New(Mqtt{Host: "broker", Username: "sentinel-user", Password: "sentinel:@/&pass"})
	if m.GetError() != nil {
		t.Fatal(m.GetError())
	}
	if err := m.createClientOptions(); err != nil {
		t.Fatal(err)
	}
	if m.Port != "1883" || m.url.String() != "tcp://broker:1883" || m.clientOptions.Username != m.Username || m.clientOptions.Password != m.Password || m.clientOptions.TLSConfig != nil {
		t.Fatal("TCP compatibility or credential isolation failed")
	}
}
