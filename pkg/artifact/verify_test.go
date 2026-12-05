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

package artifact

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// Fixtures criptográficas reais: keypairs Ed25519 (rápidos), cadeia
// folha→intermediário→raiz emitida por pqc.IssueCertificate e trust store
// pinando o fingerprint da raiz. verifyBase é o instante fixo de
// verificação — dentro da janela de todos os certs emitidos com nb/ttl
// abaixo.
var (
	verifyBase = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	verifyTTL  = 24 * time.Hour
)

func verifyKeyPair(t *testing.T) *pqc.KeyPair {
	t.Helper()
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatalf("GenerateSignatureKeyPair: %v", err)
	}
	return kp
}

func verifyIssue(t *testing.T, issuer *pqc.KeyPair, subject string, subjectPK []byte, nb time.Time, ttl time.Duration) *pqc.Certificate {
	t.Helper()
	cert, err := pqc.IssueCertificate(issuer, subject, subjectPK, nb, ttl)
	if err != nil {
		t.Fatalf("IssueCertificate(%s): %v", subject, err)
	}
	return cert
}

// buildVerifyChain devolve folha→intermediário→raiz válidos em verifyBase
// e as chaves para pinar a raiz, assinar artefatos (folha) e emitir CRLs.
func buildVerifyChain(t *testing.T) (chain []*pqc.Certificate, rootKP, interKP, leafKP *pqc.KeyPair) {
	t.Helper()
	rootKP = verifyKeyPair(t)
	interKP = verifyKeyPair(t)
	leafKP = verifyKeyPair(t)
	nb := verifyBase.Add(-time.Hour)
	root := verifyIssue(t, rootKP, "CN=raiz-verify", rootKP.Public, nb, verifyTTL)
	inter := verifyIssue(t, rootKP, "CN=inter-verify", interKP.Public, nb, verifyTTL)
	leaf := verifyIssue(t, interKP, "CN=folha-verify", leafKP.Public, nb, verifyTTL)
	return []*pqc.Certificate{leaf, inter, root}, rootKP, interKP, leafKP
}

// verifyStore pinando a raiz kp com a política default (warn-allow,
// best-effort, min_signatures=1).
func verifyStore(kp *pqc.KeyPair) *trust.Store {
	s := trust.DefaultStore()
	s.Roots = []trust.Root{{Fingerprint: pqc.PublicKeyFingerprint(kp.Algorithm, kp.Public), Label: "raiz teste"}}
	return s
}

func verifyIssueCRL(t *testing.T, issuer *pqc.KeyPair, revoked []trust.CRLEntry) *trust.CRL {
	t.Helper()
	crl, err := trust.IssueCRL(issuer, revoked, verifyBase)
	if err != nil {
		t.Fatalf("IssueCRL: %v", err)
	}
	return crl
}

// signedArtifact grava payload e o assina com a folha da cadeia.
func signedArtifact(t *testing.T, dir, name string, payload []byte, leafKP *pqc.KeyPair, chain []*pqc.Certificate) string {
	t.Helper()
	path := writeLegacy(t, dir, name, payload, 0o644)
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return path
}

func requireVerifyErr(t *testing.T, err, sentinel error) {
	t.Helper()
	if err == nil {
		t.Fatalf("esperado erro %v, veio nil", sentinel)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("erro %v não casa com sentinela %v", err, sentinel)
	}
}

func TestVerifyAssinaturaValida(t *testing.T) {
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte(`{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`)
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("payload divergiu")
	}
	if res.Unsigned {
		t.Fatalf("artefato assinado marcado como unsigned")
	}
	if len(res.Signers) != 1 {
		t.Fatalf("esperava 1 SignerInfo, veio %d", len(res.Signers))
	}
	si := res.Signers[0]
	if si.Algorithm != "Ed25519" {
		t.Fatalf("algoritmo %q, esperado Ed25519", si.Algorithm)
	}
	wantFP := pqc.PublicKeyFingerprint(leafKP.Algorithm, leafKP.Public)
	if si.Fingerprint != wantFP {
		t.Fatalf("fingerprint %q, esperado %q", si.Fingerprint, wantFP)
	}
	if si.Subject != "CN=folha-verify" {
		t.Fatalf("subject %q, esperado CN=folha-verify", si.Subject)
	}
}

