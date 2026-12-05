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
	"testing"
	"time"
)

// Sessão abandonada (browser sumiu com um menu aberto): a goroutine do
// programa sai pelos defers em vez de ficar presa para sempre segurando
// a conexão de banco da sessão.
func TestAbandonReleasesBlockedDialog(t *testing.T) {
	s := newSession()
	p := &Provider{s}
	deferRan := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		defer close(deferRan) // representa o defer v.CloseOwnedConnections()
		p.Menu([]string{"a", "b"}, "menu")
		t.Error("Menu nao deveria retornar numa sessao abandonada")
	}()
	<-s.events // o menu foi enviado e agora espera resposta
	s.abandon()
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine da sessao continuou presa apos abandon()")
	}
	select {
	case <-deferRan:
	default:
		t.Fatal("defers da sessao nao rodaram")
	}
}

// Saída de console numa sessão abandonada com o buffer cheio não trava.
func TestAbandonDropsOutput(t *testing.T) {
	s := newSession()
	w := &OutWriter{s}
	s.abandon()
	done := make(chan struct{})
	go func() {
		for i := 0; i < 200; i++ {
			w.Write([]byte("linha\n"))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Write travou numa sessao abandonada")
	}
}
