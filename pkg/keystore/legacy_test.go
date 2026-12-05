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

package keystore

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/pqc"
)

// writeV1Fixture grava um key file no formato legado v1 — o mesmo layout
// (campos + MarshalIndent) que `advplc crypto keygen` produz em
// cmd/advplc/cmd_crypto.go.
func writeV1Fixture(t *testing.T, path, kind, algorithm string, publicKey, privateKey []byte) {
	t.Helper()
	kf := KeyFileV1{
		Version:   KeyFileV1Version,
		Kind:      kind,
		Algorithm: algorithm,
		PublicKey: base64.StdEncoding.EncodeToString(publicKey),
	}
	if len(privateKey) != 0 {
		kf.PrivateKey = base64.StdEncoding.EncodeToString(privateKey)
	}
	body, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestV1LegacyRead(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v1.private.json")
	writeV1Fixture(t, path, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	// v1 não exige passphrase: opts nil deve abrir (compat com arquivos
	// antigos que nunca tiveram senha).
	s, err := OpenSigner(testFileURI(path), nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Algorithm() != kp.Algorithm {
		t.Fatalf("Algorithm()=%q, esperado %q", s.Algorithm(), kp.Algorithm)
	}
	if !bytes.Equal(s.Public(), kp.Public) {
		t.Fatal("Public() difere da chave pública do arquivo")
	}
	sig, err := s.Sign([]byte("msg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pqc.Verify(kp.Algorithm, kp.Public, []byte("msg"), sig); err != nil {
		t.Fatal("round-trip v1 falhou:", err)
	}
}

func TestV1LegacyDecrypterRoundTrip(t *testing.T) {
	kp, err := pqc.GenerateKEMKeyPair("ML-KEM-768")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v1.kem.private.json")
	writeV1Fixture(t, path, "kem-private", kp.Algorithm, kp.Public, kp.Private)

	d, err := OpenDecrypter(testFileURI(path), nil)
	if err != nil {
		t.Fatal(err)
	}
	ct, ss, err := pqc.Encapsulate("ML-KEM-768", kp.Public)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Decapsulate(ct)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, ss) {
		t.Fatal("shared secret decapsulado difere do encapsulado")
	}
}

func TestV1SignerRequiresPrivateKey(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// kind privado mas sem private_key no JSON.
	privSemMaterial := filepath.Join(dir, "v1.sem-material.json")
	writeV1Fixture(t, privSemMaterial, "signature-private", kp.Algorithm, kp.Public, nil)
	if _, err := OpenSigner(testFileURI(privSemMaterial), nil); err == nil ||
		!strings.Contains(err.Error(), "material privado") {
		t.Fatalf("v1 %q sem private_key deveria falhar: %v", privSemMaterial, err)
	}
	// kind público nunca abre como Signer.
	pub := filepath.Join(dir, "v1.public.json")
	writeV1Fixture(t, pub, "signature-public", kp.Algorithm, kp.Public, nil)
	if _, err := OpenSigner(testFileURI(pub), nil); err == nil {
		t.Fatal("kind público abrindo como Signer")
	}
}

func TestMigrateV1ToV2(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.private.json")
	out := filepath.Join(dir, "v2.private.json")
	writeV1Fixture(t, in, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	pass := []byte("senha-forte")
	if err := Migrate(in, out, pass); err != nil {
		t.Fatal(err)
	}

	// A saída é um v2 cifrado: abre via provider com passphrase e assina.
	s, err := OpenSigner(testFileURI(out), &OpenOptions{Passphrase: pass})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := s.Sign([]byte("msg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pqc.Verify(kp.Algorithm, kp.Public, []byte("msg"), sig); err != nil {
		t.Fatal("round-trip pós-migração falhou:", err)
	}

	// O arquivo v1 original permanece intacto: ainda é version 1, ainda
	// carrega a private_key e continua abrindo sem passphrase.
	body, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	var kf KeyFileV1
	if err := json.Unmarshal(body, &kf); err != nil {
		t.Fatal(err)
	}
	if kf.Version != KeyFileV1Version || kf.PrivateKey == "" {
		t.Fatal("arquivo v1 de entrada foi alterado pela migração")
	}
	s1, err := OpenSigner(testFileURI(in), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.Sign([]byte("msg")); err != nil {
		t.Fatal("v1 original deixou de funcionar:", err)
	}
}

func TestMigrateV1ToV2KEM(t *testing.T) {
	kp, err := pqc.GenerateKEMKeyPair("ML-KEM-768")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.kem.private.json")
	out := filepath.Join(dir, "v2.kem.private.json")
	writeV1Fixture(t, in, "kem-private", kp.Algorithm, kp.Public, kp.Private)

	pass := []byte("senha-forte")
	if err := Migrate(in, out, pass); err != nil {
		t.Fatal(err)
	}
	d, err := OpenDecrypter(testFileURI(out), &OpenOptions{Passphrase: pass})
	if err != nil {
		t.Fatal(err)
	}
	ct, ss, err := pqc.Encapsulate("ML-KEM-768", kp.Public)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Decapsulate(ct)
	if err != nil || !bytes.Equal(got, ss) {
		t.Fatal("decapsulamento pós-migração falhou")
	}
}

func TestMigrateRejectsPublicKind(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, kind := range []string{"signature-public", "kem-public"} {
		in := filepath.Join(dir, kind+".json")
		writeV1Fixture(t, in, kind, kp.Algorithm, kp.Public, nil)
		err := Migrate(in, filepath.Join(dir, kind+".v2.json"), []byte("senha"))
		if err == nil || !strings.Contains(err.Error(), "público") {
			t.Fatalf("migrar kind %q deveria falhar com erro de arquivo público: %v", kind, err)
		}
	}
}

func TestMigrateRejectsV2Input(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "ja-v2.json")
	if err := WriteSigner(in, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	err = Migrate(in, filepath.Join(dir, "out.json"), []byte("senha"))
	if err == nil || !strings.Contains(err.Error(), "v2") {
		t.Fatalf("migrar arquivo já v2 deveria falhar: %v", err)
	}
}

func TestMigrateRejectsPrivateWithoutMaterial(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.sem-material.json")
	writeV1Fixture(t, in, "signature-private", kp.Algorithm, kp.Public, nil)
	err = Migrate(in, filepath.Join(dir, "out.json"), []byte("senha"))
	if err == nil || !strings.Contains(err.Error(), "material privado") {
		t.Fatalf("kind privado sem private_key deveria falhar: %v", err)
	}
}

func TestReadV1(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v1.private.json")
	writeV1Fixture(t, path, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	kind, alg, pub, priv, err := ReadV1(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		for i := range priv {
			priv[i] = 0
		}
	}()
	if kind != "signature-private" || alg != kp.Algorithm {
		t.Fatalf("kind=%q alg=%q", kind, alg)
	}
	if !bytes.Equal(pub, kp.Public) || !bytes.Equal(priv, kp.Private) {
		t.Fatal("chaves decodificadas diferem do fixture")
	}
}

func TestMigrateRejectsSameInOut(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.private.json")
	writeV1Fixture(t, in, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	for _, out := range []string{in, filepath.Join(dir, ".", "v1.private.json")} {
		err := Migrate(in, out, []byte("senha"))
		if err == nil || !strings.Contains(err.Error(), "in-place") {
			t.Fatalf("Migrate(in, %q) deveria falhar por in-place: %v", out, err)
		}
	}
}

func TestMigrateRejectsExistingDestination(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.private.json")
	writeV1Fixture(t, in, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	out := filepath.Join(dir, "existe.json")
	if err := os.WriteFile(out, []byte("qualquer coisa"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = Migrate(in, out, []byte("senha"))
	if err == nil || !strings.Contains(err.Error(), "já existe") {
		t.Fatalf("destino existente deveria falhar: %v", err)
	}
	// O destino pré-existente não pode ter sido tocado.
	body, err := os.ReadFile(out)
	if err != nil || string(body) != "qualquer coisa" {
		t.Fatal("destino existente foi sobrescrito")
	}
}

func TestMigrateRejectsTruncatedPrivateKey(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "v1.truncada.json")
	writeV1Fixture(t, in, "signature-private", kp.Algorithm, kp.Public, kp.Private[:len(kp.Private)-1])

	err = Migrate(in, filepath.Join(dir, "out.json"), []byte("senha"))
	if err == nil || !strings.Contains(err.Error(), "tamanho") {
		t.Fatalf("private_key truncada deveria falhar: %v", err)
	}
	// Nada deve ter sido escrito.
	if _, statErr := os.Lstat(filepath.Join(dir, "out.json")); !os.IsNotExist(statErr) {
		t.Fatal("migrate não deveria ter gravado o destino")
	}
}

func TestV1OpenRejectsTruncatedPrivateKey(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v1.truncada.json")
	writeV1Fixture(t, path, "signature-private", kp.Algorithm, kp.Public, kp.Private[:len(kp.Private)-1])

	if _, err := OpenSigner(testFileURI(path), nil); err == nil ||
		!strings.Contains(err.Error(), "tamanho") {
		t.Fatalf("open v1 com private_key truncada deveria falhar no open: %v", err)
	}
}

func TestV1RejectsPassphrase(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "v1.private.json")
	writeV1Fixture(t, path, "signature-private", kp.Algorithm, kp.Public, kp.Private)

	for _, opts := range []*OpenOptions{
		{Passphrase: []byte("senha")},
		{PassEnv: "XPOLIO_TEST_V1_PASS"},
	} {
		if opts.PassEnv != "" {
			t.Setenv(opts.PassEnv, "senha")
		}
		_, err := OpenSigner(testFileURI(path), opts)
		if err == nil || !strings.Contains(err.Error(), "não é cifrado") {
			t.Fatalf("v1 com passphrase deveria falhar: %v", err)
		}
		_, err = OpenDecrypter(testFileURI(path), opts)
		if err == nil || !strings.Contains(err.Error(), "não é cifrado") {
			t.Fatalf("v1 com passphrase deveria falhar: %v", err)
		}
	}
}
