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
	"errors"
	"os"
	"strings"
	"testing"
)

func TestOpenSignerRejectsUnknownScheme(t *testing.T) {
	if _, err := OpenSigner("pkcs11://token/label", nil); err == nil {
		t.Fatal("scheme desconhecido deveria falhar")
	}
}

func TestOpenDecrypterRejectsUnknownScheme(t *testing.T) {
	if _, err := OpenDecrypter("kms-aws:alias/chave", nil); err == nil {
		t.Fatal("scheme desconhecido deveria falhar")
	}
}

func TestOpenRejectsURIWithoutScheme(t *testing.T) {
	for _, uri := range []string{"", ":x", "build.key.json", "/tmp/build.key.json", "file"} {
		if _, err := OpenSigner(uri, nil); err == nil {
			t.Fatalf("OpenSigner(%q) deveria falhar", uri)
		}
		if _, err := OpenDecrypter(uri, nil); err == nil {
			t.Fatalf("OpenDecrypter(%q) deveria falhar", uri)
		}
	}
}

func TestOpenSignerDelegatesToFileProvider(t *testing.T) {
	wantErr := errors.New("backend file chamado")
	var gotURI string
	var gotOpts *OpenOptions
	orig := signerProviders["file"]
	signerProviders["file"] = func(uri string, opts *OpenOptions) (Signer, error) {
		gotURI, gotOpts = uri, opts
		return nil, wantErr
	}
	defer func() { signerProviders["file"] = orig }()

	opts := &OpenOptions{PassEnv: "XPOLIO_TEST_PASS"}
	_, err := OpenSigner("file:///tmp/build.key.json", opts)
	if !errors.Is(err, wantErr) {
		t.Fatalf("esperava erro do backend file, obtive %v", err)
	}
	if gotURI != "file:///tmp/build.key.json" {
		t.Fatalf("provider recebeu URI %q", gotURI)
	}
	if gotOpts != opts {
		t.Fatal("provider não recebeu o OpenOptions original")
	}
}

func TestOpenDecrypterDelegatesToFileProvider(t *testing.T) {
	wantErr := errors.New("backend file chamado")
	var called bool
	orig := decrypterProviders["file"]
	decrypterProviders["file"] = func(uri string, opts *OpenOptions) (Decrypter, error) {
		called = true
		return nil, wantErr
	}
	defer func() { decrypterProviders["file"] = orig }()

	_, err := OpenDecrypter("file://key.json", nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("esperava erro do backend file, obtive %v", err)
	}
	if !called {
		t.Fatal("backend file não foi chamado")
	}
}

func TestSchemeIsCaseInsensitive(t *testing.T) {
	// FILE:// deve alcançar o backend file (que falha lendo arquivo
	// inexistente), não cair em "scheme não suportado".
	for _, uri := range []string{"FILE:///nonexistent-xpolio/k.json", "File:///nonexistent-xpolio/k.json"} {
		_, err := OpenSigner(uri, nil)
		if err == nil || strings.Contains(err.Error(), "scheme de chave não suportado") {
			t.Fatalf("scheme maiúsculo deveria despachar para file: %v", err)
		}
		_, err = OpenDecrypter(uri, nil)
		if err == nil || strings.Contains(err.Error(), "scheme de chave não suportado") {
			t.Fatalf("scheme maiúsculo deveria despachar para file: %v", err)
		}
	}
}

func TestResolvePassphrase(t *testing.T) {
	t.Setenv("XPOLIO_KEYSTORE_TEST_PASS", "segredo")
	const unset = "XPOLIO_KEYSTORE_TEST_UNSET"
	os.Unsetenv(unset)

	if got, err := (&OpenOptions{PassEnv: "XPOLIO_KEYSTORE_TEST_PASS"}).resolvePassphrase(); err != nil || string(got) != "segredo" {
		t.Fatalf("PassEnv não resolvido: got=%q err=%v", got, err)
	}
	if got, err := (&OpenOptions{Passphrase: []byte("direta"), PassEnv: "XPOLIO_KEYSTORE_TEST_PASS"}).resolvePassphrase(); err != nil || string(got) != "direta" {
		t.Fatalf("Passphrase direta deveria prevalecer: got=%q err=%v", got, err)
	}
	if _, err := (&OpenOptions{PassEnv: unset}).resolvePassphrase(); err == nil {
		t.Fatal("variável de ambiente ausente deveria falhar")
	}
	if got, err := (*OpenOptions)(nil).resolvePassphrase(); err != nil || got != nil {
		t.Fatalf("opts nil deveria devolver passphrase vazia: got=%q err=%v", got, err)
	}
	if got, err := (&OpenOptions{}).resolvePassphrase(); err != nil || got != nil {
		t.Fatalf("opts vazio deveria devolver passphrase vazia: got=%q err=%v", got, err)
	}
}

func TestFileURIPathWindowsDriveLetter(t *testing.T) {
	// file:///C:/x é a forma correta de URI para caminho Windows — a '/'
	// inicial é artefato da sintaxe hierárquica e tem que sair, senão o
	// open no Windows falha com "volume label syntax is incorrect".
	for in, want := range map[string]string{
		"file:///C:/Users/x/k.json":          "C:/Users/x/k.json",
		"file://localhost/C:/Users/x/k.json": "C:/Users/x/k.json",
		"file:///tmp/k.json":                 "/tmp/k.json", // Unix intocado
	} {
		got, err := fileURIPath(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got != want {
			t.Fatalf("fileURIPath(%q)=%q, esperado %q", in, got, want)
		}
	}
}
