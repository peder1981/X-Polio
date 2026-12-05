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

package vm

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// newPqcVM registra só as natives PQ (mesmo padrão de newCryptoVM).
func newPqcVM() (*VM, map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	v := NewVM(&compiler.Bytecode{}, false)
	natives := map[string]func(args []advplrt.Value) (advplrt.Value, error){}
	v.registerPqcNatives(natives)
	return v, natives
}

func pqcStr(v advplrt.Value) string { return advplrt.ToString(v) }
func pqcBool(v advplrt.Value) bool  { return advplrt.ToBool(v) }

// chave em tmp + HOME reponteado para isolar ~/.advpp/keys do teste.
func pqcSetupHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir) // windows
	t.Setenv("ADVPP_PQ_PASS", "pass-teste")
	return dir
}

func writePubFile(t *testing.T, dir, name string, kp *pqc.KeyPair) string {
	t.Helper()
	keysDir := filepath.Join(dir, ".advpp", "keys")
	if err := os.MkdirAll(keysDir, 0o700); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(keystore.KeyFileV1{
		Version: keystore.KeyFileV1Version, Kind: "signature-public",
		Algorithm: kp.Algorithm, PublicKey: base64.StdEncoding.EncodeToString(kp.Public),
	})
	p := filepath.Join(keysDir, name+".public.json")
	if err := os.WriteFile(p, body, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPQCKeyGenSignVerify(t *testing.T) {
	pqcSetupHome(t)
	_, natives := newPqcVM()

	ok, err := natives["PQCKEYGEN"]([]advplrt.Value{
		advplrt.NewString("ML-DSA-44"), advplrt.NewString("svc-teste"),
	})
	if err != nil || !pqcBool(ok) {
		t.Fatalf("PQCKEYGEN: ok=%v err=%v", pqcBool(ok), err)
	}

	payload := "sub|emp|fil|iat"
	sigV, err := natives["PQCSIGN"]([]advplrt.Value{
		advplrt.NewString("svc-teste"), advplrt.NewString(payload),
	})
	if err != nil {
		t.Fatalf("PQCSIGN: %v", err)
	}
	sig := pqcStr(sigV)
	if sig == "" {
		t.Fatal("PQCSIGN retornou vazio")
	}
	if _, err := base64.StdEncoding.DecodeString(sig); err != nil {
		t.Fatalf("assinatura não é b64: %v", err)
	}

	ok, err = natives["PQCVERIFY"]([]advplrt.Value{
		advplrt.NewString("svc-teste"), advplrt.NewString(payload), advplrt.NewString(sig),
	})
	if err != nil || !pqcBool(ok) {
		t.Fatalf("PQCVERIFY válida: ok=%v err=%v", pqcBool(ok), err)
	}

	// payload adulterado deve falhar (fail-closed)
	ok, _ = natives["PQCVERIFY"]([]advplrt.Value{
		advplrt.NewString("svc-teste"), advplrt.NewString(payload+"x"), advplrt.NewString(sig),
	})
	if pqcBool(ok) {
		t.Fatal("verify aceitou payload adulterado")
	}

	// sig truncada deve falhar
	ok, _ = natives["PQCVERIFY"]([]advplrt.Value{
		advplrt.NewString("svc-teste"), advplrt.NewString(payload), advplrt.NewString(sig[:8]),
	})
	if pqcBool(ok) {
		t.Fatal("verify aceitou assinatura truncada")
	}
}

func TestPQCSignKeygenSemPassphrase(t *testing.T) {
	dir := pqcSetupHome(t)
	t.Setenv("ADVPP_PQ_PASS", "")
	_, natives := newPqcVM()
	ok, _ := natives["PQCKEYGEN"]([]advplrt.Value{
		advplrt.NewString("ML-DSA-44"), advplrt.NewString("svc-nopass"),
	})
	if pqcBool(ok) {
		t.Fatal("keygen sem passphrase devia falhar (v2 exige)")
	}
	_ = dir
}

func TestPQCKeygenNomePerigoso(t *testing.T) {
	pqcSetupHome(t)
	_, natives := newPqcVM()
	for _, nome := range []string{"../x", `..\\x`, "/abs", ".hidden"} {
		ok, _ := natives["PQCKEYGEN"]([]advplrt.Value{
			advplrt.NewString("ML-DSA-44"), advplrt.NewString(nome),
		})
		if pqcBool(ok) {
			t.Fatalf("keygen aceitou nome perigoso %q", nome)
		}
	}
}

func TestPQCSealOpen(t *testing.T) {
	pqcSetupHome(t)
	_, natives := newPqcVM()

	ok, err := natives["PQCKEYGEN"]([]advplrt.Value{
		advplrt.NewString("ML-KEM-768"), advplrt.NewString("svc-kem"), advplrt.NewString("kem"),
	})
	if err != nil || !pqcBool(ok) {
		t.Fatalf("keygen kem: %v %v", pqcBool(ok), err)
	}

	segredo := base64.StdEncoding.EncodeToString([]byte("segredo-de-sessao"))
	envV, err := natives["PQCSEAL"]([]advplrt.Value{
		advplrt.NewString("svc-kem"), advplrt.NewString(segredo),
	})
	if err != nil || pqcStr(envV) == "" {
		t.Fatalf("PQCSEAL: %q err=%v", pqcStr(envV), err)
	}

	// envelope deve ser JSON com os campos esperados
	var probe map[string]any
	if err := json.Unmarshal([]byte(pqcStr(envV)), &probe); err != nil {
		t.Fatalf("envelope não é JSON: %v", err)
	}
	for _, f := range []string{"version", "algorithm", "kem_ciphertext", "nonce", "ciphertext"} {
		if _, ok := probe[f]; !ok {
			t.Fatalf("envelope sem campo %q", f)
		}
	}

	back, err := natives["PQCOPEN"]([]advplrt.Value{
		advplrt.NewString("svc-kem"), advplrt.NewString(pqcStr(envV)),
	})
	if err != nil || pqcStr(back) != segredo {
		t.Fatalf("PQCOPEN roundtrip: %q err=%v", pqcStr(back), err)
	}

	// envelope adulterado não abre
	var m map[string]any
	json.Unmarshal([]byte(pqcStr(envV)), &m)
	m["ciphertext"] = base64.StdEncoding.EncodeToString([]byte("lixo"))
	bad, _ := json.Marshal(m)
	got, _ := natives["PQCOPEN"]([]advplrt.Value{
		advplrt.NewString("svc-kem"), advplrt.NewString(string(bad)),
	})
	if pqcStr(got) != "" {
		t.Fatal("open aceitou envelope adulterado")
	}
}

func TestPQCVerifyComCert(t *testing.T) {
	dir := pqcSetupHome(t)
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-44")
	if err != nil {
		t.Fatal(err)
	}
	certJSON, _ := json.Marshal(map[string]string{
		"subject_algorithm":  kp.Algorithm,
		"subject_public_key": base64.StdEncoding.EncodeToString(kp.Public),
	})
	payload := "claims"
	sig, err := pqc.Sign(kp.Algorithm, kp.Private, []byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	_, natives := newPqcVM()
	ok, _ := natives["PQCVERIFY"]([]advplrt.Value{
		advplrt.NewString(string(certJSON)),
		advplrt.NewString(payload),
		advplrt.NewString(base64.StdEncoding.EncodeToString(sig)),
	})
	if !pqcBool(ok) {
		t.Fatal("verify com cert JSON embutido falhou")
	}
	_ = dir
}

func TestPQCPubFpr(t *testing.T) {
	dir := pqcSetupHome(t)
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-44")
	if err != nil {
		t.Fatal(err)
	}
	writePubFile(t, dir, "fpr-svc", kp)
	_, natives := newPqcVM()
	fprV, err := natives["PQCPUBFPR"]([]advplrt.Value{advplrt.NewString("fpr-svc")})
	if err != nil || pqcStr(fprV) == "" {
		t.Fatalf("PQCPUBFPR: %q err=%v", pqcStr(fprV), err)
	}
	if got := pqcStr(fprV); got != pqc.PublicKeyFingerprint(kp.Algorithm, kp.Public) {
		t.Fatalf("fingerprint diverge: %q", got)
	}
}

func TestPQCSignRefFileURI(t *testing.T) {
	dir := pqcSetupHome(t)
	kp, err := pqc.GenerateSignatureKeyPair("ML-DSA-44")
	if err != nil {
		t.Fatal(err)
	}
	privPath := filepath.Join(dir, "svc.private.json")
	if err := keystore.WriteSigner(privPath, "signature-private", kp, []byte("pass-teste")); err != nil {
		t.Fatal(err)
	}
	pubPath := writePubFile(t, dir, "svc-file", kp)
	_, natives := newPqcVM()

	payload := "via-file-uri"
	sigV, _ := natives["PQCSIGN"]([]advplrt.Value{
		advplrt.NewString("file:" + privPath), advplrt.NewString(payload),
	})
	if pqcStr(sigV) == "" {
		t.Fatal("sign via file: URI falhou")
	}
	ok, _ := natives["PQCVERIFY"]([]advplrt.Value{
		advplrt.NewString(pubPath), advplrt.NewString(payload), sigV,
	})
	if !pqcBool(ok) {
		t.Fatal("verify por caminho .json falhou")
	}
}
