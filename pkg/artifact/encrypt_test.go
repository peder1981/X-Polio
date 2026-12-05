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
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
)

// testDecrypter implementa keystore.Decrypter sobre um KeyPair KEM em
// memória — exercita o caminho criptográfico real (decapsulamento + AEAD).
const testKEMAlg = "X-Wing"

type testDecrypter struct{ kp *pqc.KeyPair }

func newTestDecrypter(t *testing.T, alg string) *testDecrypter {
	t.Helper()
	kp, err := pqc.GenerateKEMKeyPair(alg)
	if err != nil {
		t.Fatalf("GenerateKEMKeyPair(%s): %v", alg, err)
	}
	return &testDecrypter{kp}
}

func (d *testDecrypter) Algorithm() string { return d.kp.Algorithm }
func (d *testDecrypter) Public() []byte    { return append([]byte(nil), d.kp.Public...) }
func (d *testDecrypter) Decapsulate(ct []byte) ([]byte, error) {
	return pqc.Decapsulate(d.kp.Algorithm, d.kp.Private, ct)
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	dir := t.TempDir()
	payload := []byte(`{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`)
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	d := newTestDecrypter(t, testKEMAlg)

	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	// O artefato cifrado é parseável: bit0 ligado e ENCBLOCK presente.
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr == nil || tr.Enc == nil {
		t.Fatal("trailer/ENCBLOCK ausente após Encrypt")
	}
	if tr.Flags&flagEncrypted == 0 {
		t.Fatalf("flagEncrypted (bit0) não setado: flags=0x%02x", tr.Flags)
	}
	if tr.Enc.Algorithm != testKEMAlg {
		t.Fatalf("kem_alg %q, esperado %q", tr.Enc.Algorithm, testKEMAlg)
	}
	if tr.Enc.Envelope == nil || tr.Enc.Envelope.KEMCiphertext == "" || tr.Enc.Envelope.Nonce == "" {
		t.Fatalf("envelope incompleto: %+v", tr.Enc.Envelope)
	}
	// Wire detached: o ciphertext NÃO vai duplicado no envelope_json —
	// a região de payload é o próprio corpo AEAD.
	if tr.Enc.Envelope.Ciphertext != "" {
		t.Fatalf("ciphertext duplicado no envelope_json: %q", tr.Enc.Envelope.Ciphertext)
	}
	if len(got) == 0 || reflect.DeepEqual(got, payload) {
		t.Fatalf("payload deveria ser ciphertext opaco, veio %d bytes", len(got))
	}
	if len(tr.Sigs) != 0 {
		t.Fatalf("artefato cifrado-ainda-não-assinado deveria ter 0 sigs, veio %d", len(tr.Sigs))
	}

	plain, err := Decrypt(got, tr, d)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !reflect.DeepEqual(plain, payload) {
		t.Fatalf("round-trip divergiu:\n got %q\nwant %q", plain, payload)
	}
}

func TestEncryptJaCifrado(t *testing.T) {
	dir := t.TempDir()
	d := newTestDecrypter(t, testKEMAlg)
	path := writeLegacy(t, dir, "app.bytecode", []byte("payload-123"), 0o644)

	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("1ª Encrypt: %v", err)
	}
	if err := Encrypt(path, d.Algorithm(), d.Public()); !errors.Is(err, ErrEncrypted) {
		t.Fatalf("2ª Encrypt: esperava ErrEncrypted, veio %v", err)
	}
}

func TestEncryptArtefatoAssinado(t *testing.T) {
	// Cifrar artefato assinado mudaria o digest e invalidaria a assinatura:
	// recusa explícita — a ordem correta é encrypt→sign.
	dir := t.TempDir()
	payload := []byte("payload-123")
	path := signedArtifact(t, dir, "app.bytecode", payload, verifyKeyPair(t), nil)
	d := newTestDecrypter(t, testKEMAlg)

	if err := Encrypt(path, d.Algorithm(), d.Public()); !errors.Is(err, ErrAlreadySigned) {
		t.Fatalf("Encrypt em assinado: esperava ErrAlreadySigned, veio %v", err)
	}
	// O arquivo não pode ter sido tocado.
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if !reflect.DeepEqual(got, payload) || len(tr.Sigs) != 1 {
		t.Fatal("Encrypt rejeitado alterou o artefato")
	}
}

