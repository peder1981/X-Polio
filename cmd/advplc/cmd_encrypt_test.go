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

package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/pqc"
)

// kemFixture gera um par KEM X-Wing e grava os key files v1 público e
// privado — o mesmo formato de `crypto keygen --kem --public-out` e do
// decrypter file: que `exec --decrypt-key` abre (v1, sem passphrase).
type kemFixture struct {
	alg     string
	pubPath string
	privURI string
	kp      *pqc.KeyPair
}

func newKemFixture(t *testing.T, dir string) *kemFixture {
	t.Helper()
	kp, err := pqc.GenerateKEMKeyPair("X-Wing")
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(dir, "deploy.kem.pub.json")
	if err := writeCryptoKey(pubPath, "kem-public", kp.Algorithm, kp.Public, nil); err != nil {
		t.Fatal(err)
	}
	privPath := filepath.Join(dir, "deploy.kem.json")
	if err := writeCryptoKey(privPath, "kem-private", kp.Algorithm, kp.Public, kp.Private); err != nil {
		t.Fatal(err)
	}
	return &kemFixture{alg: kp.Algorithm, pubPath: pubPath, privURI: "file:" + privPath, kp: kp}
}

func compileMinFixture(t *testing.T, dir string) (src, out string) {
	t.Helper()
	src = filepath.Join(dir, "app.prw")
	if err := os.WriteFile(src, []byte("User Function Tst()\nReturn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return src, filepath.Join(dir, "app.bytecode")
}

func TestCmdCompileEncryptSignExec(t *testing.T) {
	f := newSignFixture(t)
	kem := newKemFixture(t, f.dir)
	src, out := compileMinFixture(t, f.dir)

	opts := parseOptions([]string{
		"--encrypt-for", kem.pubPath,
		"--sign", "--key", f.keyURI, "--chain", f.chainPath,
	})
	if err := compileFile(src, out, opts); err != nil {
		t.Fatalf("compile --encrypt-for --sign: %v", err)
	}

	// Wire: bit0 + ENCBLOCK parseado, payload é ciphertext (não carrega
	// como bytecode), sig presente.
	payload, trailer, err := artifact.ExtractPayload(out)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if trailer == nil || trailer.Enc == nil || len(trailer.Sigs) != 1 {
		t.Fatalf("trailer esperado: enc + 1 sig, veio %+v", trailer)
	}
	if _, err := compiler.LoadBytecodeBytes(payload, out); err == nil {
		t.Fatal("payload cifrado não deveria carregar como bytecode")
	}

	// Verify sem decrypter: exit 9 (assinatura do ciphertext verificou —
	// autenticidade antes de decifragem).
	if code := cmdVerify([]string{"--in", out, "--trust-store", f.storePath}); code != exitVerifyEncrypted {
		t.Fatalf("verify cifrado saiu %d, esperado %d", code, exitVerifyEncrypted)
	}

	// exec sem --decrypt-key: erro claro apontando a flag.
	execOpts := parseOptions([]string{"--trust-store", f.storePath})
	if _, err := verificaArtefatoExec(out, execOpts); err == nil ||
		!strings.Contains(err.Error(), "--decrypt-key") {
		t.Fatalf("exec sem --decrypt-key: esperava erro citando a flag, veio %v", err)
	}

	// exec com --decrypt-key: decifra e o payload volta a carregar.
	execOpts = parseOptions([]string{
		"--trust-store", f.storePath, "--decrypt-key", kem.privURI,
	})
	plain, err := verificaArtefatoExec(out, execOpts)
	if err != nil {
		t.Fatalf("exec --decrypt-key: %v", err)
	}
	if _, err := compiler.LoadBytecodeBytes(plain, out); err != nil {
		t.Fatalf("plaintext decifrado não carrega como bytecode: %v", err)
	}
}

func TestCmdExecDecryptChaveErrada(t *testing.T) {
	f := newSignFixture(t)
	kem := newKemFixture(t, f.dir)
	src, out := compileMinFixture(t, f.dir)

	opts := parseOptions([]string{
		"--encrypt-for", kem.pubPath,
		"--sign", "--key", f.keyURI, "--chain", f.chainPath,
	})
	if err := compileFile(src, out, opts); err != nil {
		t.Fatalf("compile: %v", err)
	}
	// Outro par KEM do mesmo algoritmo: decapsula segredo diverso → AEAD falha.
	stranger := newKemFixture(t, f.dir)
	execOpts := parseOptions([]string{
		"--trust-store", f.storePath, "--decrypt-key", stranger.privURI,
	})
	if _, err := verificaArtefatoExec(out, execOpts); err == nil {
		t.Fatal("exec --decrypt-key com chave errada deveria falhar")
	}
}

func TestCmdEncryptStandalone(t *testing.T) {
	f := newSignFixture(t)
	kem := newKemFixture(t, f.dir)
	art := bytecodeFixture(t, f.dir)

	if err := cmdEncrypt([]string{"--in", art, "--key", kem.pubPath}); err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	// Já cifrado → ErrEncrypted.
	if err := cmdEncrypt([]string{"--in", art, "--key", kem.pubPath}); !errors.Is(err, artifact.ErrEncrypted) {
		t.Fatalf("2ª encrypt: esperava ErrEncrypted, veio %v", err)
	}
	// Sign completa o trailer de sig_count=0 — fluxo encrypt→sign.
	if err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}); err != nil {
		t.Fatalf("sign após encrypt: %v", err)
	}
	if code := cmdVerify([]string{"--in", art, "--trust-store", f.storePath}); code != exitVerifyEncrypted {
		t.Fatalf("verify saiu %d, esperado %d", code, exitVerifyEncrypted)
	}
}

func TestCmdEncryptArtefatoAssinado(t *testing.T) {
	f := newSignFixture(t)
	kem := newKemFixture(t, f.dir)
	art := bytecodeFixture(t, f.dir)
	if err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := cmdEncrypt([]string{"--in", art, "--key", kem.pubPath}); !errors.Is(err, artifact.ErrAlreadySigned) {
		t.Fatalf("encrypt em assinado: esperava ErrAlreadySigned, veio %v", err)
	}
}

func TestCmdEncryptRoundTripPayload(t *testing.T) {
	// encrypt → decrypt por fora do exec: o plaintext volta byte-a-byte.
	dir := t.TempDir()
	kem := newKemFixture(t, dir)
	art := bytecodeFixture(t, dir)
	want, _, err := artifact.ExtractPayload(art)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdEncrypt([]string{art, "--key", kem.pubPath}); err != nil {
		t.Fatalf("encrypt posicional: %v", err)
	}
	payload, trailer, err := artifact.ExtractPayload(art)
	if err != nil {
		t.Fatal(err)
	}
	d, err := abreDecrypterCLI(kem.privURI, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := artifact.Decrypt(payload, trailer, d)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plain, want) {
		t.Fatal("round-trip divergiu")
	}
}
