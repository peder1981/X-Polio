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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// releaseFixture monta um diretório de distribuição mínimo para os
// comandos release: dois arquivos na raiz e um em subdiretório.
func releaseFixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"app.bytecode": "payload-app",
		"LEIA.md":      "# doc",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(dir, "lib")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "x.xpolio"), []byte("lib"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// releaseSigned monta dist + PKI (signFixture) e executa
// manifest→sign; devolve o caminho do manifesto assinado.
func releaseSigned(t *testing.T, f *signFixture, dist string) string {
	t.Helper()
	if code := cmdRelease([]string{"manifest", "--dir", dist, "--release-id", "v1.0.0"}); code != 0 {
		t.Fatalf("release manifest saiu %d", code)
	}
	manifestPath := filepath.Join(dist, releaseManifestName)
	if code := cmdRelease([]string{"sign", "--in", manifestPath, "--key", f.keyURI, "--chain", f.chainPath}); code != 0 {
		t.Fatalf("release sign saiu %d", code)
	}
	return manifestPath
}

func TestCmdReleaseManifestSignVerifyRoundTrip(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("release verify saiu %d, esperado 0", code)
	}
	// Sem --dir, o diretório do manifesto é o alvo default.
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("release verify sem --dir saiu %d, esperado 0", code)
	}
	// Posicional como --manifest.
	if code := cmdRelease([]string{"verify", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("release verify posicional saiu %d, esperado 0", code)
	}
}

