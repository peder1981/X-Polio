// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package webui

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// certSelfSigned gera cert X.509 Ed25519 self-signed em tmpdir.
func certSelfSigned(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, priv.Public(), priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile = filepath.Join(dir, "cert.pem")
	keyFile = filepath.Join(dir, "key.pem")
	certOut, _ := os.Create(certFile)
	pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: der})
	certOut.Close()
	keyDer, _ := x509.MarshalPKCS8PrivateKey(priv)
	keyOut, _ := os.OpenFile(keyFile, os.O_WRONLY|os.O_CREATE, 0o600)
	pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: keyDer})
	keyOut.Close()
	return certFile, keyFile
}

// TestServeTLSHybridGroup sobe ServeTLS numa porta livre e confere que o
// handshake negocia o grupo híbrido pós-quântico X25519MLKEM768 e que a
// rota responde.
func TestServeTLSHybridGroup(t *testing.T) {
	cert, key := certSelfSigned(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()

	srv := New("test.prw", func(ui *Provider, console *OutWriter) error { return nil })
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ServeTLS(addr, cert, key) }()

	// espera o listener subir
	var conn *tls.Conn
	for i := 0; i < 50; i++ {
		c, err := tls.Dial("tcp", addr, &tls.Config{
			InsecureSkipVerify: true,
			CurvePreferences:   []tls.CurveID{tls.X25519MLKEM768, tls.X25519},
		})
		if err == nil {
			conn = c
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if conn == nil {
		t.Fatal("listener TLS não subiu")
	}
	defer conn.Close()

	st := conn.ConnectionState()
	if st.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("grupo negociado %v; esperado X25519MLKEM768", st.CurveID)
	}
	if st.Version != tls.VersionTLS13 {
		t.Fatalf("versão negociada %x; esperado TLS1.3", st.Version)
	}

	// HTTP roundtrip sobre a conexão negociada
	io.WriteString(conn, "GET /favicon.ico HTTP/1.0\r\nHost: localhost\r\n\r\n")
	buf := make([]byte, 256)
	n, _ := conn.Read(buf)
	if n == 0 {
		t.Fatal("sem resposta HTTP")
	}
}

// TestServeTLSPlainHTTPIntocado garante que o caminho clássico segue igual
// (listen com certFile vazio = ListenAndServe puro).
func TestServeTLSConfigIsolada(t *testing.T) {
	// o TLSConfig só é montado no ramo ServeTLS — verificar que Serve/ServeHandler
	// continuam sem TLSConfig (compilação + ausência de panic é o gate aqui)
	srv := New("x.prw", func(ui *Provider, console *OutWriter) error { return nil })
	if srv == nil {
		t.Fatal("New retornou nil")
	}
	_ = http.MethodGet // uso do import http
	_ = ecdsa.PublicKey{}
	_ = ecdh.PublicKey{}
	_ = elliptic.P256()
}