func TestEncryptSignVerifySemDecrypter(t *testing.T) {
	// Fluxo correto: compile → encrypt → sign. A assinatura cobre o digest
	// do CIPHERTEXT: Verify autentica o artefato inteiro sem decrypter e
	// só então reporta ErrEncrypted (assinaturas verificadas, payload
	// cifrado — o caller decide decifrar).
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("bytecode secreto")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	d := newTestDecrypter(t, testKEMAlg)

	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	// Sign aceita o trailer de sig_count=0 do Encrypt sem Append.
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{}); err != nil {
		t.Fatalf("Sign em artefato cifrado: %v", err)
	}

	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr.Enc == nil || tr.Flags&flagEncrypted == 0 {
		t.Fatal("Sign perdeu o ENCBLOCK/flagEncrypted")
	}
	if len(tr.Sigs) != 1 {
		t.Fatalf("esperava 1 sig, veio %d", len(tr.Sigs))
	}
	// A sig cobre o digest do ciphertext extraído — encrypt-then-sign.
	if tr.PayloadDigest != Digest(got) {
		t.Fatal("digest do trailer não cobre o ciphertext do payload")
	}
	if err := pqc.Verify(tr.Sigs[0].Algorithm, leafKP.Public,
		signaturePayload(tr.Sigs[0].Algorithm, tr.PayloadDigest, mustContextDigest(t, tr)), tr.Sigs[0].Signature); err != nil {
		t.Fatalf("assinatura sobre o ciphertext não verifica: %v", err)
	}

	// Verify autentica (sigs + cadeia) e termina em ErrEncrypted — sem
	// ErrBadSignature, prova de que a sig cobre o ciphertext.
	res, pl, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrEncrypted)
	if res != nil || pl != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}

	// E com o decrypter certo o plaintext volta.
	plain, err := Decrypt(got, tr, d)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !reflect.DeepEqual(plain, payload) {
		t.Fatal("plaintext divergiu após encrypt→sign")
	}
}

func TestSignAppendEmCifradoAssinado(t *testing.T) {
	// encrypt → sign → append de 2º signatário preserva ENCBLOCK e flag.
	dir := t.TempDir()
	chain, _, _, leafKP := buildVerifyChain(t)
	path := writeLegacy(t, dir, "app.bytecode", []byte("payload-123"), 0o644)
	d := newTestDecrypter(t, testKEMAlg)

	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	s2 := newTestSigner(t, "Ed25519")
	if err := Sign(path, s2, nil, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr.Enc == nil || len(tr.Sigs) != 2 || tr.Flags&flagEncrypted == 0 {
		t.Fatalf("append quebrou o artefato cifrado: enc=%v sigs=%d flags=0x%02x",
			tr.Enc != nil, len(tr.Sigs), tr.Flags)
	}
}

func TestEncryptSignAppendMesmoContexto(t *testing.T) {
	// Dois signatários sobre o MESMO contexto (flags + ENCBLOCK): ambas
	// as sigs verificam — contextDigest não cobre Sigs, só flags+Enc.
	dir := t.TempDir()
	chain1, rootKP, interKP, leaf1 := buildVerifyChain(t)
	leaf2 := verifyKeyPair(t)
	leaf2Cert := verifyIssue(t, interKP, "CN=folha-2", leaf2.Public, verifyBase.Add(-time.Hour), verifyTTL)
	chain2 := []*pqc.Certificate{leaf2Cert, chain1[1], chain1[2]}

	payload := []byte("bytecode secreto multi-sig")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	d := newTestDecrypter(t, testKEMAlg)
	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if err := Sign(path, &testSigner{leaf1}, chain1, SignOptions{}); err != nil {
		t.Fatalf("Sign A: %v", err)
	}
	if err := Sign(path, &testSigner{leaf2}, chain2, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign B (append): %v", err)
	}

	// Ambas verificam → o gate termina em ErrEncrypted como esperado.
	if _, _, err := Verify(path, verifyStore(rootKP), nil, verifyBase); !errors.Is(err, ErrEncrypted) {
		t.Fatalf("esperava ErrEncrypted com as 2 sigs válidas, veio %v", err)
	}
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Sigs) != 2 {
		t.Fatalf("esperava 2 sigs, veio %d", len(tr.Sigs))
	}
	plain, err := Decrypt(got, tr, d)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !reflect.DeepEqual(plain, payload) {
		t.Fatal("plaintext divergiu")
	}
}

func TestDecryptDecrypterAlgoritmoDivergente(t *testing.T) {
	dir := t.TempDir()
	path := writeLegacy(t, dir, "app.bytecode", []byte("payload-123"), 0o644)
	d := newTestDecrypter(t, testKEMAlg)
	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	payload, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	other := newTestDecrypter(t, "ML-KEM-768")
	if _, err := Decrypt(payload, tr, other); !errors.Is(err, ErrAlgorithmMismatch) {
		t.Fatalf("esperava ErrAlgorithmMismatch, veio %v", err)
	}
}