func TestCmdReleaseManifestExclude(t *testing.T) {
	dist := releaseFixtureDir(t)
	if err := os.WriteFile(filepath.Join(dist, "app.bytecode.sig"), []byte("sig"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "M.json")
	if code := cmdRelease([]string{"manifest", "--dir", dist, "--release-id", "v1", "--out", out, "--exclude", "*.sig"}); code != 0 {
		t.Fatalf("release manifest saiu %d", code)
	}
	m, err := artifact.LoadManifest(out)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	for _, file := range m.Files {
		if file.Path == "app.bytecode.sig" {
			t.Fatalf("*.sig não excluiu app.bytecode.sig")
		}
	}
}

func TestCmdReleaseVerifyArquivoAdulterado(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	if err := os.WriteFile(filepath.Join(dist, "app.bytecode"), []byte("adulterado"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyTampered {
		t.Fatalf("release verify adulterado saiu %d, esperado %d", code, exitVerifyTampered)
	}
}

func TestCmdReleaseVerifyArquivoExtraNaoFatal(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	if err := os.WriteFile(filepath.Join(dist, "sobra.txt"), []byte("extra"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Extra é não-fatal: aviso no stderr, exit 0.
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("release verify com extra saiu %d, esperado 0", code)
	}
}

func TestCmdReleaseVerifyManifestoAdulterado(t *testing.T) {
	// Mudar release_id no manifesto assinado → ErrBadSignature → exit 3.
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	m, err := artifact.LoadManifest(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	m.ReleaseID = "v9.9.9-falso"
	// SaveManifest valida e grava — a adulteração passa na validação
	// (formato íntegro) e morre na verificação de assinatura.
	if err := artifact.SaveManifest(manifestPath, m); err != nil {
		t.Fatal(err)
	}
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyBadSignature {
		t.Fatalf("release verify manifesto adulterado saiu %d, esperado %d", code, exitVerifyBadSignature)
	}
}

func TestCmdReleaseVerifyRaizForaDoStore(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	outro := newSignFixture(t)
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", outro.storePath}); code != exitVerifyUntrusted {
		t.Fatalf("release verify untrusted saiu %d, esperado %d", code, exitVerifyUntrusted)
	}
}

func TestCmdReleaseVerifyMinSignatures(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)

	// Store com min_signatures=2 e uma única assinatura → exit 8.
	store := trustStoreFor(f.rootKP)
	store.Policy.MinSignatures = 2
	storePath := filepath.Join(f.dir, "trust-min2.json")
	writeJSONFile(t, storePath, store)
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", storePath}); code != exitVerifyInsufficient {
		t.Fatalf("release verify min=2 com 1 sig saiu %d, esperado %d", code, exitVerifyInsufficient)
	}
}

func TestCmdReleaseMultiSigCLI(t *testing.T) {
	// Segundo signatário: outro fixture com folha emitida pela MESMA
	// raiz — a cadeia ancora no mesmo trust store.
	f := newSignFixture(t)
	outro, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	leaf2, err := pqc.IssueCertificate(f.rootKP, "CN=folha-2", outro.Public,
		time.Now().Add(-time.Minute), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	chain2 := []*pqc.Certificate{leaf2, f.chain[1]}
	chain2Path := filepath.Join(f.dir, "chain2.json")
	writeJSONFile(t, chain2Path, chain2)
	key2Path := filepath.Join(f.dir, "key2.json")
	if err := writeCryptoKey(key2Path, "signature-private", outro.Algorithm, outro.Public, outro.Private); err != nil {
		t.Fatal(err)
	}

	dist := releaseFixtureDir(t)
	manifestPath := releaseSigned(t, f, dist)
	if code := cmdRelease([]string{"sign", "--in", manifestPath, "--key", "file:" + key2Path, "--chain", chain2Path}); code != 0 {
		t.Fatalf("2º release sign saiu %d", code)
	}
	store := trustStoreFor(f.rootKP)
	store.Policy.MinSignatures = 2
	storePath := filepath.Join(f.dir, "trust-min2.json")
	writeJSONFile(t, storePath, store)
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", storePath}); code != exitVerifyOK {
		t.Fatalf("release verify multi-sig saiu %d, esperado 0", code)
	}
}

func TestCmdReleaseVerifySemAssinatura(t *testing.T) {
	f := newSignFixture(t)
	dist := releaseFixtureDir(t)
	if code := cmdRelease([]string{"manifest", "--dir", dist, "--release-id", "v1"}); code != 0 {
		t.Fatalf("release manifest saiu %d", code)
	}
	manifestPath := filepath.Join(dist, releaseManifestName)

	// Política deny → exit 7.
	deny := trustStoreFor(f.rootKP)
	deny.Policy.Unsigned = trust.UnsignedDeny
	denyPath := filepath.Join(f.dir, "trust-deny.json")
	writeJSONFile(t, denyPath, deny)
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", denyPath}); code != exitVerifyUnsigned {
		t.Fatalf("release verify unsigned deny saiu %d, esperado %d", code, exitVerifyUnsigned)
	}
	// warn-allow (default) → exit 0 com aviso.
	if code := cmdRelease([]string{"verify", "--manifest", manifestPath, "--dir", dist, "--trust-store", f.storePath}); code != exitVerifyOK {
		t.Fatalf("release verify unsigned warn-allow saiu %d, esperado 0", code)
	}
}

func TestCmdReleaseSignManifestoInexistente(t *testing.T) {
	f := newSignFixture(t)
	if code := cmdRelease([]string{"sign", "--in", filepath.Join(t.TempDir(), "nao-existe.json"), "--key", f.keyURI}); code == 0 {
		t.Fatalf("release sign em manifesto inexistente deveria falhar")
	}
}

func TestCmdReleaseManifestFaltaFlags(t *testing.T) {
	if code := cmdRelease([]string{"manifest", "--release-id", "v1"}); code == 0 {
		t.Fatalf("manifest sem --dir deveria falhar")
	}
	if code := cmdRelease([]string{"manifest", "--dir", t.TempDir()}); code == 0 {
		t.Fatalf("manifest sem --release-id deveria falhar")
	}
}

func TestCmdReleaseSubcomandoDesconhecido(t *testing.T) {
	if code := cmdRelease([]string{"bogus"}); code == 0 {
		t.Fatalf("subcomando desconhecido deveria falhar")
	}
}
