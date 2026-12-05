package pqc

import (
	"crypto/rand"
	"crypto/sha3"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const certificateVersion = 2

// Certificate is a compact signed attestation for keys and operational
// identities. It is intentionally not X.509: the goal is a transparent,
// auditable certification object for X-Polio tooling and laboratory use.
type Certificate struct {
	Version            int    `json:"version"`
	ID                 string `json:"id"`
	Issuer             string `json:"issuer"`
	Subject            string `json:"subject"`
	SubjectAlgorithm   string `json:"subject_algorithm"`
	SubjectPublicKey   string `json:"subject_public_key"`
	NotBefore          string `json:"not_before"`
	NotAfter           string `json:"not_after"`
	SignatureAlgorithm string `json:"signature_algorithm,omitempty"`
	Signature          string `json:"signature,omitempty"`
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
	if issuer == nil {
		return nil, errors.New("chave do emissor ausente")
	}
	return issueCertificate(issuer, issuer.Algorithm, subject, subjectPublicKey, notBefore, ttl)
}

// IssueCertificateChain creates a certificate signed by issuer whose subject
// may use a signature algorithm different from the issuer's, enabling
// certificate chains that migrate between algorithms link by link.
func IssueCertificateChain(issuer *KeyPair, subjectAlg, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration) (*Certificate, error) {
	return issueCertificate(issuer, subjectAlg, subject, subjectPublicKey, notBefore, ttl)
}

func issueCertificate(issuer *KeyPair, subjectAlg, subject string, subjectPublicKey []byte, notBefore time.Time, ttl time.Duration) (*Certificate, error) {
	if issuer == nil || len(issuer.Private) == 0 || len(issuer.Public) == 0 {
		return nil, errors.New("chave do emissor ausente")
	}
	if subject == "" {
		return nil, errors.New("subject ausente")
	}
	if ttl <= 0 {
		return nil, errors.New("ttl deve ser positivo")
	}
	subjectAlg, err := canonicalSignatureAlgorithm(subjectAlg)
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
		Issuer:           publicKeyFingerprint(issuer.Algorithm, issuer.Public),
		Subject:          subject,
		SubjectAlgorithm: subjectAlg,
		SubjectPublicKey: base64.StdEncoding.EncodeToString(subjectPublicKey),
		NotBefore:        notBefore.UTC().Format(time.RFC3339),
		NotAfter:         notAfter.UTC().Format(time.RFC3339),
	}
	body, err := canonicalCertificate(cert)
	if err != nil {
		return nil, err
	}
	sig, err := Sign(issuer.Algorithm, issuer.Private, body)
	if err != nil {
		return nil, err
	}
	cert.SignatureAlgorithm = issuer.Algorithm
	cert.Signature = base64.StdEncoding.EncodeToString(sig)
	return cert, nil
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