func TestVerifySemTrailerPoliticaUnsigned(t *testing.T) {
	payload := []byte(`{"version":"1.0","code":[]}`)
	casos := []struct {
		nome   string
		policy string
		aceita bool
	}{
		{"deny", trust.UnsignedDeny, false},
		{"warn-allow", trust.UnsignedWarnAllow, true},
		{"vazio", "", true},
		{"allow", "allow", true},
		{"lixo", "permita-tudo", false},
		{"DENY maiusculo", "DENY", false},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			dir := t.TempDir()
			path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
			store := trust.DefaultStore()
			store.Policy.Unsigned = tc.policy
			res, got, err := Verify(path, store, nil, verifyBase)
			if !tc.aceita {
				requireVerifyErr(t, err, ErrUnsigned)
				if got != nil || res != nil {
					t.Fatalf("erro não pode devolver payload/resultado")
				}
				return
			}
			if err != nil {
				t.Fatalf("policy %q deveria aceitar: %v", tc.policy, err)
			}
			if !res.Unsigned {
				t.Fatalf("policy %q: esperava Unsigned=true", tc.policy)
			}
			if len(res.Signers) != 0 {
				t.Fatalf("unsigned com %d signers", len(res.Signers))
			}
			if !reflect.DeepEqual(got, payload) {
				t.Fatalf("payload divergiu")
			}
		})
	}
}

func TestVerifySemTrailerStoreNil(t *testing.T) {
	// Store nil não tem política avaliável: fail-closed.
	dir := t.TempDir()
	path := writeLegacy(t, dir, "app.bytecode", []byte("payload"), 0o644)
	res, got, err := Verify(path, nil, nil, verifyBase)
	requireVerifyErr(t, err, ErrUnsigned)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}
}

func TestVerifyPayloadAdulterado(t *testing.T) {
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("conteúdo original")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 0xFF // adultera 1 byte do payload
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrTampered)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}
}

func TestVerifyAssinaturaAdulterada(t *testing.T) {
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	// Trailer íntegro, digest correto, cadeia real — mas a assinatura é
	// lixo do tamanho certo (Ed25519: 64 bytes). O digest confere, então
	// a falha é de autoria: ErrBadSignature, não ErrTampered.
	sig := make([]byte, 64)
	sig[0] = 0xAA
	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
		Sigs:          []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: chain}},
	}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}
}

func TestVerifyAssinaturaDeOutroSignatario(t *testing.T) {
	// Assinatura criptograficamente válida mas feita por outra chave: a
	// folha da cadeia declara leafKP, a assinatura é de stranger →
	// ErrBadSignature (a assinatura não verifica com a chave da folha).
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	stranger := verifyKeyPair(t)
	payload := []byte("payload-123")

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
	}
	sig, err := pqc.Sign(stranger.Algorithm, stranger.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: chain}}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)
	_, _, err = Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifyCadeiaQuebrada(t *testing.T) {
	// Folha emitida pelo intermediário + raiz sem o elo do meio: o
	// binding issuer↔chave quebra na verificação folha×raiz.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, []*pqc.Certificate{chain[0], chain[2]})

	_, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrBadChain)
}

func TestVerifyRaizNaoPinada(t *testing.T) {
	dir := t.TempDir()
	chain, _, _, leafKP := buildVerifyChain(t)
	stranger := verifyKeyPair(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	_, _, err := Verify(path, verifyStore(stranger), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrUntrusted)
}

func TestVerifyFolhaRevogada(t *testing.T) {
	dir := t.TempDir()
	chain, rootKP, interKP, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	crls := []*trust.CRL{verifyIssueCRL(t, interKP, []trust.CRLEntry{
		{Fingerprint: pqc.PublicKeyFingerprint(leafKP.Algorithm, leafKP.Public), Reason: "comprometida"},
	})}
	_, _, err := Verify(path, verifyStore(rootKP), crls, verifyBase)
	requireVerifyErr(t, err, trust.ErrRevoked)
}

func TestVerifyAssinaturaSemCadeia(t *testing.T) {
	// Assinatura sem cadeia não é verificável por trust store: política
	// explícita — ErrUntrusted mesmo com assinatura criptograficamente
	// válida e store que confiaria na chave.
	dir := t.TempDir()
	kp := verifyKeyPair(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, kp, nil)

	store := trust.DefaultStore()
	_, _, err := Verify(path, store, nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrUntrusted)
}

func TestVerifyMinSignatures(t *testing.T) {
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	_, _, err := Verify(path, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrInsufficientSigs)

	// Contagem conferida antes da verificação: mesmo trailer com 1 sig
	// inválida falha por quantidade, não por assinatura.
	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
		Sigs:          []SigEntry{{Algorithm: leafKP.Algorithm, Signature: make([]byte, 64), Chain: chain}},
	}
	path2 := marshalToFile(t, dir, "fraca.bytecode", payload, tr)
	_, _, err = Verify(path2, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrInsufficientSigs)
}

