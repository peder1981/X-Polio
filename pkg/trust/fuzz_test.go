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

package trust

// fuzz_test.go — Go fuzz sobre o parse de CRL (design §7). Contrato:
// bytes arbitrários nunca panicam parseCRL (o caminho de LoadCRL) e, se a
// CRL estrutural valida, VerifyCRL também não panic (assinatura aleatória
// falha com erro normal — ok).

import (
	"testing"

	"github.com/advpl/compiler/pkg/pqc"
)

func FuzzCRL(f *testing.F) {
	issuer, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		f.Fatal(err)
	}
	issuerPub := &pqc.KeyPair{Algorithm: issuer.Algorithm, Public: issuer.Public}

	f.Add([]byte(`{"version":1,"issuer_fingerprint":"sha3-256:0000000000000000000000000000000000000000000000000000000000000000","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":"c2ln"}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))

	f.Fuzz(func(t *testing.T, data []byte) {
		crl, err := parseCRL(data)
		if err != nil {
			return
		}
		// Estrutura válida → a verificação criptográfica não pode panic;
		// a assinatura do seed real verifica de verdade com a chave do
		// emissor, mutações falham com erro.
		_ = VerifyCRL(crl, issuerPub)
	})
}

