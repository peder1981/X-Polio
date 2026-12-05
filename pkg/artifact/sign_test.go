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
	"crypto/sha3"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/advpl/compiler/pkg/pqc"
)

// testSigner implementa keystore.Signer sobre um KeyPair pqc em memória —
// exercita o caminho criptográfico real (incl. o prehash de domínio do pqc).
type testSigner struct{ kp *pqc.KeyPair }

func newTestSigner(t *testing.T, alg string) *testSigner {
	t.Helper()
	kp, err := pqc.GenerateSignatureKeyPair(alg)
	if err != nil {
		t.Fatalf("GenerateSignatureKeyPair(%s): %v", alg, err)
	}
	return &testSigner{kp}
}

func (s *testSigner) Algorithm() string { return s.kp.Algorithm }
func (s *testSigner) Public() []byte    { return append([]byte(nil), s.kp.Public...) }
func (s *testSigner) Sign(msg []byte) ([]byte, error) {
	return pqc.Sign(s.kp.Algorithm, s.kp.Private, msg)
}

// writeLegacy grava um artefato v0 (payload puro, sem trailer).
func writeLegacy(t *testing.T, dir, name string, payload []byte, perm os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, payload, perm); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestSignBytecodeMigraSemRebuild(t *testing.T) {
	dir := t.TempDir()
	// Fixture realista: .bytecode é JSON — a propriedade central é o
	// payload sair byte-a-byte idêntico após o carimbo do trailer.
	payload := []byte(`{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`)
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	s := newTestSigner(t, "ML-DSA-65")
	if err := Sign(path, s, sampleChain(), SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}

	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("payload mudou ao assinar — migração sem rebuild quebrada")
	}
	if tr == nil {
		t.Fatalf("trailer ausente após Sign")
	}
	if len(tr.Sigs) != 1 {
		t.Fatalf("esperava 1 SigEntry, veio %d", len(tr.Sigs))
	}
	entry := tr.Sigs[0]
	if entry.Algorithm != "ML-DSA-65" {
		t.Fatalf("algoritmo %q, esperado ML-DSA-65", entry.Algorithm)
	}
	if !reflect.DeepEqual(entry.Chain, sampleChain()) {
		t.Fatalf("cadeia não sobreviveu ao round-trip")
	}
	// A assinatura cobre signaturePayload(alg, digest, ctx) — verifica de
	// verdade, não só a presença dos bytes.
	if err := pqc.Verify(entry.Algorithm, s.Public(),
		signaturePayload(entry.Algorithm, tr.PayloadDigest, mustContextDigest(t, tr)), entry.Signature); err != nil {
		t.Fatalf("assinatura gravada não verifica: %v", err)
	}
}

func TestSignRejeitaReassinaturaSemAppend(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	s := newTestSigner(t, "Ed25519")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	if err := Sign(path, s, nil, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path, s, nil, SignOptions{}); !errors.Is(err, ErrAlreadySigned) {
		t.Fatalf("re-assinatura sem Append: esperava ErrAlreadySigned, veio %v", err)
	}
	// O trailer existente não pode ter sido tocado pela tentativa rejeitada.
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if len(tr.Sigs) != 1 {
		t.Fatalf("re-assinatura rejeitada alterou o trailer: %d sigs", len(tr.Sigs))
	}
}

func TestSignAppendMultiSig(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	s1 := newTestSigner(t, "ML-DSA-65")
	s2 := newTestSigner(t, "Ed25519")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	if err := Sign(path, s1, nil, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path, s2, nil, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}

	got, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("append alterou o payload")
	}
	if len(tr.Sigs) != 2 {
		t.Fatalf("esperava 2 SigEntry, veio %d", len(tr.Sigs))
	}
	if tr.Sigs[0].Algorithm != "ML-DSA-65" || tr.Sigs[1].Algorithm != "Ed25519" {
		t.Fatalf("ordem das sigs: %q, %q", tr.Sigs[0].Algorithm, tr.Sigs[1].Algorithm)
	}
	// As duas assinam o mesmo digest com domínio próprio.
	for i, e := range tr.Sigs {
		pub := s1.Public()
		if i == 1 {
			pub = s2.Public()
		}
		if err := pqc.Verify(e.Algorithm, pub, signaturePayload(e.Algorithm, tr.PayloadDigest, mustContextDigest(t, tr)), e.Signature); err != nil {
			t.Fatalf("sig %d não verifica: %v", i, err)
		}
	}
}

