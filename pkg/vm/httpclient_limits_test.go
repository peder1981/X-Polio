// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
// SPDX-License-Identifier: AGPL-3.0-or-later

package vm

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

func TestFWHttpLimits(t *testing.T) {
	var abertas atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(strings.Repeat("x", 100))) })
	mux.HandleFunc("/vai", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ok", http.StatusFound) })
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		switch s {
		case http.StateNew:
			abertas.Add(1)
		case http.StateClosed:
			abertas.Add(-1)
		}
	}
	srv.Start()
	defer srv.Close()

	v := &VM{}
	n := map[string]func([]advplrt.Value) (advplrt.Value, error){}
	v.registerHttpNatives(n)
	num := advplrt.NewNumber
	pede := func(url string) int {
		n["FWHTTPGET"]([]advplrt.Value{advplrt.NewString(url)})
		return v.httpLastStatus
	}
	limites := func(a ...advplrt.Value) { n["FWHTTPLIMITS"](a) }

	if s := pede(srv.URL + "/vai"); s != 200 {
		t.Fatalf("padrão deve seguir o redirecionamento: %d %s", s, v.httpLastError)
	}
	limites(num(0))
	if s := pede(srv.URL + "/vai"); s != 302 {
		t.Fatalf("0 redirecionamentos deve devolver o 302: %d", s)
	}
	limites(advplrt.Nil, num(99))
	if s := pede(srv.URL + "/ok"); s != 0 || v.httpLastBody != "" || v.httpLastError == "" {
		t.Fatalf("resposta acima do teto deve falhar: %d", s)
	}
	limites(advplrt.Nil, num(100))
	if s := pede(srv.URL + "/ok"); s != 200 || len(v.httpLastBody) != 100 {
		t.Fatalf("resposta no teto deve passar: %d", s)
	}
	limites(advplrt.Nil, advplrt.Nil, advplrt.True)
	for _, u := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		if s := pede(u + "/ok"); s != 0 || !strings.Contains(v.httpLastError, "não público") {
			t.Fatalf("%s: destino interno deve ser recusado: %d %s", u, s, v.httpLastError)
		}
	}
	limites()
	if s := pede(srv.URL + "/vai"); s != 200 {
		t.Fatalf("sem argumentos volta ao padrão: %d", s)
	}
	for i := 0; abertas.Load() > 0; i++ {
		if i == 100 {
			t.Fatalf("%d conexões ficaram abertas", abertas.Load())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestHTTPIPPublico(t *testing.T) {
	for ip, quer := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "172.16.0.1": false, "192.168.1.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "0.0.0.0": false, "255.255.255.255": false, "224.0.0.1": false, "::1": false,
		"fe80::1": false, "fd00::1": false, "::ffff:10.0.0.1": false, "64:ff9b::a00:1": false, "2002:a00:1::": false,
	} {
		if httpIPPublico(netip.MustParseAddr(ip)) != quer {
			t.Errorf("%s: público deveria ser %v", ip, quer)
		}
	}
}