func TestVerifyMesmoSignatarioNaoContaDuasVezes(t *testing.T) {
	// min_signatures conta signatários DISTINTOS: o mesmo signer assinando
	// 2× verifica nas duas entradas, mas não satisfaz quorum de 2.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	res, got, err := Verify(path, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrInsufficientSigs)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}

	// Com min=1 o mesmo artefato verifica — as duas entradas são válidas.
	store.Policy.MinSignatures = 1
	res, _, err = Verify(path, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("min=1 deveria verificar: %v", err)
	}
	if len(res.Signers) != 2 {
		t.Fatalf("esperava 2 SignerInfo, veio %d", len(res.Signers))
	}
}

func TestVerifyAlgoritmoDivergeDaFolha(t *testing.T) {
	// SigEntry declara algoritmo diferente do subject_algorithm da folha:
	// ErrBadSignature explícito (a entrada de assinatura é quem falhou) —
	// a divergência quebraria o verify de qualquer forma, mas o check
	// adianta o diagnóstico.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
	}
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{{Algorithm: "ML-DSA-44", Signature: sig, Chain: chain}}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)
	_, _, err = Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifySubjectPublicKeyInvalida(t *testing.T) {
	// subject_public_key não-base64 na folha: malformação da cadeia
	// (ErrBadChain), detectada na extração da chave do signatário.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	broken := append([]*pqc.Certificate(nil), chain...)
	leaf := *broken[0]
	leaf.SubjectPublicKey = "!!!não-é-base64!!!"
	broken[0] = &leaf

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
	}
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: broken}}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)
	_, _, err = Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrBadChain)
}

func TestVerifyFolhaNilNaCadeia(t *testing.T) {
	// Cadeia serializada como [null]: parseia, mas a folha ausente é
	// malformação — ErrBadChain.
	dir := t.TempDir()
	_, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
	}
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: []*pqc.Certificate{nil}}}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)
	_, _, err = Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrBadChain)
}

func TestVerifyMinSignaturesZeroViraUm(t *testing.T) {
	// Store montado sem Validate pode trazer min_signatures=0: o piso
	// efetivo é 1 (artefato com 1 sig válida verifica) — nunca menos.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 0
	res, _, err := Verify(path, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("min_signatures=0 (piso 1) deveria verificar: %v", err)
	}
	if len(res.Signers) != 1 {
		t.Fatalf("esperava 1 SignerInfo, veio %d", len(res.Signers))
	}
}

func TestVerifyMultiSig(t *testing.T) {
	dir := t.TempDir()
	chain1, rootKP, interKP, leaf1 := buildVerifyChain(t)
	// Segundo signatário: outra folha emitida pelo mesmo intermediário.
	leaf2 := verifyKeyPair(t)
	leaf2Cert := verifyIssue(t, interKP, "CN=folha-2", leaf2.Public, verifyBase.Add(-time.Hour), verifyTTL)
	chain2 := []*pqc.Certificate{leaf2Cert, chain1[1], chain1[2]}

	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	if err := Sign(path, &testSigner{leaf1}, chain1, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path, &testSigner{leaf2}, chain2, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	res, got, err := Verify(path, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("payload divergiu")
	}
	if len(res.Signers) != 2 {
		t.Fatalf("esperava 2 SignerInfo, veio %d", len(res.Signers))
	}
	want1 := pqc.PublicKeyFingerprint(leaf1.Algorithm, leaf1.Public)
	want2 := pqc.PublicKeyFingerprint(leaf2.Algorithm, leaf2.Public)
	if res.Signers[0].Fingerprint != want1 || res.Signers[1].Fingerprint != want2 {
		t.Fatalf("fingerprints %q, %q; esperados %q, %q",
			res.Signers[0].Fingerprint, res.Signers[1].Fingerprint, want1, want2)
	}
	if res.Signers[0].Subject != "CN=folha-verify" || res.Signers[1].Subject != "CN=folha-2" {
		t.Fatalf("subjects %q, %q", res.Signers[0].Subject, res.Signers[1].Subject)
	}
}

func TestVerifyMultiSigUmaInvalida(t *testing.T) {
	// Política conjuntiva: UMA assinatura inválida derruba o artefato,
	// mesmo com a outra válida e cadeias confiáveis.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
	}
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{
		{Algorithm: leafKP.Algorithm, Signature: sig, Chain: chain},
		{Algorithm: leafKP.Algorithm, Signature: make([]byte, 64), Chain: chain},
	}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}
}

