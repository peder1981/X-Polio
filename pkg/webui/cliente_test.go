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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClienteDaSessao(t *testing.T) {
	casos := []struct {
		remote, cf, quer string
	}{
		{"127.0.0.1:5000", "203.0.113.7", "203.0.113.7"}, // túnel: IP real
		{"[::1]:5000", "203.0.113.8", "203.0.113.8"},
		{"127.0.0.1:5000", "", ""},                     // dev local: sem limite
		{"192.0.2.9:5000", "203.0.113.7", "192.0.2.9"}, // de fora: header ignorado
	}
	for _, c := range casos {
		r := httptest.NewRequest(http.MethodGet, "/events", nil)
		r.RemoteAddr = c.remote
		if c.cf != "" {
			r.Header.Set("CF-Connecting-IP", c.cf)
		}
		if got := clienteDaSessao(r); got != c.quer {
			t.Fatalf("remote=%s cf=%q: %q, quer %q", c.remote, c.cf, got, c.quer)
		}
	}
}

func TestLimiteSessoesPorCliente429(t *testing.T) {
	srv := New("t.prw", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	srv.mu.Lock()
	for i := 0; i < maxSessoesPorCliente; i++ {
		s := newSession()
		s.cliente = "203.0.113.7"
		srv.sessions[string(rune('a'+i))] = s
	}
	srv.mu.Unlock()
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/events?s=nova", nil)
	req.Header.Set("CF-Connecting-IP", "203.0.113.7")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("code = %d, quer 429", resp.StatusCode)
	}
}
