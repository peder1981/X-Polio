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
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testFingerprint = "sha3-256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func writeStore(t *testing.T, body any) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "trust.json")
	var data []byte
	switch v := body.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		var err error
		data, err = json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func validStoreMap() map[string]any {
	return map[string]any{
		"version": 1,
		"roots": []any{
			map[string]any{
				"fingerprint": testFingerprint,
				"label":       "raiz lab",
				"not_after":   "2030-01-01T00:00:00Z",
			},
		},
		"policy": map[string]any{
			"unsigned":       "deny",
			"revocation":     "required",
			"min_signatures": 2,
		},
	}
}

func mutateStore(t *testing.T, mutate func(map[string]any)) string {
	t.Helper()
	m := validStoreMap()
	mutate(m)
	return writeStore(t, m)
}

func TestDefaultStore(t *testing.T) {
	s := DefaultStore()
	if s == nil {
		t.Fatal("DefaultStore retornou nil")
	}
	if s.Version != 1 {
		t.Fatalf("version=%d, esperado 1", s.Version)
	}
	if s.Policy.Unsigned != "warn-allow" {
		t.Fatalf("unsigned=%q, esperado warn-allow", s.Policy.Unsigned)
	}
	if s.Policy.Revocation != "best-effort" {
		t.Fatalf("revocation=%q, esperado best-effort", s.Policy.Revocation)
	}
	if s.Policy.MinSignatures != 1 {
		t.Fatalf("min_signatures=%d, esperado 1", s.Policy.MinSignatures)
	}
	if len(s.Roots) != 0 {
		t.Fatalf("roots deveria estar vazio, tem %d", len(s.Roots))
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("DefaultStore deveria validar: %v", err)
	}
}

func TestLoadStoreMissingFileReturnsDefault(t *testing.T) {
	s, err := LoadStore(filepath.Join(t.TempDir(), "inexistente.json"))
	if err != nil {
		t.Fatalf("arquivo ausente deve retornar default sem erro: %v", err)
	}
	want := DefaultStore()
	if s.Version != want.Version || s.Policy != want.Policy || len(s.Roots) != 0 {
		t.Fatalf("store divergente do default: %+v", s)
	}
}

func TestLoadStoreMissingDirectoryReturnsDefault(t *testing.T) {
	// Diretório também ausente: ENOENT igual, store continua opcional.
	s, err := LoadStore(filepath.Join(t.TempDir(), "sem", "dir", "trust.json"))
	if err != nil {
		t.Fatalf("caminho inexistente deve retornar default sem erro: %v", err)
	}
	if s.Policy.Unsigned != "warn-allow" {
		t.Fatalf("unsigned=%q, esperado warn-allow", s.Policy.Unsigned)
	}
}

func TestLoadStoreValid(t *testing.T) {
	path := writeStore(t, validStoreMap())
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != 1 {
		t.Fatalf("version=%d, esperado 1", s.Version)
	}
	if len(s.Roots) != 1 {
		t.Fatalf("roots com %d entradas, esperado 1", len(s.Roots))
	}
	r := s.Roots[0]
	if r.Fingerprint != testFingerprint || r.Label != "raiz lab" || r.NotAfter != "2030-01-01T00:00:00Z" {
		t.Fatalf("root divergente: %+v", r)
	}
	if s.Policy.Unsigned != "deny" || s.Policy.Revocation != "required" || s.Policy.MinSignatures != 2 {
		t.Fatalf("policy divergente: %+v", s.Policy)
	}
}

func TestLoadStoreRejectsMalformedJSON(t *testing.T) {
	path := writeStore(t, "{isso nao e json")
	if _, err := LoadStore(path); err == nil {
		t.Fatal("JSON malformado deveria falhar")
	} else if !strings.Contains(err.Error(), "trust") {
		t.Fatalf("erro deveria carregar prefixo do pacote: %v", err)
	}
}

func TestLoadStoreRejectsUnsupportedVersion(t *testing.T) {
	for _, version := range []any{0, 2, -1} {
		path := mutateStore(t, func(m map[string]any) { m["version"] = version })
		if _, err := LoadStore(path); err == nil {
			t.Fatalf("version=%v deveria falhar", version)
		} else if !strings.Contains(err.Error(), "versão") {
			t.Fatalf("erro deveria mencionar versão: %v", err)
		}
	}
}

func TestLoadStoreRejectsInvalidPolicy(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{"unsigned desconhecido", func(m map[string]any) {
			m["policy"].(map[string]any)["unsigned"] = "allow"
		}, "unsigned"},
		{"unsigned vazio", func(m map[string]any) {
			m["policy"].(map[string]any)["unsigned"] = ""
		}, "unsigned"},
		{"revocation desconhecido", func(m map[string]any) {
			m["policy"].(map[string]any)["revocation"] = "never"
		}, "revocation"},
		{"min_signatures zero", func(m map[string]any) {
			m["policy"].(map[string]any)["min_signatures"] = 0
		}, "min_signatures"},
		{"min_signatures negativo", func(m map[string]any) {
			m["policy"].(map[string]any)["min_signatures"] = -2
		}, "min_signatures"},
		{"policy vazia", func(m map[string]any) {
			// policy presente mas sem campos válidos: presente é explícita,
			// não herda defaults campo a campo.
			m["policy"] = map[string]any{}
		}, "unsigned"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := mutateStore(t, tc.mutate)
			_, err := LoadStore(path)
			if err == nil {
				t.Fatalf("policy %q deveria falhar", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("erro deveria mencionar %q: %v", tc.want, err)
			}
		})
	}
}

