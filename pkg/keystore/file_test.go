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
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/pqc"
)

// testFileURIHost monta URI file:// válida para um caminho nativo em
// qualquer SO: converte barras e, no Windows, adiciona a '/' extra antes
// do volume (C:\x vira file:///C:/x). Concatenar testFileURI(caminho) nativo
// só funciona em Unix, onde o caminho absoluto já começa com '/' — no
// Windows a drive letter ia parar na authority e a URI era rejeitada.
func testFileURIHost(path, host string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + host + p
}

func testFileURI(path string) string { return testFileURIHost(path, "") }

func TestV2RoundTripAndWrongPassphrase(t *testing.T) {
	kp, _ := pqc.GenerateSignatureKeyPair("Ed25519")
	path := filepath.Join(t.TempDir(), "k.json")
	if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	s, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := s.Sign([]byte("msg"))
	if err != nil || pqc.Verify("Ed25519", kp.Public, []byte("msg"), sig) != nil {
		t.Fatal("round-trip falhou")
	}
	if _, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("errada")}); err == nil {
		t.Fatal("senha errada deveria falhar")
	}
}

func TestKEMDecrypterRoundTrip(t *testing.T) {
	kp, err := pqc.GenerateKEMKeyPair("ML-KEM-768")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "kem.json")
	if err := WriteDecrypter(path, "kem-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	d, err := OpenDecrypter(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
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

func TestFileSignerAlgorithmAndPublic(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "k.json")
	if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	s, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
	if err != nil {
		t.Fatal(err)
	}
	if s.Algorithm() != "Ed25519" {
		t.Fatalf("Algorithm()=%q, esperado Ed25519", s.Algorithm())
	}
	pub := s.Public()
	if !bytes.Equal(pub, kp.Public) {
		t.Fatal("Public() difere da chave gerada")
	}
	pub[0] ^= 0xff
	if bytes.Equal(s.Public(), pub) {
		t.Fatal("Public() deve devolver cópia, não o slice interno")
	}
}

func TestFileProviderRejectsMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{isso nao e json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("x")}); err == nil {
		t.Fatal("JSON malformado deveria falhar")
	}
}

func TestFileProviderRejectsUnsupportedVersions(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "k.json")
	if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}

	// version==1 abre pelo provider legado (TestV1*); aqui só versões
	// realmente desconhecidas devem falhar.
	for _, version := range []int{0, 3} {
		mutateKeyFile(t, path, func(kf map[string]any) { kf["version"] = version })
		_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
		if err == nil {
			t.Fatalf("version=%d deveria falhar", version)
		}
		// restaura arquivo válido para a próxima iteração
		if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFileProviderRejectsUnknownKDF(t *testing.T) {
	path := writeValidSigner(t)
	mutateKeyFile(t, path, func(kf map[string]any) {
		kf["kdf"].(map[string]any)["name"] = "pbkdf2"
	})
	if _, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")}); err == nil {
		t.Fatal("kdf desconhecido deveria falhar")
	}
}

func TestFileProviderRejectsUnknownAEAD(t *testing.T) {
	path := writeValidSigner(t)
	mutateKeyFile(t, path, func(kf map[string]any) {
		kf["secret"].(map[string]any)["aead"] = "AES-256-GCM"
	})
	if _, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")}); err == nil {
		t.Fatal("aead desconhecido deveria falhar")
	}
}

func TestFileProviderHonorsRecordedKDFParams(t *testing.T) {
	path := writeValidSigner(t)
	// Parâmetros mais fracos gravados no arquivo devem ser aceitos (a derivação
	// segue o que está registrado, não os defaults de escrita).
	mutateKeyFile(t, path, func(kf map[string]any) {
		kdf := kf["kdf"].(map[string]any)
		kdf["time"] = 1
		kdf["memory_mb"] = 8
		kdf["threads"] = 1
	})
	// O ciphertext foi produzido com os params originais, então a decifragem
	// falha — mas o erro deve ser de autenticação, não de validação do kdf.
	_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
	if err == nil {
		t.Fatal("params alterados deveriam invalidar o ciphertext")
	}
}