func TestDecryptChaveKemErrada(t *testing.T) {
	// Mesmo algoritmo, outro par de chaves: o decapsulamento devolve um
	// segredo diverso e a autenticação do AEAD falha — nunca plaintext.
	dir := t.TempDir()
	payload := []byte("segredo do bytecode")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	right := newTestDecrypter(t, testKEMAlg)
	if err := Encrypt(path, right.Algorithm(), right.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	wrong := newTestDecrypter(t, testKEMAlg)
	if _, err := Decrypt(got, tr, wrong); err == nil {
		t.Fatal("Decrypt com chave KEM errada deveria falhar")
	}
}

func TestDecryptEncblockKemCtBaixaOrdem(t *testing.T) {
	// Item "chave baixa ordem no ENCBLOCK" da matriz §7: o kem_ciphertext
	// do ENCBLOCK adulterado para carregar chave efêmera X25519 de baixa
	// ordem (32 bytes zerados — no composite local o componente ECDH vem
	// primeiro) deve ser rejeitado pelo decapsulamento antes do KDF, e o
	// Decrypt propaga a falha sem devolver plaintext.
	const alg = "ML-KEM-768+X25519"
	dir := t.TempDir()
	payload := []byte("segredo do bytecode")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	d := newTestDecrypter(t, alg)
	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	ct, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	kemCt, err := base64.StdEncoding.DecodeString(tr.Enc.Envelope.KEMCiphertext)
	if err != nil {
		t.Fatalf("kem_ciphertext base64 ilegível: %v", err)
	}
	for i := 0; i < 32; i++ { // efêmera X25519 = primeiros 32 bytes do ct composite
		kemCt[i] = 0
	}
	env := *tr.Enc.Envelope
	env.KEMCiphertext = base64.StdEncoding.EncodeToString(kemCt)
	mutEnc := *tr.Enc
	mutEnc.Envelope = &env
	mut := *tr
	mut.Enc = &mutEnc
	if plain, err := Decrypt(ct, &mut, d); err == nil {
		t.Fatalf("Decrypt aceitou kem_ciphertext de baixa ordem e devolveu %d bytes", len(plain))
	}
}

func TestDecryptSemEncblock(t *testing.T) {
	// Decrypt é pós-Verify: chegar aqui sem ENCBLOCK é erro do caller.
	d := newTestDecrypter(t, testKEMAlg)
	if _, err := Decrypt([]byte("x"), nil, d); !errors.Is(err, ErrUnsigned) {
		t.Fatalf("trailer nil: esperava ErrUnsigned, veio %v", err)
	}
	tr := &Trailer{Sigs: []SigEntry{{Algorithm: "A", Signature: []byte{1}}}}
	if _, err := Decrypt([]byte("x"), tr, d); err == nil {
		t.Fatal("trailer sem Enc: esperava erro")
	}
	if _, err := Decrypt([]byte("x"), tr, nil); err == nil {
		t.Fatal("decrypter nil: esperava erro")
	}
}

func TestDecryptEnvelopeComCtEmbutido(t *testing.T) {
	// Wire ambíguo: envelope_json com ciphertext embutido além do ct na
	// região de payload — Encrypt nunca grava isso; Decrypt recusa.
	dir := t.TempDir()
	payload := []byte("payload-123")
	d := newTestDecrypter(t, testKEMAlg)
	env, err := pqc.Seal(d.Algorithm(), d.Public(), payload)
	if err != nil {
		t.Fatal(err)
	}
	ct, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	tr := &Trailer{
		PayloadDigest: Digest(ct),
		PayloadLen:    uint64(len(ct)),
		Sigs:          []SigEntry{{Algorithm: "A", Signature: []byte{1}, Chain: sampleChain()[:1]}},
		Enc:           &EncBlock{Algorithm: d.Algorithm(), Envelope: env},
	}
	path := marshalToFile(t, dir, "amb.bytecode", ct, tr)
	got, parsed, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if _, err := Decrypt(got, parsed, d); !errors.Is(err, ErrMalformed) {
		t.Fatalf("esperava ErrMalformed para wire ambíguo, veio %v", err)
	}
}

func TestEncryptArgumentosVazios(t *testing.T) {
	dir := t.TempDir()
	d := newTestDecrypter(t, testKEMAlg)
	path := writeLegacy(t, dir, "app.bytecode", []byte("x"), 0o644)
	if err := Encrypt(path, "", d.Public()); err == nil {
		t.Fatal("algoritmo vazio deveria falhar")
	}
	if err := Encrypt(path, d.Algorithm(), nil); err == nil {
		t.Fatal("chave pública vazia deveria falhar")
	}
	if err := Encrypt(path, d.Algorithm(), []byte{1, 2, 3}); err == nil {
		t.Fatal("chave pública de tamanho errado deveria falhar")
	}
}

func TestEncryptPreservaPermissoes(t *testing.T) {
	dir := t.TempDir()
	d := newTestDecrypter(t, testKEMAlg)
	path := writeLegacy(t, dir, "restrito.bytecode", []byte("payload-123"), 0o600)
	if err := Encrypt(path, d.Algorithm(), d.Public()); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows não honra bits de permissão POSIX (stat reporta 0666).
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("permissão %o, esperado 600", info.Mode().Perm())
	}
}

func TestEncryptArquivoInexistente(t *testing.T) {
	d := newTestDecrypter(t, testKEMAlg)
	err := Encrypt(filepath.Join(t.TempDir(), "nao-existe"), d.Algorithm(), d.Public())
	if err == nil {
		t.Fatal("esperava erro de leitura")
	}
}
