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

package vm

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerHttpNatives registers HTTP client functions: FWHTTPGET, FWHTTPPOST, etc.
// All requests use TLS 1.2+, certificate verification enabled, and 30-second timeouts.
// Supports PKCS12 client certificates for mTLS connections.
func (v *VM) registerHttpNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// FWHTTPGET(cURL [, cCert, cPass]) -> nStatusCode
	// Performs HTTPS GET request with certificate validation.
	natives["FWHTTPGET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.fwHTTPRequest("GET", args)
	}

	// FWHTTPPOST(cURL, cBody, cContentType [, cCert, cPass]) -> nStatusCode
	// Performs HTTPS POST request with certificate validation.
	natives["FWHTTPPOST"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.fwHTTPRequest("POST", args)
	}

	// FWHTTPPUT(cURL, cBody, cContentType [, cCert, cPass]) -> nStatusCode
	// Performs HTTPS PUT request with certificate validation.
	natives["FWHTTPPUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.fwHTTPRequest("PUT", args)
	}

	// FWHTTPPATCH(cURL, cBody, cContentType [, cCert, cPass]) -> nStatusCode
	// Performs HTTPS PATCH request with certificate validation.
	natives["FWHTTPPATCH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.fwHTTPRequest("PATCH", args)
	}

	// FWHTTPDELETE(cURL [, cCert, cPass]) -> nStatusCode
	// Performs HTTPS DELETE request with certificate validation.
	natives["FWHTTPDELETE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.fwHTTPRequest("DELETE", args)
	}

	// FWHTTPBODY() -> cResponseBody
	// Returns the response body from the last HTTP request.
	natives["FWHTTPBODY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(v.httpLastBody), nil
	}

	// FWHTTPSTATUS() -> nStatusCode
	// Returns the HTTP status code from the last request (0 if failed).
	natives["FWHTTPSTATUS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(float64(v.httpLastStatus)), nil
	}

	// FWHTTPERROR() -> cErrorMessage
	// Returns the error message from the last failed HTTP request.
	natives["FWHTTPERROR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(v.httpLastError), nil
	}

	// FWHTTPTIMEOUT(nSeconds) -> Nil
	// Sets the timeout (in seconds) applied to every subsequent FWHTTPGET/POST/PUT/PATCH/DELETE
	// call, until changed again. nSeconds <= 0 restores the 30s default.
	natives["FWHTTPTIMEOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) > 0 {
			v.httpTimeoutSec = int(advplrt.ToFloat(args[0]))
		}
		return advplrt.Nil, nil
	}

	// FWHTTPLIMITS([nRedirects], [nMaxBytes], [lOnlyPublic]) -> Nil
	// Limites para falar com endereço não confiável, valem para as requisições seguintes desta VM:
	// redirecionamentos seguidos (padrão 5; 0 devolve o próprio 3xx), bytes de resposta (padrão 0, sem
	// teto; acima dele a requisição falha) e, com .T., só conecta a IP público, conferido depois do DNS.
	// Sem argumentos, volta ao padrão.
	natives["FWHTTPLIMITS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		lim := httpLimits{redirects: 5}
		if len(args) > 0 && args[0] != advplrt.Nil {
			lim.redirects = max(0, int(advplrt.ToFloat(args[0])))
		}
		if len(args) > 1 && args[1] != advplrt.Nil {
			lim.maxBytes = max(0, int64(advplrt.ToFloat(args[1])))
		}
		if len(args) > 2 {
			lim.onlyPublic = advplrt.ToBool(args[2])
		}
		v.httpLimits = &lim
		return advplrt.Nil, nil
	}

	// FWHTTPHEADER(cName, cValue) -> Nil
	// Sets a custom header applied to every subsequent FWHTTPGET/POST/PUT/PATCH/DELETE
	// call (e.g. Authorization), until FWHTTPCLEARHEADERS() is called.
	natives["FWHTTPHEADER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) < 2 {
			return advplrt.Nil, nil
		}
		if v.httpHeaders == nil {
			v.httpHeaders = map[string]string{}
		}
		v.httpHeaders[advplrt.ToString(args[0])] = advplrt.ToString(args[1])
		return advplrt.Nil, nil
	}

	// FWHTTPCLEARHEADERS() -> Nil
	// Removes all custom headers set via FWHTTPHEADER.
	natives["FWHTTPCLEARHEADERS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.httpHeaders = nil
		return advplrt.Nil, nil
	}
}

type httpLimits struct {
	redirects  int
	maxBytes   int64
	onlyPublic bool
}

// Faixas que não são da internet pública e que IsPrivate/IsGlobalUnicast deixam passar.
var httpNaoPublicas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64: leva a um IPv4 qualquer
	netip.MustParsePrefix("2002::/16"),    // 6to4: idem
}

