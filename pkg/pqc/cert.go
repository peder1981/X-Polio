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

import (
	"crypto/rand"
	"crypto/sha3"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const certificateVersion = 2

// BuildClaims é o bloco de metadados de build do certificado v2 (claims
// xplic): qual ferramenta compilou, em qual host e em qual commit. Cada
// campo é texto livre e entra no corpo canônico assinado quando presente.
type BuildClaims struct {
	Compiler string `json:"compiler,omitempty"`
	Host     string `json:"host,omitempty"`
	Commit   string `json:"commit,omitempty"`
}

// Certificate is a compact signed attestation for keys and operational
// identities. It is intentionally not X.509: the goal is a transparent,
// auditable certification object for X-Polio tooling and laboratory use.
//
// AppID, Build e Capabilities são as claims xplic opcionais do v2
// (identidade de aplicação e metadados de build): omitempty, então um
// certificado sem claims serializa exatamente como antes — e quando
// presentes fazem parte do corpo canônico assinado (são claims assinadas).
type Certificate struct {
	Version            int          `json:"version"`
	ID                 string       `json:"id"`
	Issuer             string       `json:"issuer"`
	Subject            string       `json:"subject"`
	SubjectAlgorithm   string       `json:"subject_algorithm"`
	SubjectPublicKey   string       `json:"subject_public_key"`
	AppID              string       `json:"app_id,omitempty"`
	Build              *BuildClaims `json:"build,omitempty"`
	Capabilities       []string     `json:"capabilities,omitempty"`
	NotBefore          string       `json:"not_before"`
	NotAfter           string       `json:"not_after"`
	SignatureAlgorithm string       `json:"signature_algorithm,omitempty"`
	Signature          string       `json:"signature,omitempty"`
}

// CertClaims carrega as claims xplic opcionais gravadas no certificado v2
// na emissão: identidade da aplicação, capabilities assinadas e metadados
// de build. Campos vazios não são serializados.
type CertClaims struct {
	AppID        string
	Capabilities []string
	Build        *BuildClaims
}

// CertIssuer é o emissor de certificado que assina sem expor a chave
// privada — a mesma forma de keystore.Signer. Permite emitir certificados
// com chaves em providers (key file v2 cifrado, HSM futuro) sem extrair
// material privado.
type CertIssuer interface {
	Algorithm() string
	// Public devolve a chave pública do emissor.
	Public() []byte
	Sign(msg []byte) ([]byte, error)
}

// keyPairIssuer adapta um *KeyPair (material privado em claro) ao
// contrato CertIssuer — mantém IssueCertificate/IssueCertificateChain
// funcionando para quem já detém os bytes da chave.
type keyPairIssuer struct{ kp *KeyPair }

func (s keyPairIssuer) Algorithm() string { return s.kp.Algorithm }
func (s keyPairIssuer) Public() []byte    { return s.kp.Public }
func (s keyPairIssuer) Sign(msg []byte) ([]byte, error) {
	return Sign(s.kp.Algorithm, s.kp.Private, msg)
}

func publicKeyFingerprint(algorithm string, publicKey []byte) string {
	h := sha3.New256()
	writeLengthPrefixed(h, []byte(algorithm))
	writeLengthPrefixed(h, publicKey)
	return "sha3-256:" + hex.EncodeToString(h.Sum(nil))
}

// PublicKeyFingerprint devolve o identificador canônico de uma chave
// pública ("sha3-256:"+hex minúsculo sobre alg||pk com length-prefix) — o
// mesmo formato gravado em Certificate.Issuer, exigido pelas roots do
// trust store e usado por CRLs para revogar subjects. Exportada para que
// pkg/trust compute fingerprints de subjects sem reimplementar o formato.
func PublicKeyFingerprint(algorithm string, publicKey []byte) string {
	return publicKeyFingerprint(algorithm, publicKey)
}

func canonicalCertificate(cert *Certificate) ([]byte, error) {
	copyCert := *cert
	// signature_algorithm é unsigned-by-design: verify o pina a
	// issuer.Algorithm antes de qualquer uso, e incluí-lo no corpo mudaria a
	// canonicalização de artefatos v1 existentes.
	copyCert.SignatureAlgorithm = ""
	copyCert.Signature = ""
	return json.Marshal(copyCert)
}

// IssueCertificate creates a certificate signed by issuer, with the subject
// key in the same algorithm as the issuing key. It emits the current format
// version; to certify a subject in a different algorithm (cross-algorithm
// chains), use IssueCertificateChain.
func IssueCertificate(issuer *KeyPair, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration) (*Certificate, error) {
	if issuer == nil || len(issuer.Private) == 0 || len(issuer.Public) == 0 {
		return nil, errors.New("chave do emissor ausente")
	}
	return issueCertificate(keyPairIssuer{issuer}, issuer.Algorithm, subject, subjectPublicKey, notBefore, ttl, nil)
}

// IssueCertificateChain creates a certificate signed by issuer whose subject
// may use a signature algorithm different from the issuer's, enabling
// certificate chains that migrate between algorithms link by link.
func IssueCertificateChain(issuer *KeyPair, subjectAlg, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration) (*Certificate, error) {
	if issuer == nil || len(issuer.Private) == 0 || len(issuer.Public) == 0 {
		return nil, errors.New("chave do emissor ausente")
	}
	return issueCertificate(keyPairIssuer{issuer}, subjectAlg, subject, subjectPublicKey, notBefore, ttl, nil)
}

// IssueCertificateWithClaims emite um certificado v2 assinado por signer
// (sem expor a chave privada), com subjectAlg podendo diferir do algoritmo
// do emissor — elo cross-algorithm como em IssueCertificateChain — e as
// claims xplic opcionais incorporadas ao corpo canônico assinado.
// claims nil emite o certificado sem claims.
func IssueCertificateWithClaims(signer CertIssuer, subjectAlg, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration, claims *CertClaims) (*Certificate, error) {
	return issueCertificate(signer, subjectAlg, subject, subjectPublicKey, notBefore, ttl, claims)
}

func issueCertificate(issuer CertIssuer, subjectAlg, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration, claims *CertClaims) (*Certificate, error) {
	if issuer == nil || issuer.Algorithm() == "" || len(issuer.Public()) == 0 {
		return nil, errors.New("chave do emissor ausente")
	}
	// O nome do algoritmo do emissor vai para cert.Issuer (fingerprint) e
	// cert.SignatureAlgorithm — canonicalizar garante que trust stores e
	// CRLs (que registram fingerprints computados do nome canônico)
	// batam mesmo com um Signer que reporte nome fora do padrão.
	issuerAlg, err := canonicalSignatureAlgorithm(issuer.Algorithm())
	if err != nil {
		return nil, fmt.Errorf("algoritmo do emissor: %w", err)
	}
	if subject == "" {
		return nil, errors.New("subject ausente")
	}
	if ttl <= 0 {
		return nil, errors.New("ttl deve ser positivo")
	}
	subjectAlg, err = canonicalSignatureAlgorithm(subjectAlg)
	if err != nil {
		return nil, err
	}
	wantPK, err := signaturePublicKeySize(subjectAlg)
	if err != nil {
		return nil, err
	}
	if len(subjectPublicKey) != wantPK {
		return nil, fmt.Errorf("subject_public_key com tamanho %d, esperado %d", len(subjectPublicKey), wantPK)
	}
	notAfter := notBefore.Add(ttl)
	if notAfter.Year() > 9999 {
		return nil, errors.New("not_after excede o ano 9999 e não é representável em RFC3339")
	}
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, err
	}
	cert := &Certificate{
		Version:          certificateVersion,
		ID:               hex.EncodeToString(idBytes),
		Issuer:           publicKeyFingerprint(issuerAlg, issuer.Public()),
		Subject:          subject,
		SubjectAlgorithm: subjectAlg,
		SubjectPublicKey: base64.StdEncoding.EncodeToString(subjectPublicKey),
		NotBefore:        notBefore.UTC().Format(time.RFC3339),
		NotAfter:         notAfter.UTC().Format(time.RFC3339),
	}
	if err := applyClaims(cert, claims); err != nil {
		return nil, err
	}
	body, err := canonicalCertificate(cert)
	if err != nil {
		return nil, err
	}
	sig, err := issuer.Sign(body)
	if err != nil {
		return nil, err
	}
	cert.SignatureAlgorithm = issuerAlg
	cert.Signature = base64.StdEncoding.EncodeToString(sig)
	return cert, nil
}

