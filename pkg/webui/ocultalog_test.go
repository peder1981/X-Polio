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

import "testing"

// ADVPP_WEBUI_HIDE_LOG: com o log oculto, ConOut não vira evento para o browser.
func TestOcultaLog(t *testing.T) {
	s := newSession()
	w := &OutWriter{s}

	ocultaLog = true
	defer func() { ocultaLog = false }()
	w.Write([]byte("segredo\n"))
	if len(s.events) != 0 {
		t.Fatalf("com o log oculto saiu evento para o browser")
	}

	ocultaLog = false
	w.Write([]byte("visivel\n"))
	if ev := <-s.events; ev.Type != "output" || ev.Text != "visivel" {
		t.Fatalf("evento inesperado: %+v", ev)
	}
}