func TestLoadStorePolicyOmittedGetsDefaults(t *testing.T) {
	path := mutateStore(t, func(m map[string]any) { delete(m, "policy") })
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultStore().Policy
	if s.Policy != want {
		t.Fatalf("policy omitida deveria herdar defaults %+v, veio %+v", want, s.Policy)
	}
}

func TestLoadStorePolicyNullGetsDefaults(t *testing.T) {
	path := mutateStore(t, func(m map[string]any) { m["policy"] = nil })
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Policy != DefaultStore().Policy {
		t.Fatalf("policy null deveria herdar defaults, veio %+v", s.Policy)
	}
}

func TestLoadStoreRejectsBadFingerprint(t *testing.T) {
	for _, fp := range []string{
		"0123456789abcdef",                          // sem prefixo
		"sha256:0123",                               // algoritmo errado
		"SHA3-256:" + strings.Repeat("a", 64),       // prefixo é case-sensitive
		"sha3-256:",                                 // vazio após o prefixo
		"",                                          // vazio
		" sha3-256:" + strings.Repeat("a", 64),      // espaço à esquerda
		"sha3-256:" + strings.Repeat("a", 63),       // curto
		"sha3-256:" + strings.Repeat("a", 65),       // longo
		"sha3-256:" + strings.Repeat("g", 64),       // não-hex
		"sha3-256:" + strings.Repeat("a", 63) + " ", // espaço à direita
		"sha3-256:0x" + strings.Repeat("a", 62),     // prefixo 0x não é hex puro
	} {
		path := mutateStore(t, func(m map[string]any) {
			m["roots"].([]any)[0].(map[string]any)["fingerprint"] = fp
		})
		if _, err := LoadStore(path); err == nil {
			t.Fatalf("fingerprint %q deveria falhar", fp)
		} else if !strings.Contains(err.Error(), "fingerprint") {
			t.Fatalf("erro deveria mencionar fingerprint: %v", err)
		}
	}
}

func TestLoadStoreRejectsUppercaseFingerprint(t *testing.T) {
	// Decisão: fingerprint é exigido em hex minúsculo — o formato canônico
	// que pqc.publicKeyFingerprint produz e com que IsTrustedRoot casa por
	// match exato. Uppercase é rejeitado com erro claro, não normalizado.
	path := mutateStore(t, func(m map[string]any) {
		m["roots"].([]any)[0].(map[string]any)["fingerprint"] =
			"sha3-256:" + strings.Repeat("A", 64)
	})
	_, err := LoadStore(path)
	if err == nil {
		t.Fatal("fingerprint uppercase deveria falhar")
	}
	if !strings.Contains(err.Error(), "minúsculo") {
		t.Fatalf("erro deveria orientar que o hash deve ser minúsculo: %v", err)
	}
}

func TestLoadStoreRejectsUnknownFields(t *testing.T) {
	// Hardening: chave desconhecida não pode relaxar a política
	// silenciosamente — typo "polici" deixaria policy de fora e herdaria os
	// defaults permissivos (warn-allow/best-effort), um downgrade mudo.
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"typo em policy", func(m map[string]any) {
			m["polici"] = m["policy"]
			delete(m, "policy")
		}},
		{"chave extra top-level", func(m map[string]any) {
			m["extra"] = true
		}},
		{"typo dentro de policy", func(m map[string]any) {
			m["policy"].(map[string]any)["min_signaturez"] = 2
		}},
		{"typo dentro de root", func(m map[string]any) {
			m["roots"].([]any)[0].(map[string]any)["fingerprin"] = testFingerprint
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := mutateStore(t, tc.mutate)
			if _, err := LoadStore(path); err == nil {
				t.Fatal("chave desconhecida deveria falhar, não ser ignorada")
			}
		})
	}
}

func TestLoadStoreRejectsTrailingData(t *testing.T) {
	// Unmarshal rejeitava lixo após o objeto; o Decoder estrito deve manter
	// a mesma postura.
	for _, body := range []string{
		`{"version":1,"roots":[],"policy":{"unsigned":"deny","revocation":"required","min_signatures":1}} trailing`,
		`{"version":1,"roots":[],"policy":{"unsigned":"deny","revocation":"required","min_signatures":1}} {}`,
	} {
		path := writeStore(t, body)
		if _, err := LoadStore(path); err == nil {
			t.Fatalf("dados após o objeto JSON deveriam falhar: %q", body)
		}
	}
}

