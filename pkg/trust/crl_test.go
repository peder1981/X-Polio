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

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
)

func testIssueCRL(t *testing.T, issuer *pqc.KeyPair, revoked []CRLEntry) *CRL {
	t.Helper()
	crl, err := IssueCRL(issuer, revoked, chainTestBase)
	if err != nil {
		t.Fatal(err)
	}
	return crl
}

func TestIssueAndVerifyCRL(t *testing.T) {
	kp := testKeyPair(t)
	victim := testKeyPair(t)
	crl := testIssueCRL(t, kp, []CRLEntry{
		{Fingerprint: testFingerprintOf(victim), Reason: "chave comprometida"},
	})

	if crl.Version != 1 {
		t.Fatalf("version=%d, esperado 1", crl.Version)
	}
	if crl.Issuer != testFingerprintOf(kp) {
		t.Fatalf("issuer=%q, esperado %q", crl.Issuer, testFingerprintOf(kp))
	}
	if _, err := time.Parse(time.RFC3339, crl.IssuedAt); err != nil {
		t.Fatalf("issued_at não-RFC3339: %v", err)
	}
	if crl.Signature == "" {
		t.Fatal("CRL emitida sem assinatura")
	}
	if err := VerifyCRL(crl, kp); err != nil {
		t.Fatalf("CRL recém-emitida deveria verificar: %v", err)
	}
}

func TestIssueCRLRevokedListEmpty(t *testing.T) {
	// CRL vazia é válida: serve para cobrir o emissor em required sem
	// revogar ninguém.
	kp := testKeyPair(t)
	crl := testIssueCRL(t, kp, nil)
	if err := VerifyCRL(crl, kp); err != nil {
		t.Fatalf("CRL vazia assinada deveria verificar: %v", err)
	}
}

func TestIssueCRLRejectsBadIssuer(t *testing.T) {
	if _, err := IssueCRL(nil, nil, chainTestBase); err == nil {
		t.Fatal("issuer nil deveria falhar")
	}
	pubOnly := testKeyPair(t)
	pubOnly.Private = nil
	if _, err := IssueCRL(pubOnly, nil, chainTestBase); err == nil {
		t.Fatal("issuer sem chave privada deveria falhar")
	}
}

func TestIssueCRLRejectsMalformedEntryFingerprint(t *testing.T) {
	kp := testKeyPair(t)
	for _, fp := range []string{
		"",
		"abc",
		"sha3-256:",
		"sha3-256:" + strings.Repeat("A", 64), // uppercase não é canônico
		"sha3-256:" + strings.Repeat("g", 64), // não-hex
		"sha256:" + strings.Repeat("a", 64),   // algoritmo errado
	} {
		_, err := IssueCRL(kp, []CRLEntry{{Fingerprint: fp}}, chainTestBase)
		if err == nil {
			t.Fatalf("entry com fingerprint %q deveria falhar na emissão", fp)
		}
	}
}

func TestVerifyCRLRejectsTampering(t *testing.T) {
	kp := testKeyPair(t)
	victim := testKeyPair(t)
	other := testKeyPair(t)
	base := testIssueCRL(t, kp, []CRLEntry{
		{Fingerprint: testFingerprintOf(victim), Reason: "comprometida"},
	})

	t.Run("entrada acrescentada", func(t *testing.T) {
		c := *base
		c.Revoked = append(append([]CRLEntry(nil), base.Revoked...),
			CRLEntry{Fingerprint: testFingerprintOf(other), Reason: "injetada"})
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com entrada injetada deveria falhar")
		}
	})

	t.Run("entrada removida", func(t *testing.T) {
		c := *base
		c.Revoked = nil
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com entrada removida deveria falhar")
		}
	})

	t.Run("issued_at adulterado", func(t *testing.T) {
		c := *base
		c.IssuedAt = chainTestBase.Add(time.Hour).UTC().Format(time.RFC3339)
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com issued_at adulterado deveria falhar")
		}
	})

	t.Run("assinatura trocada", func(t *testing.T) {
		// Assinatura válida de OUTRA CRL: verificação deve falhar.
		other2 := testIssueCRL(t, kp, nil)
		c := *base
		c.Signature = other2.Signature
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com assinatura de outra CRL deveria falhar")
		}
	})

	t.Run("assinatura truncada", func(t *testing.T) {
		raw, err := base64.StdEncoding.DecodeString(base.Signature)
		if err != nil {
			t.Fatal(err)
		}
		c := *base
		c.Signature = base64.StdEncoding.EncodeToString(raw[:len(raw)-1])
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com assinatura truncada deveria falhar")
		}
	})

	t.Run("version adulterada", func(t *testing.T) {
		c := *base
		c.Version = 2
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL com version desconhecido deveria falhar")
		}
	})
}

func TestVerifyCRLRejectsWrongIssuerKey(t *testing.T) {
	kp := testKeyPair(t)
	stranger := testKeyPair(t)
	crl := testIssueCRL(t, kp, nil)
	if err := VerifyCRL(crl, stranger); err == nil {
		t.Fatal("CRL verificada com chave errada deveria falhar")
	}
}

