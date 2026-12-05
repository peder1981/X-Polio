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