func TestLoadStoreRejectsBadNotAfter(t *testing.T) {
	path := mutateStore(t, func(m map[string]any) {
		m["roots"].([]any)[0].(map[string]any)["not_after"] = "amanha de tarde"
	})
	if _, err := LoadStore(path); err == nil {
		t.Fatal("not_after não-RFC3339 deveria falhar")
	} else if !strings.Contains(err.Error(), "not_after") {
		t.Fatalf("erro deveria mencionar not_after: %v", err)
	}
}

func TestLoadStoreAcceptsEmptyNotAfter(t *testing.T) {
	// not_after vazio = raiz sem expiração (laboratório) — decisão do formato.
	path := mutateStore(t, func(m map[string]any) {
		m["roots"].([]any)[0].(map[string]any)["not_after"] = ""
	})
	if _, err := LoadStore(path); err != nil {
		t.Fatalf("not_after vazio deveria ser aceito: %v", err)
	}
}

func TestLoadStoreAcceptsRootsOmitted(t *testing.T) {
	path := mutateStore(t, func(m map[string]any) { delete(m, "roots") })
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Roots) != 0 {
		t.Fatalf("roots omitido deveria carregar vazio, tem %d", len(s.Roots))
	}
}

func TestLoadStoreRejectsOversized(t *testing.T) {
	path := writeStore(t, bytes.Repeat([]byte("x"), maxStoreSize+1))
	_, err := LoadStore(path)
	if err == nil || !strings.Contains(err.Error(), "tamanho máximo") {
		t.Fatalf("arquivo gigante deveria falhar por tamanho: %v", err)
	}
}

func TestIsTrustedRoot(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s := &Store{
		Version: 1,
		Roots: []Root{
			{Fingerprint: testFingerprint, Label: "vigente", NotAfter: "2027-01-01T00:00:00Z"},
			{Fingerprint: "sha3-256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", Label: "sem expiração"},
			{Fingerprint: "sha3-256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", Label: "vencida", NotAfter: "2025-01-01T00:00:00Z"},
		},
		Policy: DefaultStore().Policy,
	}
	cases := []struct {
		name        string
		fingerprint string
		at          time.Time
		want        bool
	}{
		{"fingerprint vigente", testFingerprint, now, true},
		{"fingerprint desconhecido", "sha3-256:0000000000000000000000000000000000000000000000000000000000000000", now, false},
		{"vencida", "sha3-256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", now, false},
		{"sem expiração", "sha3-256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", now, true},
		{"sem expiração no futuro distante", "sha3-256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", now.AddDate(500, 0, 0), true},
		{"vigente antes do prazo", testFingerprint, now.AddDate(-1, 0, 0), true},
	}
	for _, tc := range cases {
		if got := s.IsTrustedRoot(tc.fingerprint, tc.at); got != tc.want {
			t.Fatalf("%s: IsTrustedRoot=%v, esperado %v", tc.name, got, tc.want)
		}
	}
}

func TestIsTrustedRootAtExactExpiry(t *testing.T) {
	// at == not_after já está vencido: a janela é [_, not_after), mesmo
	// critério de pqc.VerifyCertificate.
	na := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	s := &Store{
		Version: 1,
		Roots:   []Root{{Fingerprint: testFingerprint, NotAfter: na.Format(time.RFC3339)}},
		Policy:  DefaultStore().Policy,
	}
	if s.IsTrustedRoot(testFingerprint, na.Add(-time.Second)) != true {
		t.Fatal("um segundo antes deveria ser confiável")
	}
	if s.IsTrustedRoot(testFingerprint, na) != false {
		t.Fatal("exatamente em not_after não deveria ser confiável")
	}
}

func TestIsTrustedRootMatchIsExact(t *testing.T) {
	// Match exato: caixa diferente ou espaço extra não confiam.
	s := &Store{
		Version: 1,
		Roots:   []Root{{Fingerprint: testFingerprint}},
		Policy:  DefaultStore().Policy,
	}
	now := time.Now()
	for _, fp := range []string{
		strings.ToUpper(testFingerprint),
		testFingerprint + " ",
		" " + testFingerprint,
		"",
	} {
		if s.IsTrustedRoot(fp, now) {
			t.Fatalf("fingerprint %q não deveria casar", fp)
		}
	}
}

func TestIsTrustedRootFailsClosedOnBadNotAfter(t *testing.T) {
	// Store montado à mão sem Validate pode carregar not_after inválido:
	// fecha a porta em vez de confiar.
	s := &Store{
		Version: 1,
		Roots:   []Root{{Fingerprint: testFingerprint, NotAfter: "data ruim"}},
		Policy:  DefaultStore().Policy,
	}
	if s.IsTrustedRoot(testFingerprint, time.Now()) {
		t.Fatal("not_after inválido não deveria confiar")
	}
}

func TestIsTrustedRootEmptyStore(t *testing.T) {
	s := DefaultStore()
	if s.IsTrustedRoot(testFingerprint, time.Now()) {
		t.Fatal("store sem roots não deveria confiar em nada")
	}
	var nilStore *Store
	if nilStore.IsTrustedRoot(testFingerprint, time.Now()) {
		t.Fatal("store nil não deveria confiar em nada")
	}
}