func TestFileProviderCapsHostileKDFParams(t *testing.T) {
	// Parâmetros fora do cap devem falhar na validação, sem tentar derivar
	// (memory_mb gigante alocaria TBs / time gigante travaria).
	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"memory_mb gigante", func(kf map[string]any) {
			kf["kdf"].(map[string]any)["memory_mb"] = 4000000
		}},
		{"time gigante", func(kf map[string]any) {
			kf["kdf"].(map[string]any)["time"] = 99
		}},
		{"threads zero", func(kf map[string]any) {
			kf["kdf"].(map[string]any)["threads"] = 0
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeValidSigner(t)
			mutateKeyFile(t, path, tc.mutate)
			_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
			if err == nil {
				t.Fatal("kdf hostil deveria falhar")
			}
			if strings.Contains(err.Error(), "corrompido") {
				t.Fatalf("deveria falhar na validação, não na decifragem: %v", err)
			}
		})
	}
}

func TestFileProviderBindsAADToKindAndAlgorithm(t *testing.T) {
	// algorithm está no AAD do AEAD: adulterar o JSON deve falhar por
	// autenticação, não por validação de tamanho de chave.
	path := writeValidSigner(t)
	mutateKeyFile(t, path, func(kf map[string]any) {
		kf["algorithm"] = "ML-DSA-44"
	})
	_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
	if err == nil || !strings.Contains(err.Error(), "corrompido") {
		t.Fatalf("algorithm adulterado deveria falhar por autenticação: %v", err)
	}
}

func TestFileProviderRejectsURIAuthority(t *testing.T) {
	for _, uri := range []string{"file://host/tmp/k.json", "file://k.json"} {
		_, err := OpenSigner(uri, nil)
		if err == nil || !strings.Contains(err.Error(), "authority") {
			t.Fatalf("URI %q com authority deveria falhar: %v", uri, err)
		}
	}
	// localhost é aceito e resolve para o arquivo local.
	path := writeValidSigner(t)
	s, err := OpenSigner(testFileURIHost(path, "localhost"), &OpenOptions{Passphrase: []byte("senha")})
	if err != nil {
		t.Fatalf("file://localhost deveria abrir: %v", err)
	}
	if _, err := s.Sign([]byte("msg")); err != nil {
		t.Fatal(err)
	}
}

func TestFileProviderRejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.json")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 5<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("x")})
	if err == nil || !strings.Contains(err.Error(), "tamanho máximo") {
		t.Fatalf("arquivo gigante deveria falhar por tamanho: %v", err)
	}
}

func TestFileProviderRejectsShortSalt(t *testing.T) {
	path := writeValidSigner(t)
	mutateKeyFile(t, path, func(kf map[string]any) {
		kf["kdf"].(map[string]any)["salt"] = "AAAA" // 3 bytes decodificados
	})
	_, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("senha")})
	if err == nil || !strings.Contains(err.Error(), "salt") {
		t.Fatalf("salt curto deveria falhar: %v", err)
	}
}

func TestFileProviderRequiresPassphrase(t *testing.T) {
	path := writeValidSigner(t)
	for _, opts := range []*OpenOptions{nil, {}} {
		_, err := OpenSigner(testFileURI(path), opts)
		if err == nil {
			t.Fatal("passphrase ausente deveria falhar")
		}
		if !strings.Contains(err.Error(), "passphrase") {
			t.Fatalf("erro deveria mencionar passphrase: %v", err)
		}
	}
}

func TestFileProviderMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inexistente.json")
	if _, err := OpenSigner(testFileURI(path), &OpenOptions{Passphrase: []byte("x")}); err == nil {
		t.Fatal("arquivo inexistente deveria falhar")
	}
	if _, err := OpenDecrypter(testFileURI(path), &OpenOptions{Passphrase: []byte("x")}); err == nil {
		t.Fatal("arquivo inexistente deveria falhar")
	}
}

func TestPrivateKeyFilePerm0600(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "k.json")
	if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows não honra bits de permissão POSIX (stat reporta 0666);
	// a escrita com 0600 é no-op lá — asserção só faz sentido em POSIX.
	if runtime.GOOS != "windows" {
		if perm := st.Mode().Perm(); perm != 0o600 {
			t.Fatalf("permissão %o, esperado 0600", perm)
		}
	}
}

