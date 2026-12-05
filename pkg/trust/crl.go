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
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
)

const (
	// crlVersion é a única versão de formato de CRL suportada.
	crlVersion = 1
	// crlDomain é o contexto de objeto embutido no payload assinado —
	// impede que a assinatura de uma CRL seja aceita sobre outro artefato
	// JSON com bytes coincidentes (o domínio de pqc.Sign amarra algoritmo,
	// não o tipo do objeto). Mesmo padrão de domínio de pkg/pqc.
	crlDomain = "XPolio-CRL-v1"
	// maxCRLSize limita a leitura de arquivo: uma CRL JSON nunca passa
	// disso (mesmo teto do trust store).
	maxCRLSize = 1 << 20 // 1 MiB
)

// CRLEntry identifica um certificado revogado pelo fingerprint canônico
// da chave pública do subject (formato pqc.PublicKeyFingerprint:
// "sha3-256:"+64 hex minúsculos) e o motivo textual da revogação.
type CRLEntry struct {
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason"`
}

// CRL é a lista de revogação assinada (formato v1) aceita por ChainVerify.
// Issuer é o fingerprint canônico da chave do emissor da CRL — define se a
// lista é "aplicável" a um elo da cadeia (CRL emitida pelo emissor do elo)
// e qual chave a verifica. A assinatura cobre a serialização canônica dos
// campos sem `signature`, envolvida no contexto XPolio-CRL-v1.
type CRL struct {
	Version   int        `json:"version"`            // crlVersion
	Issuer    string     `json:"issuer_fingerprint"` // fingerprint canônico do emissor
	IssuedAt  string     `json:"issued_at"`          // RFC3339
	Revoked   []CRLEntry `json:"revoked"`
	Signature string     `json:"signature"` // base64
}

// canonicalCRL serializa a CRL sem a assinatura — o corpo coberto pela
// assinatura. Mesmo padrão de pqc.canonicalCertificate: cópia rasa com o
// campo zerado, encoding/json determinístico sobre struct.
func canonicalCRL(crl *CRL) ([]byte, error) {
	copyCRL := *crl
	copyCRL.Signature = ""
	return json.Marshal(copyCRL)
}

// crlSignaturePayload envolve o corpo canônico com o contexto de objeto:
// length-prefix big-endian de 8 bytes + "XPolio-CRL-v1" + JSON canônico.
// Sem isso, uma CRL assinada poderia ser apresentada como outro artefato
// JSON que serializasse para os mesmos bytes.
func crlSignaturePayload(canonical []byte) []byte {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(crlDomain)))
	payload := make([]byte, 0, len(n)+len(crlDomain)+len(canonical))
	payload = append(payload, n[:]...)
	payload = append(payload, crlDomain...)
	payload = append(payload, canonical...)
	return payload
}

// validateCRLEntries exige fingerprint canônico em cada entrada — a mesma
// regra de formato do trust store (validateFingerprint): "sha3-256:" + 64
// hex minúsculos, sem normalização de caixa.
func validateCRLEntries(revoked []CRLEntry) error {
	for i, e := range revoked {
		if err := validateFingerprint(e.Fingerprint); err != nil {
			return fmt.Errorf("revoked[%d].fingerprint %q inválido: %w", i, e.Fingerprint, err)
		}
	}
	return nil
}

// keyPairCRLIssuer adapta um *pqc.KeyPair (material privado em claro) ao
// contrato pqc.CertIssuer para a emissão interna por IssueCRL.
type keyPairCRLIssuer struct{ kp *pqc.KeyPair }

func (s keyPairCRLIssuer) Algorithm() string { return s.kp.Algorithm }
func (s keyPairCRLIssuer) Public() []byte    { return s.kp.Public }
func (s keyPairCRLIssuer) Sign(msg []byte) ([]byte, error) {
	return pqc.Sign(s.kp.Algorithm, s.kp.Private, msg)
}