func TestVerifyCertificadoExpirado(t *testing.T) {
	// Folha com janela curta já vencida em verifyBase: a assinatura do
	// artefato é válida, mas ChainVerify classifica como ErrExpired.
	dir := t.TempDir()
	rootKP := verifyKeyPair(t)
	interKP := verifyKeyPair(t)
	leafKP := verifyKeyPair(t)
	nb := verifyBase.Add(-2 * time.Hour)
	root := verifyIssue(t, rootKP, "CN=raiz-exp", rootKP.Public, nb, verifyTTL)
	inter := verifyIssue(t, rootKP, "CN=inter-exp", interKP.Public, nb, verifyTTL)
	leaf := verifyIssue(t, interKP, "CN=folha-curta", leafKP.Public, nb, time.Hour) // venceu em base-1h
	chain := []*pqc.Certificate{leaf, inter, root}

	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, leafKP, chain)
	_, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrExpired)
}

func TestVerifyEncryptedAposSigs(t *testing.T) {
	// flags.encrypted só é consultado DEPOIS das assinaturas verificarem:
	// autenticidade antes de decifragem. Trailer íntegro + sig válida +
	// cadeia confiável + ENCBLOCK → ErrEncrypted (caller precisa de
	// Decrypter — Task 12).
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("blob cifrado opaco")

	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
		Enc: &EncBlock{
			Algorithm: "ML-KEM-768+X25519",
			Envelope: &pqc.EncryptionEnvelope{
				Version:       1,
				Algorithm:     "ML-KEM-768+X25519",
				KEMCiphertext: "a2Vt",
				Nonce:         "bm9uY2U=",
				Ciphertext:    "Y2lwaGVy",
				CreatedAt:     "2026-03-01T00:00:00Z",
			},
		},
	}
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), mustContextDigest(t, tr)))
	if err != nil {
		t.Fatal(err)
	}
	tr.Sigs = []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: chain}}
	path := marshalToFile(t, dir, "enc.bytecode", payload, tr)

	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrEncrypted)
	if res != nil || got != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}

	// E a ordem vale: sig inválida + encrypted → ErrBadSignature, não
	// ErrEncrypted (assinatura morta nem chega no flag).
	tr.Sigs[0].Signature = make([]byte, 64)
	path2 := marshalToFile(t, dir, "enc2.bytecode", payload, tr)
	_, _, err = Verify(path2, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifyTrailerMalformado(t *testing.T) {
	dir := t.TempDir()
	// Magic presente mas sem SIGBLOCK válido: ErrMalformed do parser.
	path := filepath.Join(dir, "ruim.bytecode")
	data := append(append([]byte("payload"), []byte("lixo")...), TrailerMagic...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := Verify(path, trust.DefaultStore(), nil, verifyBase)
	requireVerifyErr(t, err, ErrMalformed)
}

func TestVerifyArquivoInexistente(t *testing.T) {
	_, _, err := Verify(filepath.Join(t.TempDir(), "nao-existe"), trust.DefaultStore(), nil, verifyBase)
	if err == nil {
		t.Fatalf("esperava erro de leitura")
	}
}

func TestVerifyStripEncblockEFlag(t *testing.T) {
	// A assinatura vincula flags + ENCBLOCK canônico via contextDigest:
	// um artefato cifrado+assinado tem a sig calculada sobre
	// sha3(flags || ENCBLOCK). Strip do ENCBLOCK com flags.encrypted
	// desligado produz um trailer ainda íntegro (digest e payload_len
	// conferem — o payload é o mesmo ct), mas o contextDigest diverge e
	// a assinatura morre em ErrBadSignature — não é tamper de payload,
	// é strip de contexto.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("bytecode secreto")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	d := newTestDecrypter(t, testKEMAlg)
	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	// Sanidade: o artefato íntegro verifica (termina em ErrEncrypted).
	if _, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase); !errors.Is(err, ErrEncrypted) {
		t.Fatalf("íntegro: esperava ErrEncrypted, veio %v", err)
	}

	ct, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	stripped := *tr
	stripped.Enc = nil // marshalTrailer desliga flags.encrypted (derivado)
	bad := marshalToFile(t, dir, "strip.bytecode", ct, &stripped)

	if _, _, err := Verify(bad, verifyStore(rootKP), nil, verifyBase); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("strip ENCBLOCK+flag: esperava ErrBadSignature, veio %v", err)
	}
}