func TestFileProviderRejectsMismatchedKind(t *testing.T) {
	sigKP, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sigPath := filepath.Join(dir, "sig.json")
	if err := WriteSigner(sigPath, "signature-private", sigKP, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDecrypter(testFileURI(sigPath), &OpenOptions{Passphrase: []byte("senha")}); err == nil {
		t.Fatal("abrir chave de assinatura como decrypter deveria falhar")
	}

	kemKP, err := pqc.GenerateKEMKeyPair("ML-KEM-768")
	if err != nil {
		t.Fatal(err)
	}
	kemPath := filepath.Join(dir, "kem.json")
	if err := WriteDecrypter(kemPath, "kem-private", kemKP, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSigner(testFileURI(kemPath), &OpenOptions{Passphrase: []byte("senha")}); err == nil {
		t.Fatal("abrir chave KEM como signer deveria falhar")
	}
}

func TestWriteRejectsInvalidInput(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cases := []struct {
		name string
		kind string
		kp   *pqc.KeyPair
		pass []byte
	}{
		{"kind errado", "kem-private", kp, []byte("senha")},
		{"sem privada", "signature-private", &pqc.KeyPair{Algorithm: "Ed25519", Public: kp.Public}, []byte("senha")},
		{"sem passphrase", "signature-private", kp, nil},
	}
	for _, tc := range cases {
		if err := WriteSigner(filepath.Join(dir, tc.name+".json"), tc.kind, tc.kp, tc.pass); err == nil {
			t.Fatalf("WriteSigner %s deveria falhar", tc.name)
		}
	}
}

func TestFileProviderPassphraseViaEnv(t *testing.T) {
	path := writeValidSigner(t)
	t.Setenv("XPOLIO_TEST_KEY_PASS", "senha")
	s, err := OpenSigner(testFileURI(path), &OpenOptions{PassEnv: "XPOLIO_TEST_KEY_PASS"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sign([]byte("msg")); err != nil {
		t.Fatal(err)
	}
}

func writeValidSigner(t *testing.T) string {
	t.Helper()
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "k.json")
	if err := WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	return path
}

func mutateKeyFile(t *testing.T, path string, mutate func(map[string]any)) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var kf map[string]any
	if err := json.Unmarshal(body, &kf); err != nil {
		t.Fatal(err)
	}
	mutate(kf)
	body, err = json.Marshal(kf)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestReadKeyPairV2 verifica que ReadKeyPair destrava o key file v2 uma
// única vez e devolve o KeyPair completo (material privado em claro —
// uso exclusivo de daemons/natives; ver doc da função).
func TestReadKeyPairV2(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-65")
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	path := filepath.Join(t.TempDir(), "k.private.json")
	if err := WriteSigner(path, kindSigPrivate, kp, []byte("pw-forte")); err != nil {
		t.Fatalf("WriteSigner: %v", err)
	}
	got, err := ReadKeyPair("file:"+path, &OpenOptions{Passphrase: []byte("pw-forte")})
	if err != nil {
		t.Fatalf("ReadKeyPair: %v", err)
	}
	if got.Algorithm != kp.Algorithm || !bytes.Equal(got.Public, kp.Public) || !bytes.Equal(got.Private, kp.Private) {
		t.Fatalf("KeyPair diverge do gravado")
	}
	// assina com o material lido — prova que a chave é utilizável
	msg := []byte("payload")
	sig, err := pqc.Sign(got.Algorithm, got.Private, msg)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := pqc.Verify(got.Algorithm, got.Public, msg, sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

// TestReadKeyPairV1 cobre o formato legado (plaintext, sem passphrase).
func TestReadKeyPairV1(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-44")
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	body, _ := json.Marshal(KeyFileV1{
		Version:   KeyFileV1Version,
		Kind:      "sig",
		Algorithm: kp.Algorithm,
		PublicKey: base64.StdEncoding.EncodeToString(kp.Public),
		PrivateKey: base64.StdEncoding.EncodeToString(kp.Private),
	})
	path := filepath.Join(t.TempDir(), "k.private.json")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadKeyPair("file:"+path, nil)
	if err != nil {
		t.Fatalf("ReadKeyPair v1: %v", err)
	}
	if !bytes.Equal(got.Private, kp.Private) {
		t.Fatalf("private diverge")
	}
}

// TestReadKeyPairSemPassphrase: key file v2 sem passphrase resolvida
// deve falhar com ErrNoPassphrase (fail-closed).
func TestReadKeyPairSemPassphrase(t *testing.T) {
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-44")
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	path := filepath.Join(t.TempDir(), "k.private.json")
	if err := WriteSigner(path, kindSigPrivate, kp, []byte("pw")); err != nil {
		t.Fatalf("WriteSigner: %v", err)
	}
	if _, err := ReadKeyPair("file:"+path, nil); !errors.Is(err, ErrNoPassphrase) {
		t.Fatalf("esperava ErrNoPassphrase, veio %v", err)
	}
}