// IssueCRL emite uma CRL v1 assinada por issuer, com Issuer =
// pqc.PublicKeyFingerprint(issuer) e issued_at = at em RFC3339 UTC.
// Entradas com fingerprint fora do formato canônico são rejeitadas na
// emissão — uma CRL inválida não deve nem nascer.
func IssueCRL(issuer *pqc.KeyPair, revoked []CRLEntry, at time.Time) (*CRL, error) {
	if issuer == nil || len(issuer.Private) == 0 || len(issuer.Public) == 0 {
		return nil, errors.New("trust: chave do emissor da CRL ausente")
	}
	return issueCRL(keyPairCRLIssuer{issuer}, revoked, at)
}

// IssueCRLWithSigner emite uma CRL v1 assinada por signer sem expor a
// chave privada (key file v2 via keystore.Signer, HSM futuro). Mesma
// semântica de IssueCRL.
func IssueCRLWithSigner(signer pqc.CertIssuer, revoked []CRLEntry, at time.Time) (*CRL, error) {
	if signer == nil || signer.Algorithm() == "" || len(signer.Public()) == 0 {
		return nil, errors.New("trust: chave do emissor da CRL ausente")
	}
	return issueCRL(signer, revoked, at)
}

func issueCRL(signer pqc.CertIssuer, revoked []CRLEntry, at time.Time) (*CRL, error) {
	if at.Year() > 9999 {
		return nil, errors.New("trust: issued_at excede o ano 9999 e não é representável em RFC3339")
	}
	if err := validateCRLEntries(revoked); err != nil {
		return nil, fmt.Errorf("trust: %w", err)
	}
	crl := &CRL{
		Version:  crlVersion,
		Issuer:   pqc.PublicKeyFingerprint(signer.Algorithm(), signer.Public()),
		IssuedAt: at.UTC().Format(time.RFC3339),
		Revoked:  revoked,
	}
	body, err := canonicalCRL(crl)
	if err != nil {
		return nil, err
	}
	sig, err := signer.Sign(crlSignaturePayload(body))
	if err != nil {
		return nil, err
	}
	crl.Signature = base64.StdEncoding.EncodeToString(sig)
	return crl, nil
}

// VerifyCRL valida estrutura e assinatura da CRL contra a chave pública do
// emissor. Confere version==1, Issuer==fingerprint da chave informada
// (binding emissor↔chave), issued_at RFC3339, fingerprints canônicos nas
// entradas e a assinatura pqc sobre o payload canônico com domínio
// XPolio-CRL-v1.
func VerifyCRL(crl *CRL, issuer *pqc.KeyPair) error {
	if crl == nil {
		return errors.New("trust: CRL ausente")
	}
	if issuer == nil || issuer.Algorithm == "" || len(issuer.Public) == 0 {
		return errors.New("trust: chave pública do emissor da CRL ausente")
	}
	if crl.Version != crlVersion {
		return fmt.Errorf("trust: versão de CRL %d não suportada", crl.Version)
	}
	if crl.Issuer != pqc.PublicKeyFingerprint(issuer.Algorithm, issuer.Public) {
		return errors.New("trust: fingerprint do emissor da CRL não corresponde à chave informada")
	}
	if _, err := time.Parse(time.RFC3339, crl.IssuedAt); err != nil {
		return fmt.Errorf("trust: issued_at inválido: %w", err)
	}
	if err := validateCRLEntries(crl.Revoked); err != nil {
		return fmt.Errorf("trust: %w", err)
	}
	if crl.Signature == "" {
		return errors.New("trust: CRL sem assinatura")
	}
	sig, err := base64.StdEncoding.DecodeString(crl.Signature)
	if err != nil {
		return fmt.Errorf("trust: assinatura da CRL inválida: %w", err)
	}
	body, err := canonicalCRL(crl)
	if err != nil {
		return err
	}
	return pqc.Verify(issuer.Algorithm, issuer.Public, crlSignaturePayload(body), sig)
}

// validateCRLShape confere os campos da CRL sem criptografia — usada por
// LoadCRL, que não tem a chave do emissor. A verificação de assinatura fica
// para VerifyCRL (direta ou via ChainVerify).
func validateCRLShape(crl *CRL) error {
	if crl.Version != crlVersion {
		return fmt.Errorf("versão %d não suportada", crl.Version)
	}
	if err := validateFingerprint(crl.Issuer); err != nil {
		return fmt.Errorf("issuer_fingerprint %q inválido: %w", crl.Issuer, err)
	}
	if _, err := time.Parse(time.RFC3339, crl.IssuedAt); err != nil {
		return fmt.Errorf("issued_at inválido: %w", err)
	}
	if err := validateCRLEntries(crl.Revoked); err != nil {
		return err
	}
	if crl.Signature == "" {
		return errors.New("sem assinatura")
	}
	if _, err := base64.StdEncoding.DecodeString(crl.Signature); err != nil {
		return fmt.Errorf("assinatura inválida: %w", err)
	}
	return nil
}