func TestVerifyStripFlagRequiresSig(t *testing.T) {
	// flagRequiresSig (bit7) também está dentro do contextDigest:
	// desligá-lo num artefato assinado invalida a assinatura.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "req.bytecode", payload, 0o644)
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{RequireSig: true}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr.Flags&flagRequiresSig == 0 {
		t.Fatalf("fixture: bit7 deveria estar ligado, flags=0x%02x", tr.Flags)
	}
	stripped := *tr
	stripped.Flags &^= flagRequiresSig
	bad := marshalToFile(t, dir, "strip.bytecode", got, &stripped)

	if _, _, err := Verify(bad, verifyStore(rootKP), nil, verifyBase); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("strip require-sig: esperava ErrBadSignature, veio %v", err)
	}
}

func TestVerifyEncblockJSONNaoCanonico(t *testing.T) {
	// O contextDigest cobre os bytes CANÔNICOS do ENCBLOCK
	// (marshalEncBlock), não os crus do arquivo: um produtor que assinou
	// um ENCBLOCK serializado de forma não-canônica (whitespace no
	// envelope_json) produz sig sobre ctx ≠ ctx canônico recomputado pelo
	// Verify → ErrBadSignature. O parse aceita o JSON (whitespace é
	// válido); quem falha é o vínculo criptográfico. O inverso — injetar
	// whitespace num artefato já assinado — é semanticamente invisível:
	// o re-marshal volta ao mesmo canônico assinado.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("ct opaco")

	envJSON := []byte(`{ "version": 1, "algorithm": "K", "kem_ciphertext": "a2Vt", "nonce": "bg==", "ciphertext": "", "created_at": "2026-03-01T00:00:00Z" }`)
	var eb []byte
	eb = append(eb, 0, 0, 0, 0)
	eb = append(eb, byte(len("K")))
	eb = append(eb, "K"...)
	eb = appendU32(eb, uint32(len(envJSON)))
	eb = append(eb, envJSON...)
	binary.LittleEndian.PutUint32(eb[:4], uint32(len(eb)))

	// Sig sobre o contexto NÃO-canônico: sha3(flags || eb crus).
	ctx := Digest(append([]byte{flagEncrypted}, eb...))
	sig, err := pqc.Sign(leafKP.Algorithm, leafKP.Private,
		signaturePayload(leafKP.Algorithm, Digest(payload), ctx))
	if err != nil {
		t.Fatal(err)
	}
	chainJSON, err := json.Marshal(chain)
	if err != nil {
		t.Fatal(err)
	}
	sb := buildRawSigblock(flagEncrypted, uint64(len(payload)),
		rawEntry(leafKP.Algorithm, sig, chainJSON))
	pd := Digest(payload)
	copy(sb[5:37], pd[:]) // header: digest real do payload
	data := append(append(append(append([]byte{}, payload...), eb...), sb...), TrailerMagic...)
	path := filepath.Join(dir, "naocanonico.bytecode")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("ENCBLOCK não-canônico: esperava ErrBadSignature, veio %v", err)
	}
}

func TestVerifyCadeiaAutoassinadaRaizUnica(t *testing.T) {
	// Cadeia de 1 elo: o signatário é a própria raiz pinada.
	dir := t.TempDir()
	rootKP := verifyKeyPair(t)
	root := verifyIssue(t, rootKP, "CN=raiz-solo", rootKP.Public, verifyBase.Add(-time.Hour), verifyTTL)

	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, rootKP, []*pqc.Certificate{root})
	res, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(res.Signers) != 1 || res.Signers[0].Subject != "CN=raiz-solo" {
		t.Fatalf("SignerInfo inesperado: %+v", res.Signers)
	}
}
