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
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// signFixture monta a PKI mínima dos testes de sign/verify: folha+raiz
// Ed25519 (rápidos), key file v1 da folha (sem passphrase — provider
// legado read-only), --chain folha→raiz e trust store pinando a raiz.
type signFixture struct {
	dir       string
	keyPath   string // key file v1 da folha
	keyURI    string // "file:" + keyPath
	chainPath string // JSON [folha, raiz]
	storePath string // trust store com a raiz pinada
	rootKP    *pqc.KeyPair
	leafKP    *pqc.KeyPair
	chain     []*pqc.Certificate
}

func newSignFixture(t *testing.T) *signFixture {
	t.Helper()
	dir := t.TempDir()
	f := &signFixture{dir: dir}
	var err error
	f.rootKP, err = pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	f.leafKP, err = pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	nb := time.Now().Add(-time.Minute)
	root, err := pqc.IssueCertificate(f.rootKP, "CN=raiz-cli", f.rootKP.Public, nb, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := pqc.IssueCertificate(f.rootKP, "app:billing", f.leafKP.Public, nb, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	f.chain = []*pqc.Certificate{leaf, root}

	f.keyPath = filepath.Join(dir, "build.key.json")
	if err := writeCryptoKey(f.keyPath, "signature-private", f.leafKP.Algorithm, f.leafKP.Public, f.leafKP.Private); err != nil {
		t.Fatal(err)
	}
	f.keyURI = "file:" + f.keyPath

	f.chainPath = filepath.Join(dir, "chain.json")
	writeJSONFile(t, f.chainPath, f.chain)

	f.storePath = filepath.Join(dir, "trust.json")
	writeJSONFile(t, f.storePath, trustStoreFor(f.rootKP))
	return f
}

// trustStoreFor é o store mínimo válido pinando a raiz kp com a política
// default (warn-allow, best-effort, min_signatures=1).
func trustStoreFor(kp *pqc.KeyPair) *trust.Store {
	s := trust.DefaultStore()
	s.Roots = []trust.Root{{
		Fingerprint: pqc.PublicKeyFingerprint(kp.Algorithm, kp.Public),
		Label:       "raiz teste",
	}}
	return s
}

func writeJSONFile(t *testing.T, path string, v any) {
	t.Helper()
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// bytecodeFixture é um .bytecode mínimo válido (mesmo shape de
// SaveBytecode) — sign/verify não olham o conteúdo, só o payload.
func bytecodeFixture(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "app.bytecode")
	payload := `{"version":"1.0","constants":[],"functions":{},"classes":{},"code":[],"mainOffset":0,"numGlobals":0}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCmdSignVerifyRoundTrip(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)

	if err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if code := cmdVerify([]string{"--in", art, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("verify saiu %d, esperado 0", code)
	}
	// Posicional também é aceito como --in.
	if code := cmdVerify([]string{art, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("verify posicional saiu %d, esperado 0", code)
	}
}

func TestCmdVerifyPayloadAdulterado(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)
	if err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	raw, err := os.ReadFile(art)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 0xFF // adultera 1 byte do payload
	if err := os.WriteFile(art, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if code := cmdVerify([]string{"--in", art, "--trust-store", f.storePath}); code != exitVerifyTampered {
		t.Fatalf("verify adulterado saiu %d, esperado %d", code, exitVerifyTampered)
	}
}

func TestCmdVerifyUnsignedPoliticas(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)

	// Política deny → exit 7 (ErrUnsigned dedicado).
	deny := trustStoreFor(f.rootKP)
	deny.Policy.Unsigned = trust.UnsignedDeny
	denyPath := filepath.Join(f.dir, "trust-deny.json")
	writeJSONFile(t, denyPath, deny)
	if code := cmdVerify([]string{"--in", art, "--trust-store", denyPath}); code != exitVerifyUnsigned {
		t.Fatalf("unsigned com deny saiu %d, esperado %d", code, exitVerifyUnsigned)
	}

	// warn-allow (default) → exit 0 com aviso no stderr.
	if code := cmdVerify([]string{"--in", art, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("unsigned com warn-allow saiu %d, esperado 0", code)
	}
}

func TestCmdVerifyRaizForaDoStore(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)
	if err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	// Store sem a raiz pinada → ErrUntrusted → exit 4.
	stranger, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	otherPath := filepath.Join(f.dir, "trust-outro.json")
	writeJSONFile(t, otherPath, trustStoreFor(stranger))
	if code := cmdVerify([]string{"--in", art, "--trust-store", otherPath}); code != exitVerifyUntrusted {
		t.Fatalf("verify untrusted saiu %d, esperado %d", code, exitVerifyUntrusted)
	}
}

func TestCmdSignJaAssinadoExigeAppend(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)
	args := []string{"--in", art, "--key", f.keyURI, "--chain", f.chainPath}
	if err := cmdSign(args); err != nil {
		t.Fatalf("1ª sign: %v", err)
	}
	if err := cmdSign(args); !errors.Is(err, artifact.ErrAlreadySigned) {
		t.Fatalf("re-sign sem --append deveria dar ErrAlreadySigned, veio %v", err)
	}
	if err := cmdSign(append(args, "--append")); err != nil {
		t.Fatalf("sign --append: %v", err)
	}
	if code := cmdVerify([]string{"--in", art, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("verify após --append saiu %d, esperado 0", code)
	}
}

func TestCmdCompileSignVerify(t *testing.T) {
	f := newSignFixture(t)
	src := filepath.Join(f.dir, "app.prw")
	if err := os.WriteFile(src, []byte("User Function Tst()\nReturn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(f.dir, "app.bytecode")
	opts := parseOptions([]string{
		"--sign", "--key", f.keyURI, "--chain", f.chainPath, "--require-sig",
	})
	if err := compileFile(src, out, opts); err != nil {
		t.Fatalf("compile --sign: %v", err)
	}
	// O artefato compilado+assinado verifica contra o trust store.
	if code := cmdVerify([]string{"--in", out, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("verify do artefato compilado saiu %d, esperado 0", code)
	}
	// E o payload extraído continua carregável como bytecode.
	payload, trailer, err := artifact.ExtractPayload(out)
	if err != nil {
		t.Fatalf("ExtractPayload: %v", err)
	}
	if trailer == nil {
		t.Fatal("compile --sign não carimbou o trailer")
	}
	if _, err := compiler.LoadBytecodeBytes(payload, out); err != nil {
		t.Fatalf("payload do artefato assinado não carrega: %v", err)
	}
}

func TestCmdSignCadeiaDeOutroSignatario(t *testing.T) {
	f := newSignFixture(t)
	art := bytecodeFixture(t, f.dir)
	// Cadeia cuja folha não corresponde à chave do --key é recusada na
	// hora — não adianta carimbar um trailer que nunca verificaria.
	outro := newSignFixture(t)
	err := cmdSign([]string{"--in", art, "--key", f.keyURI, "--chain", outro.chainPath})
	if err == nil {
		t.Fatal("sign com cadeia de outra chave deveria falhar")
	}
}