func httpIPPublico(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range httpNaoPublicas {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

// Roda com o IP já resolvido, a cada conexão: nome que resolve para rede interna e redirecionamento
// para ela são barrados no mesmo lugar.
func httpSoPublico(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || !httpIPPublico(ap.Addr()) {
		return fmt.Errorf("endereço não público recusado: %s", address)
	}
	return nil
}

// fwHTTPRequest performs an HTTPS request with secure configuration.
// Security features:
//   - TLS 1.2+ minimum version enforced
//   - Certificate verification enabled (OWASP A07:2021 compliant, CWE-295 fixed)
//   - Maximum 5 redirects by default; FWHTTPLIMITS restricts redirects, size and destination
//   - 30-second request timeout (DoS prevention)
//   - Optional PKCS12 client certificate support for mTLS
func (v *VM) fwHTTPRequest(method string, args []advplrt.Value) (advplrt.Value, error) {
	v.httpLastBody = ""
	v.httpLastStatus = 0
	v.httpLastError = ""

	if len(args) < 1 {
		v.httpLastError = "URL is required"
		return advplrt.NewNumber(0), nil
	}

	url := advplrt.ToString(args[0])

	var body string
	var contentType string
	var certPath string
	var certPass string
	argIdx := 1

	if method == "POST" || method == "PUT" || method == "PATCH" {
		if len(args) > argIdx {
			body = advplrt.ToString(args[argIdx])
		}
		argIdx++
		if len(args) > argIdx {
			contentType = advplrt.ToString(args[argIdx])
		}
		argIdx++
	}
	if len(args) > argIdx {
		certPath = advplrt.ToString(args[argIdx])
	}
	argIdx++
	if len(args) > argIdx {
		certPass = advplrt.ToString(args[argIdx])
	}

	tlsConfig := &tls.Config{
		InsecureSkipVerify: false,
		MinVersion:        tls.VersionTLS12,
	}

	if certPath != "" && certPass != "" {
		// Mesmo leitor do PFXKey2PEM: PKCS#12 com a cadeia de CAs (A1
		// ICP-Brasil) ou PEM. pkcs12.Decode só aceitava certificado único.
		certs, privateKey, err := loadPfxMaterial(certPath, certPass)
		if err != nil || privateKey == nil || len(certs) == 0 {
			if err == nil {
				err = errors.New("certificado sem chave privada")
			}
			v.httpLastError = fmt.Sprintf("Failed to load client certificate: %v", err)
			return advplrt.NewNumber(0), nil
		}
		chain := make([][]byte, 0, len(certs))
		for _, c := range certs {
			chain = append(chain, c.Raw)
		}
		tlsConfig.Certificates = []tls.Certificate{{Certificate: chain, PrivateKey: privateKey, Leaf: certs[0]}}
	}

	timeoutSec := v.httpTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	lim := httpLimits{redirects: 5}
	if v.httpLimits != nil {
		lim = *v.httpLimits
	}
	dialer := &net.Dialer{Timeout: 30 * time.Second}
	if lim.onlyPublic {
		dialer.Control = httpSoPublico
	}

	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
			DialContext:     dialer.DialContext,
			// O transporte é por requisição: com keep-alive, cada uma deixava uma conexão aberta para sempre.
			DisableKeepAlives: true,
		},
		// Limit redirects to prevent redirect loops and SSRF attacks
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if lim.redirects == 0 {
				return http.ErrUseLastResponse
			}
			if len(via) >= lim.redirects {
				return fmt.Errorf("too many redirects (max %d)", lim.redirects)
			}
			return nil
		},
	}

	var req *http.Request
	var err error

	if body != "" {
		req, err = http.NewRequest(method, url, strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
	} else {
		req, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		v.httpLastError = fmt.Sprintf("Failed to create request: %v", err)
		return advplrt.NewNumber(0), nil
	}

	for name, value := range v.httpHeaders {
		req.Header.Set(name, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		v.httpLastError = fmt.Sprintf("Request failed: %v", err)
		return advplrt.NewNumber(0), nil
	}
	defer resp.Body.Close()

	reader := io.Reader(resp.Body)
	if lim.maxBytes > 0 {
		reader = io.LimitReader(resp.Body, lim.maxBytes+1)
	}
	respBody, err := io.ReadAll(reader)
	if err != nil {
		v.httpLastError = fmt.Sprintf("Failed to read response: %v", err)
		return advplrt.NewNumber(0), nil
	}
	if lim.maxBytes > 0 && int64(len(respBody)) > lim.maxBytes {
		v.httpLastError = fmt.Sprintf("resposta maior que %d bytes", lim.maxBytes)
		return advplrt.NewNumber(0), nil
	}

	v.httpLastStatus = resp.StatusCode
	v.httpLastBody = string(respBody)

	return advplrt.NewNumber(float64(resp.StatusCode)), nil
}
