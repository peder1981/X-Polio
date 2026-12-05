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

// Package trust guarda a política de confiança do verificador: quais
// fingerprints de chave pública são raízes âncora e como tratar artefatos
// sem assinatura ou sem checagem de revogação. O store é escrito pelo
// operador — não há SaveStore por decisão de escopo (YAGNI) — e lido pela
// verificação de cadeia e pela CLI.
package trust

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const (
	// storeVersion é a única versão de formato suportada.
	storeVersion = 1
	// maxStoreSize limita a leitura: um trust store JSON nunca passa disso.
	maxStoreSize = 1 << 20 // 1 MiB
	// fingerprintPrefix é o formato produzido por pqc.publicKeyFingerprint
	// ("sha3-256:"+hex); roots só aceitam fingerprints nesse formato.
	fingerprintPrefix = "sha3-256:"
	// fingerprintHexLen é o tamanho do hash sha3-256 em hex (32 bytes).
	fingerprintHexLen = 64
)

// Valores válidos de Policy.Unsigned.
const (
	// UnsignedDeny rejeita artefato sem assinatura.
	UnsignedDeny = "deny"
	// UnsignedWarnAllow aceita artefato sem assinatura com aviso.
	UnsignedWarnAllow = "warn-allow"
)

// Valores válidos de Policy.Revocation.
const (
	// RevocationRequired exige checagem de revogação bem-sucedida.
	RevocationRequired = "required"
	// RevocationBestEffort tolera falha na checagem de revogação.
	RevocationBestEffort = "best-effort"
)

// Policy define como o verificador trata artefatos fora do ideal de
// assinatura. Semântica de mescla no JSON: "policy" ausente (ou null) herda
// os defaults de DefaultStore inteiros; "policy" presente é explícita e
// todos os campos devem ser válidos — campo vazio/zero não herda default.
type Policy struct {
	Unsigned      string `json:"unsigned"`       // UnsignedDeny | UnsignedWarnAllow
	Revocation    string `json:"revocation"`     // RevocationRequired | RevocationBestEffort
	MinSignatures int    `json:"min_signatures"` // >= 1
}

// Root é uma raiz de confiança identificada pelo fingerprint da chave
// pública no formato canônico produzido por pqc: "sha3-256:" + 64
// caracteres hex minúsculos (maiúsculas são rejeitadas, não normalizadas —
// IsTrustedRoot casa por match exato). NotAfter em RFC3339 limita a
// vigência; NotAfter vazio significa raiz sem expiração — aceito para
// raízes de laboratório, mas raízes de produção devem sempre carregar
// prazo.
type Root struct {
	Fingerprint string `json:"fingerprint"`
	Label       string `json:"label"`
	NotAfter    string `json:"not_after"`
}

// Store é o trust store versionado (formato v1).
type Store struct {
	Version int    `json:"version"`
	Roots   []Root `json:"roots"`
	Policy  Policy `json:"policy"`
}

// DefaultStore devolve a política padrão usada quando não há arquivo de
// trust store: artefato sem assinatura é aceito com aviso, revogação é
// best-effort, uma assinatura basta e nenhuma raiz é confiável.
func DefaultStore() *Store {
	return &Store{
		Version: storeVersion,
		Policy: Policy{
			Unsigned:      UnsignedWarnAllow,
			Revocation:    RevocationBestEffort,
			MinSignatures: 1,
		},
	}
}

// storeJSON é a forma de fio do Store: Policy como ponteiro distingue
// "policy ausente/null" (herdar defaults) de "policy presente" (validar
// campo a campo, sem mescla parcial).
type storeJSON struct {
	Version int     `json:"version"`
	Roots   []Root  `json:"roots"`
	Policy  *Policy `json:"policy"`
}

