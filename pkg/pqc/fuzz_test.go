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

package pqc

// fuzz_test.go — Go fuzz sobre o parse de certificado JSON (design §7).
// Não há ParseCertificate exportado: o formato é JSON e quem decodifica é
// o consumer (chain_json do trailer usa DisallowUnknownFields — o fuzz
// reproduz exatamente esse caminho). Contrato: decode estrito nunca
// panic; se um Certificate decodifica, VerifyCertificate também não panic
// (assinatura forjada/aleatória falha com erro normal — ok).

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func FuzzCertificateJSON(f *testing.F) {
	// Issuer fixo para VerifyCertificate: Ed25519 é barato e o cert-seed
	// em testdata/fuzz/FuzzCertificateJSON/ usa o mesmo algoritmo.
	issuer, err := GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		f.Fatal(err)
	}
	issuerPub := &KeyPair{Algorithm: issuer.Algorithm, Public: issuer.Public}
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	f.Add([]byte(`{"version":2}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`[1,2,3]`))

	f.Fuzz(func(t *testing.T, data []byte) {
		var cert Certificate
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cert); err != nil {
			return
		}
		// Erro é esperado para quase todo input (self-sign aleatório não
		// verifica, campos faltam, janela inválida) — o contrato é só
		// "não panic".
		_ = VerifyCertificate(&cert, issuerPub, at)
	})
}