func TestSignDigestNoTrailer(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("conteúdo do artefato")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	if err := Sign(path, newTestSigner(t, "Ed25519"), nil, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr.PayloadDigest != sha3.Sum256(payload) {
		t.Fatalf("digest no trailer %x difere do SHA3-256 do payload", tr.PayloadDigest)
	}
	if tr.PayloadLen != uint64(len(payload)) {
		t.Fatalf("PayloadLen %d, esperado %d", tr.PayloadLen, len(payload))
	}
}

func TestSignRequireSigSetaBit7(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	s := newTestSigner(t, "Ed25519")

	path := writeLegacy(t, dir, "req.bytecode", payload, 0o644)
	if err := Sign(path, s, nil, SignOptions{RequireSig: true}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr.Flags&flagRequiresSig == 0 {
		t.Fatalf("flagRequiresSig (bit7) não setado: flags=0x%02x", tr.Flags)
	}

	// Append com RequireSig sobre artefato já assinado sem o flag: OR dos
	// bits — bit7 acende sem perder a assinatura anterior.
	path2 := writeLegacy(t, dir, "plain.bytecode", payload, 0o644)
	if err := Sign(path2, s, nil, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path2, s, nil, SignOptions{Append: true, RequireSig: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}
	_, tr2, err := ExtractPayload(path2)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if tr2.Flags&flagRequiresSig == 0 {
		t.Fatalf("append com RequireSig não setou bit7: flags=0x%02x", tr2.Flags)
	}
	if len(tr2.Sigs) != 2 {
		t.Fatalf("esperava 2 sigs, veio %d", len(tr2.Sigs))
	}
}

func TestSignArquivoInexistente(t *testing.T) {
	err := Sign(filepath.Join(t.TempDir(), "nao-existe"), newTestSigner(t, "Ed25519"), nil, SignOptions{})
	if err == nil {
		t.Fatalf("esperava erro de leitura")
	}
}

func TestSignSignerAusente(t *testing.T) {
	dir := t.TempDir()
	path := writeLegacy(t, dir, "app.bytecode", []byte("x"), 0o644)
	if err := Sign(path, nil, nil, SignOptions{}); err == nil {
		t.Fatalf("esperava erro para signer nil")
	}
}

func TestSignPreservaPermissoes(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "restrito.bytecode", payload, 0o600)

	if err := Sign(path, newTestSigner(t, "Ed25519"), nil, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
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

func TestSignAppendPreservaEnc(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload cifrado (blob opaco para o signer)")
	// Artefato já assinado + ENCBLOCK, construído via marshalTrailer.
	tr := sampleTrailer(payload)
	tr.Enc = &EncBlock{
		Algorithm: "ML-KEM-768+X25519",
		Envelope: &pqc.EncryptionEnvelope{
			Version:       1,
			Algorithm:     "ML-KEM-768+X25519",
			KEMCiphertext: "a2Vt",
			Nonce:         "bm9uY2U=",
			Ciphertext:    "Y2lwaGVy",
			CreatedAt:     "2026-12-04T00:00:00Z",
		},
	}
	path := marshalToFile(t, dir, "enc.bytecode", payload, tr)

	if err := Sign(path, newTestSigner(t, "Ed25519"), nil, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}
	got, parsed, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("append alterou o payload")
	}
	if parsed.Enc == nil {
		t.Fatalf("ENCBLOCK perdido no append")
	}
	if parsed.Enc.Algorithm != "ML-KEM-768+X25519" || parsed.Enc.Envelope == nil {
		t.Fatalf("ENCBLOCK divergiu: %+v", parsed.Enc)
	}
	if parsed.Flags&flagEncrypted == 0 {
		t.Fatalf("flagEncrypted limpo no append: flags=0x%02x", parsed.Flags)
	}
	if len(parsed.Sigs) != len(tr.Sigs)+1 {
		t.Fatalf("esperava %d sigs, veio %d", len(tr.Sigs)+1, len(parsed.Sigs))
	}
}

func TestSignChainVaziaSerializaLista(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	if err := Sign(path, newTestSigner(t, "Ed25519"), nil, SignOptions{}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if len(tr.Sigs) != 1 {
		t.Fatalf("esperava 1 sig, veio %d", len(tr.Sigs))
	}
	if len(tr.Sigs[0].Chain) != 0 {
		t.Fatalf("chain deveria ser vazia, veio %d certs", len(tr.Sigs[0].Chain))
	}
}

func TestSignArquivoAdulterado(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload-123")
	tr := sampleTrailer(payload)
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 0xFF
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	// ExtractPayload detecta a adulteração antes de qualquer carimbo —
	// mesmo com Append, Sign não "sela" um artefato corrompido.
	if err := Sign(path, newTestSigner(t, "Ed25519"), nil, SignOptions{Append: true}); !errors.Is(err, ErrTampered) {
		t.Fatalf("esperava ErrTampered, veio %v", err)
	}
}
