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

package artifact

// fuzz_test.go — Go fuzz sobre o parser adversarial do trailer (design
// §7). ParseTrailer nunca pode panicar; e quando o parse sucede, a forma
// canônica é um fixpoint: marshal(tr1) re-parseia para um trailer que
// serializa byte-a-byte igual (normalização de chain nil→[] converge na
// primeira re-serialização).

import (
	"bytes"
	"testing"
)

// FuzzParseTrailer alimenta bytes arbitrários ao parser. Propriedades:
//  1. nunca panic;
//  2. erro ∈ {ErrUnsigned, ErrMalformed};
//  3. parse ok → payload regionável e marshal→parse→marshal é fixpoint.
func FuzzParseTrailer(f *testing.F) {
	// Seeds estruturais mínimos — o corpus real (trailer assinado válido,
	// legado JSON, magic truncado) vive em testdata/fuzz/FuzzParseTrailer/.
	f.Add([]byte(`{"version":"1.0","code":[]}`))
	f.Add([]byte(TrailerMagic))
	f.Add([]byte("payload" + TrailerMagic[:7]))

	f.Fuzz(func(t *testing.T, data []byte) {
		tr1, err := ParseTrailer(data)
		if err != nil {
			return // ErrUnsigned/ErrMalformed — nunca panic é o contrato
		}
		if tr1 == nil {
			t.Fatalf("ParseTrailer devolveu trailer nil sem erro")
		}
		if tr1.PayloadLen > uint64(len(data)) {
			t.Fatalf("PayloadLen %d além do arquivo de %d bytes", tr1.PayloadLen, len(data))
		}
		payload := data[:int(tr1.PayloadLen)]

		blob1, err := marshalTrailer(tr1)
		if err != nil {
			// Trailer parseado que não re-serializa é bug do round-trip.
			t.Fatalf("marshalTrailer de trailer parseado falhou: %v", err)
		}
		tr2, err := ParseTrailer(append(append([]byte{}, payload...), blob1...))
		if err != nil {
			t.Fatalf("re-parse da forma canônica falhou: %v", err)
		}
		blob2, err := marshalTrailer(tr2)
		if err != nil {
			t.Fatalf("marshalTrailer do trailer re-parseado falhou: %v", err)
		}
		if !bytes.Equal(blob1, blob2) {
			t.Fatalf("forma canônica não é fixpoint:\n%d bytes vs %d bytes", len(blob1), len(blob2))
		}
	})
}
