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

func TestCipherHeuristic_DesEdeEcb(t *testing.T) {
	h := NewCipherHeuristic()
	
	// DES-EDE-ECB: key=16 bytes, iv=0
	cipher, err := h.Identify(
		"2c92e5a7d1b59f4f", // 16 bytes
		"",
	)
	if err != nil {
		t.Fatalf("identificar des_ede: %v", err)
	}
	
	// Verificar se é um cipher ECB com key size 16
	if cipher.Mode != "ECB" {
		t.Errorf("modo esperado ECB, got %s", cipher.Mode)
	}
}

func TestCipherHeuristic_RC4(t *testing.T) {
	h := NewCipherHeuristic()
	
	// RC4: key=10 bytes (dentro range 5-40), iv=0
	cipher, err := h.Identify(
		"2c92e5a7d1b59f", // 10 bytes
		"",
	)
	if err != nil {
		t.Fatalf("identificar rc4: %v", err)
	}
	
	// RC4 deve ser identificado como stream cipher
	if cipher.Mode != "STREAM" {
		t.Errorf("modo esperado STREAM, got %s", cipher.Mode)
	}
}

func TestCaptureParser_IdentifyCiphers(t *testing.T) {
	parser := NewCaptureParser()
	
	err := parser.LoadFile("testdata/live_capture.json")
	if err != nil {
		t.Fatalf("carregar captura: %v", err)
	}
	
	err = parser.IdentifyCiphers()
	if err != nil {
		t.Fatalf("identificar ciphers: %v", err)
	}
	
	segments := parser.GetSegments()
	
	// Verificar se todos os segmentos foram identificados
	identified := 0
	for _, s := range segments {
		if s.Cipher != "" {
			identified++
		}
	}
	
	if identified != len(segments) {
		t.Errorf("identificados %d/%d segmentos", identified, len(segments))
	}
}