// applyClaims copia as claims xplic para o certificado antes da
// canonicalização/assinatura — entram no objeto assinado (são claims
// assinadas). Capabilities vazias ou só com espaços são rejeitadas na
// emissão; um Build sem nenhum campo preenchido é descartado (não
// serializa "{}" no JSON canônico).
func applyClaims(cert *Certificate, claims *CertClaims) error {
	if claims == nil {
		return nil
	}
	cert.AppID = claims.AppID
	if len(claims.Capabilities) > 0 {
		caps := append([]string(nil), claims.Capabilities...)
		for i, c := range caps {
			caps[i] = strings.TrimSpace(c)
			if caps[i] == "" {
				return fmt.Errorf("capabilities[%d] vazia", i)
			}
		}
		cert.Capabilities = caps
	}
	if b := claims.Build; b != nil && (b.Compiler != "" || b.Host != "" || b.Commit != "") {
		build := *b
		cert.Build = &build
	}
	return nil
}

// VerifyCertificate validates structure, validity window and issuer signature.
// The issuer key carries the expected algorithm explicitly; the certificate
// cannot renegotiate it. Version 1 keeps the legacy rule requiring subject and
// issuer in the same algorithm; version 2 allows cross-algorithm subjects.
func VerifyCertificate(cert *Certificate, issuer *KeyPair, at time.Time) error {
	if cert == nil {
		return errors.New("certificado ausente")
	}
	if issuer == nil || issuer.Algorithm == "" || len(issuer.Public) == 0 {
		return errors.New("chave pública do emissor ausente")
	}
	if cert.Version < 1 || cert.Version > certificateVersion {
		return fmt.Errorf("versão de certificado %d não suportada", cert.Version)
	}
	if cert.ID == "" {
		return errors.New("certificado sem id")
	}
	if cert.Subject == "" {
		return errors.New("certificado sem subject")
	}
	if cert.SignatureAlgorithm == "" || cert.Signature == "" {
		return errors.New("certificado sem assinatura")
	}
	if cert.SignatureAlgorithm != issuer.Algorithm {
		return fmt.Errorf("algoritmo do certificado %q difere da chave do emissor %q", cert.SignatureAlgorithm, issuer.Algorithm)
	}
	nb, err := time.Parse(time.RFC3339, cert.NotBefore)
	if err != nil {
		return fmt.Errorf("not_before inválido: %w", err)
	}
	na, err := time.Parse(time.RFC3339, cert.NotAfter)
	if err != nil {
		return fmt.Errorf("not_after inválido: %w", err)
	}
	if !na.After(nb) {
		return errors.New("janela de validade inválida")
	}
	if at.Before(nb) || !at.Before(na) {
		return errors.New("certificado fora da janela de validade")
	}
	if cert.Issuer != publicKeyFingerprint(issuer.Algorithm, issuer.Public) {
		return errors.New("fingerprint do emissor não corresponde à chave informada")
	}
	if cert.Version == 1 && cert.SubjectAlgorithm != cert.SignatureAlgorithm {
		return errors.New("versão 1 exige subject e issuer no mesmo algoritmo")
	}
	subjectPK, err := base64.StdEncoding.DecodeString(cert.SubjectPublicKey)
	if err != nil {
		return fmt.Errorf("subject_public_key inválida: %w", err)
	}
	wantPK, err := signaturePublicKeySize(cert.SubjectAlgorithm)
	if err != nil {
		return err
	}
	if len(subjectPK) != wantPK {
		return fmt.Errorf("subject_public_key com tamanho %d, esperado %d", len(subjectPK), wantPK)
	}
	sig, err := base64.StdEncoding.DecodeString(cert.Signature)
	if err != nil {
		return fmt.Errorf("assinatura inválida: %w", err)
	}
	body, err := canonicalCertificate(cert)
	if err != nil {
		return err
	}
	return Verify(issuer.Algorithm, issuer.Public, body, sig)
}