// LoadStore lê o trust store de path e o valida. O store é opcional:
// arquivo ausente devolve DefaultStore sem erro. JSON malformado, arquivo
// acima do tamanho máximo, versão desconhecida ou conteúdo inválido
// retornam erro.
func LoadStore(path string) (*Store, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultStore(), nil
		}
		return nil, fmt.Errorf("trust: ler trust store: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(f, maxStoreSize+1))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("trust: ler trust store: %w", err)
	}
	if len(body) > maxStoreSize {
		return nil, fmt.Errorf("trust: trust store excede o tamanho máximo de %d bytes", maxStoreSize)
	}
	var wire storeJSON
	// DisallowUnknownFields é postura de segurança, não só higiene: um typo
	// de chave (ex.: "polici") faria a policy cair fora do parse e herdar
	// os defaults permissivos — downgrade silencioso da política.
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&wire); err != nil {
		return nil, fmt.Errorf("trust: trust store inválido: %w", err)
	}
	if dec.More() {
		return nil, errors.New("trust: trust store inválido: dados após o objeto JSON")
	}
	s := &Store{Version: wire.Version, Roots: wire.Roots, Policy: DefaultStore().Policy}
	if wire.Policy != nil {
		s.Policy = *wire.Policy
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate confere o store campo a campo. LoadStore chama Validate
// sempre; quem monta um Store em memória deve chamá-lo antes de confiar
// no conteúdo.
func (s *Store) Validate() error {
	if s == nil {
		return errors.New("trust: store ausente")
	}
	if s.Version != storeVersion {
		return fmt.Errorf("trust: versão de trust store %d não suportada", s.Version)
	}
	switch s.Policy.Unsigned {
	case UnsignedDeny, UnsignedWarnAllow:
	default:
		return fmt.Errorf("trust: policy.unsigned %q inválido; esperado %q ou %q", s.Policy.Unsigned, UnsignedDeny, UnsignedWarnAllow)
	}
	switch s.Policy.Revocation {
	case RevocationRequired, RevocationBestEffort:
	default:
		return fmt.Errorf("trust: policy.revocation %q inválido; esperado %q ou %q", s.Policy.Revocation, RevocationRequired, RevocationBestEffort)
	}
	if s.Policy.MinSignatures < 1 {
		return fmt.Errorf("trust: policy.min_signatures %d inválido; esperado >= 1", s.Policy.MinSignatures)
	}
	for i, r := range s.Roots {
		if err := validateFingerprint(r.Fingerprint); err != nil {
			return fmt.Errorf("trust: roots[%d].fingerprint %q inválido: %w", i, r.Fingerprint, err)
		}
		if r.NotAfter != "" {
			if _, err := time.Parse(time.RFC3339, r.NotAfter); err != nil {
				return fmt.Errorf("trust: roots[%d].not_after inválido: %w", i, err)
			}
		}
	}
	return nil
}

// validateFingerprint exige o formato canônico de pqc.publicKeyFingerprint:
// "sha3-256:" + exatamente 64 caracteres hex minúsculos. Maiúsculas são
// rejeitadas em vez de normalizadas — o match de IsTrustedRoot é exato e o
// canônico da emissão é minúsculo; aceitar as duas formas criaria duas
// grafias para a mesma raiz.
func validateFingerprint(fp string) error {
	if !strings.HasPrefix(fp, fingerprintPrefix) {
		return fmt.Errorf("esperado prefixo %q", fingerprintPrefix)
	}
	h := fp[len(fingerprintPrefix):]
	if len(h) != fingerprintHexLen {
		return fmt.Errorf("hash com %d caracteres, esperado %d hex", len(h), fingerprintHexLen)
	}
	for _, c := range h {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
			return errors.New("hash deve ser hex minúsculo (formato canônico de pqc)")
		default:
			return fmt.Errorf("caractere %q não é hex", c)
		}
	}
	return nil
}

// IsTrustedRoot reporta se fingerprint é uma raiz de confiança vigente no
// instante at: match exato do fingerprint e not_after não vencido. A
// janela é [_, not_after), mesmo critério de pqc.VerifyCertificate — at
// igual a not_after já está vencido. not_after vazio significa raiz sem
// expiração. Um not_after inválido — possível apenas em store montado sem
// Validate — fecha a porta: a raiz não é confiável.
func (s *Store) IsTrustedRoot(fingerprint string, at time.Time) bool {
	if s == nil {
		return false
	}
	for _, r := range s.Roots {
		if r.Fingerprint != fingerprint {
			continue
		}
		if r.NotAfter == "" {
			return true
		}
		na, err := time.Parse(time.RFC3339, r.NotAfter)
		if err != nil {
			return false
		}
		return at.Before(na)
	}
	return false
}