// LoadCRL lê e valida estruturalmente a CRL em path (campos, formatos,
// presença da assinatura — mas NÃO a verifica: a chave do emissor não está
// disponível aqui; VerifyCRL/ChainVerify fazem a checagem criptográfica).
// Todo erro carrega o nome do arquivo. Diferente do trust store, arquivo
// pedido explicitamente e ausente é erro, não default.
func LoadCRL(path string) (*CRL, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("trust: ler CRL %s: %w", path, err)
	}
	body, err := io.ReadAll(io.LimitReader(f, maxCRLSize+1))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("trust: ler CRL %s: %w", path, err)
	}
	if len(body) > maxCRLSize {
		return nil, fmt.Errorf("trust: CRL %s excede o tamanho máximo de %d bytes", path, maxCRLSize)
	}
	crl, err := parseCRL(body)
	if err != nil {
		return nil, fmt.Errorf("trust: CRL %s inválida: %w", path, err)
	}
	return crl, nil
}

// parseCRL decodifica e valida estruturalmente uma CRL v1 a partir dos
// bytes do arquivo — o caminho de parse inteiro de LoadCRL, sem a leitura
// (extraído para que FuzzCRL exercite exatamente o código de produção).
// DisallowUnknownFields, mesma postura do trust store: chave com typo
// não pode cair fora do parse silenciosamente.
func parseCRL(body []byte) (*CRL, error) {
	var crl CRL
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&crl); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, errors.New("dados após o objeto JSON")
	}
	if err := validateCRLShape(&crl); err != nil {
		return nil, err
	}
	return &crl, nil
}

// LoadCRLDir carrega todas as CRLs *.json de dir — o layout esperado é
// crl.d/*.json. Diretório ausente devolve lista vazia sem erro (CRL é
// opcional; a política required decide se a ausência falha). Arquivo
// malformado aborta com erro que nomeia o arquivo; não-JSON e
// subdiretórios são ignorados. A ordem é a de os.ReadDir (nome de
// arquivo), determinística.
func LoadCRLDir(dir string) ([]*CRL, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("trust: ler diretório de CRLs %s: %w", dir, err)
	}
	var out []*CRL
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		crl, err := LoadCRL(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, crl)
	}
	return out, nil
}

// IsRevoked reporta se fingerprint consta como revogado em qualquer CRL da
// lista. Semântica de revogação (decisão do review Q1): revogação é por
// CHAVE, com escopo global — uma chave comprometida deixa de ser confiável
// em qualquer certificado, então o match é sobre o fingerprint da chave e
// independe de qual emissor emitiu a CRL que a lista.
//
// ATENÇÃO: IsRevoked é lookup puro — não verifica assinatura. Quem consome
// (ChainVerify) deve alimentá-la apenas com CRLs já verificadas via
// VerifyCRL; honrar entradas de CRL não autenticada abriria DoS por
// revogação forjada. A busca é linear por match exato — volumes de CRL são
// pequenos no escopo v1; CRLs nil na lista são ignoradas.
func IsRevoked(fingerprint string, crls []*CRL) bool {
	for _, crl := range crls {
		if crl == nil {
			continue
		}
		for _, e := range crl.Revoked {
			if e.Fingerprint == fingerprint {
				return true
			}
		}
	}
	return false
}

// crlCoversIssuer reporta se existe ao menos uma CRL emitida por
// issuerFingerprint — o critério de "aplicável" usado pela política
// revocation=required. ChainVerify a alimenta só com CRLs verificadas, de
// modo que cobertura implica CRL íntegra.
func crlCoversIssuer(issuerFingerprint string, crls []*CRL) bool {
	for _, crl := range crls {
		if crl != nil && crl.Issuer == issuerFingerprint {
			return true
		}
	}
	return false
}
