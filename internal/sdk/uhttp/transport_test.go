package uhttp

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransportNegotiatesTLSProtocols(t *testing.T) {
	for _, tt := range []struct {
		name        string
		enableHTTP2 bool
		want        string
	}{
		{name: "HTTP2", enableHTTP2: true, want: "HTTP/2.0"},
		{name: "HTTP1Fallback", want: "HTTP/1.1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			server.EnableHTTP2 = tt.enableHTTP2
			server.StartTLS()
			defer server.Close()

			roots := x509.NewCertPool()
			roots.AddCert(server.Certificate())
			tlsConfig := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
			transport, err := NewTransport(t.Context(), WithTLSClientConfig(tlsConfig))
			if err != nil {
				t.Fatal(err)
			}
			client := &http.Client{Transport: transport}
			response, err := client.Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.Proto != tt.want {
				t.Fatalf("negotiated %s, want %s", response.Proto, tt.want)
			}
		})
	}
}