func TestVerifyCRLRejectsMalformedShape(t *testing.T) {
	kp := testKeyPair(t)
	good := testIssueCRL(t, kp, nil)

	t.Run("sem assinatura", func(t *testing.T) {
		c := *good
		c.Signature = ""
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("CRL sem assinatura deveria falhar")
		}
	})
	t.Run("assinatura não-base64", func(t *testing.T) {
		c := *good
		c.Signature = "!!!"
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("assinatura não-base64 deveria falhar")
		}
	})
	t.Run("issued_at ilegível", func(t *testing.T) {
		c := *good
		c.IssuedAt = "ontem"
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("issued_at ilegível deveria falhar")
		}
	})
	t.Run("fingerprint de entry malformado", func(t *testing.T) {
		c := *good
		c.Revoked = []CRLEntry{{Fingerprint: "lixo"}}
		if err := VerifyCRL(&c, kp); err == nil {
			t.Fatal("entry com fingerprint malformado deveria falhar")
		}
	})
}

func TestLoadCRLRoundTrip(t *testing.T) {
	kp := testKeyPair(t)
	crl := testIssueCRL(t, kp, []CRLEntry{{Fingerprint: testFingerprint}})
	data, err := json.Marshal(crl)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "crl.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCRL(path)
	if err != nil {
		t.Fatalf("LoadCRL de CRL válida: %v", err)
	}
	if got.Issuer != crl.Issuer || got.Signature != crl.Signature || len(got.Revoked) != 1 {
		t.Fatalf("CRL carregada diverge: %+v", got)
	}
	if err := VerifyCRL(got, kp); err != nil {
		t.Fatalf("CRL carregada deveria continuar verificando: %v", err)
	}
}

func TestLoadCRLRejectsMalformed(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		body string
	}{
		{"json quebrado", "{nao e json"},
		{"dados após objeto", `{"version":1,"issuer_fingerprint":"` + testFingerprint + `","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":"e30="} trailing`},
		{"campo desconhecido", `{"version":1,"issuer_fingerprint":"` + testFingerprint + `","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":"e30=","surpresa":1}`},
		{"sem assinatura", `{"version":1,"issuer_fingerprint":"` + testFingerprint + `","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":""}`},
		{"issuer malformado", `{"version":1,"issuer_fingerprint":"lixo","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":"e30="}`},
		{"version errado", `{"version":2,"issuer_fingerprint":"` + testFingerprint + `","issued_at":"2026-01-01T00:00:00Z","revoked":[],"signature":"e30="}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".json")
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := LoadCRL(path)
			if err == nil {
				t.Fatalf("CRL %q malformada deveria falhar", tc.name)
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("erro deveria carregar o nome do arquivo %q: %v", path, err)
			}
		})
	}
}

func TestLoadCRLMissingFile(t *testing.T) {
	// Diferente do trust store (opcional), arquivo de CRL explicitamente
	// pedido e ausente é erro — e deve nomear o arquivo.
	path := filepath.Join(t.TempDir(), "ausente.json")
	_, err := LoadCRL(path)
	if err == nil {
		t.Fatal("arquivo ausente deveria falhar")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("erro deveria nomear o arquivo: %v", err)
	}
}

func TestLoadCRLDir(t *testing.T) {
	kp := testKeyPair(t)
	dir := t.TempDir()

	// Dois arquivos válidos + um não-JSON ignorado + subdiretório ignorado.
	for i, name := range []string{"a.json", "b.json"} {
		crl := testIssueCRL(t, kp, []CRLEntry{{Fingerprint: testFingerprint}})
		data, err := json.Marshal(crl)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	if err := os.WriteFile(filepath.Join(dir, "LEIA-ME.txt"), []byte("não é crl"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "subdir", "c.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	crls, err := LoadCRLDir(dir)
	if err != nil {
		t.Fatalf("LoadCRLDir: %v", err)
	}
	if len(crls) != 2 {
		t.Fatalf("esperado 2 CRLs, veio %d", len(crls))
	}
	for _, c := range crls {
		if err := VerifyCRL(c, kp); err != nil {
			t.Fatalf("CRL carregada deveria verificar: %v", err)
		}
	}
}

func TestLoadCRLDirMissingDir(t *testing.T) {
	crls, err := LoadCRLDir(filepath.Join(t.TempDir(), "inexistente"))
	if err != nil {
		t.Fatalf("diretório ausente deveria devolver lista vazia sem erro: %v", err)
	}
	if len(crls) != 0 {
		t.Fatalf("esperado lista vazia, veio %d CRLs", len(crls))
	}
}

func TestLoadCRLDirPropagatesBadFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "ruim.json")
	if err := os.WriteFile(bad, []byte("{quebrado"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadCRLDir(dir)
	if err == nil {
		t.Fatal("arquivo malformado no diretório deveria falhar")
	}
	if !strings.Contains(err.Error(), bad) {
		t.Fatalf("erro deveria nomear o arquivo ruim: %v", err)
	}
}
