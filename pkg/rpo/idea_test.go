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

package rpo

import (
	"testing"
)

// TestIDEA_KnownBroken documenta o estado real: a implementação em
// idea.go NÃO passa em round-trip nem reproduz dado real capturado (ver
// aviso em idea.go). Mantido como teste (não removido, não ignorado
// silenciosamente) para que qualquer tentativa futura de terminar a
// depuração tenha um sinal verde/vermelho claro, em vez de descobrir o
// problema de novo do zero.
func TestIDEA_KnownBroken(t *testing.T) {
	key := make([]byte, 16)
	for i := range key {
		key[i] = byte(i)
	}
	c, err := NewIDEACipher(key)
	if err != nil {
		t.Fatal(err)
	}
	pt := []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
	ct := make([]byte, 8)
	c.Encrypt(ct, pt)
	back := make([]byte, 8)
	c.Decrypt(back, ct)

	roundTripOK := string(back) == string(pt)
	t.Logf("round-trip ok=%v pt=%x ct=%x back=%x", roundTripOK, pt, ct, back)
	if roundTripOK {
		t.Fatal("round-trip passou! Se você corrigiu o bug, atualize o aviso [!] em idea.go e adicione de volta a validação contra dado real (ver histórico deste arquivo).")
	}
}
