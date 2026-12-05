package keystore

import (
	"errors"
	"os"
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

func TestFileProviderNotImplementedYet(t *testing.T) {
	if _, err := OpenSigner("file:///tmp/k.json", nil); !errors.Is(err, errFileNotImplemented) {
		t.Fatalf("esperava errFileNotImplemented, obtive %v", err)
	}
	if _, err := OpenDecrypter("file:///tmp/k.json", nil); !errors.Is(err, errFileNotImplemented) {
		t.Fatalf("esperava errFileNotImplemented, obtive %v", err)
	}
}

func TestSchemeIsCaseInsensitive(t *testing.T) {
	// FILE:// deve alcançar o backend file (stub), não cair em
	// "scheme não suportado".
	if _, err := OpenSigner("FILE://k.json", nil); !errors.Is(err, errFileNotImplemented) {
		t.Fatalf("scheme maiúsculo deveria despachar para file: %v", err)
	}
	if _, err := OpenDecrypter("File://k.json", nil); !errors.Is(err, errFileNotImplemented) {
		t.Fatalf("scheme maiúsculo deveria despachar para file: %v", err)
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
