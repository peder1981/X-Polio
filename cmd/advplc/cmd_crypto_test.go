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
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

func TestCmdCryptoSignVerifySealOpenAndCert(t *testing.T) {
	dir := t.TempDir()
	sigPriv := filepath.Join(dir, "sig.private.json")
	sigPub := filepath.Join(dir, "sig.public.json")
	kemPriv := filepath.Join(dir, "kem.private.json")
	kemPub := filepath.Join(dir, "kem.public.json")
	msg := filepath.Join(dir, "msg.txt")
	sig := filepath.Join(dir, "msg.sig")
	env := filepath.Join(dir, "msg.envelope.json")
	out := filepath.Join(dir, "msg.out")
	cert := filepath.Join(dir, "cert.json")

	if err := os.WriteFile(msg, []byte("transação de teste"), 0o600); err != nil {
		t.Fatal(err)
	}
	// --legacy-plaintext: os subcomandos v1 do toolkit (sign/open/certify)
	// leem o formato legado; o caminho v2 é exercido nos testes seguintes.
	if err := cmdCrypto([]string{"keygen", "--sig", "ML-DSA-65+Ed25519", "--private-out", sigPriv, "--public-out", sigPub, "--legacy-plaintext"}); err != nil {
		t.Fatalf("keygen sig: %v", err)
	}
	if err := cmdCrypto([]string{"sign", "--key", sigPriv, "--in", msg, "--out", sig}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := cmdCrypto([]string{"verify", "--key", sigPub, "--in", msg, "--sig", sig}); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := cmdCrypto([]string{"keygen", "--kem", "X-Wing", "--private-out", kemPriv, "--public-out", kemPub, "--legacy-plaintext"}); err != nil {
		t.Fatalf("keygen kem: %v", err)
	}
	if err := cmdCrypto([]string{"seal", "--key", kemPub, "--in", msg, "--out", env}); err != nil {
		t.Fatalf("seal: %v", err)
	}
	if err := cmdCrypto([]string{"open", "--key", kemPriv, "--in", env, "--out", out}); err != nil {
		t.Fatalf("open: %v", err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "transação de teste" {
		t.Fatalf("plaintext diverge: %q", got)
	}
	if err := cmdCrypto([]string{"certify", "--key", sigPriv, "--subject", "CN=lab-xpolio", "--subject-key", sigPub, "--ttl", "1h", "--out", cert}); err != nil {
		t.Fatalf("certify: %v", err)
	}
	if err := cmdCrypto([]string{"cert-verify", "--key", sigPub, "--cert", cert}); err != nil {
		t.Fatalf("cert-verify: %v", err)
	}

	if runtime.GOOS != "windows" {
		// Windows não honra bits de permissão POSIX (stat retorna -rw-rw-rw-).
		for _, p := range []string{sigPriv, kemPriv} {
			st, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			if st.Mode().Perm() != 0o600 {
				t.Errorf("%s com permissão %v, esperado 0600", p, st.Mode().Perm())
			}
		}
	}
}

// keygenV2 gera um par de chaves pela CLI no formato v2 cifrado com a
// passphrase vinda de passEnv e devolve a URI do privado, o caminho do
// público e os bytes da chave pública.
func keygenV2(t *testing.T, dir, name, alg, passEnv string) (privURI, pubPath string, pub []byte) {
	t.Helper()
	priv := filepath.Join(dir, name+".key.json")
	pubPath = filepath.Join(dir, name+".pub.json")
	if err := cmdCrypto([]string{"keygen", "--sig", alg,
		"--private-out", priv, "--public-out", pubPath, "--pass-env", passEnv}); err != nil {
		t.Fatalf("keygen %s: %v", name, err)
	}
	kind, kAlg, pub, _, err := keystore.ReadV1(pubPath)
	if err != nil {
		t.Fatalf("ler pub %s: %v", pubPath, err)
	}
	if kind != "signature-public" || kAlg != alg {
		t.Fatalf("pub %s: kind=%q alg=%q", pubPath, kind, kAlg)
	}
	return "file:" + priv, pubPath, pub
}

func leCert(t *testing.T, path string) *pqc.Certificate {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cert pqc.Certificate
	if err := json.Unmarshal(body, &cert); err != nil {
		t.Fatalf("cert %s inválido: %v", path, err)
	}
	return &cert
}

func TestCmdCryptoKeygenV2Cifrado(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XPLIC_TEST_KEY_PASS", "senha-secreta")
	priv := filepath.Join(dir, "sig.key.json")
	pub := filepath.Join(dir, "sig.pub.json")

	if err := cmdCrypto([]string{"keygen", "--sig", "ML-DSA-65+Ed25519",
		"--private-out", priv, "--public-out", pub, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("keygen v2: %v", err)
	}
	// O privado NÃO é v1: ReadV1 deve recusar o formato cifrado — e a
	// mensagem deve sugerir a migração (review T13).
	if _, _, _, _, err := keystore.ReadV1(priv); err == nil {
		t.Fatal("key file v2 foi lido como v1 plaintext")
	} else if !strings.Contains(err.Error(), "key-migrate") {
		t.Fatalf("erro v1 sem sugestão de migração: %v", err)
	}
	signer, err := keystore.OpenSigner("file:"+priv, &keystore.OpenOptions{Passphrase: []byte("senha-secreta")})
	if err != nil {
		t.Fatalf("OpenSigner com passphrase certa: %v", err)
	}
	if signer.Algorithm() != "ML-DSA-65+Ed25519" {
		t.Fatalf("algorithm %q", signer.Algorithm())
	}
	if _, err := signer.Sign([]byte("mensagem")); err != nil {
		t.Fatalf("Sign com chave v2: %v", err)
	}
	if _, err := keystore.OpenSigner("file:"+priv, &keystore.OpenOptions{Passphrase: []byte("errada")}); err == nil {
		t.Fatal("OpenSigner com passphrase errada deveria falhar")
	}
	// --public-out continua v1 plaintext de chave pública.
	kind, alg, pubB, privB, err := keystore.ReadV1(pub)
	if err != nil || kind != "signature-public" || alg != "ML-DSA-65+Ed25519" || len(privB) != 0 {
		t.Fatalf("pub v1: kind=%q alg=%q priv=%d err=%v", kind, alg, len(privB), err)
	}
	if string(pubB) != string(signer.Public()) {
		t.Fatal("chave pública do pub file difere do signer v2")
	}

	// Sem passphrase e stdin não-TTY (teste): erro claro, nada gravado.
	priv2 := filepath.Join(dir, "nopass.key.json")
	pub2 := filepath.Join(dir, "nopass.pub.json")
	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", priv2, "--public-out", pub2}); err == nil {
		t.Fatal("keygen sem passphrase deveria falhar em stdin não-TTY")
	}
	if _, err := os.Stat(priv2); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("keygen sem passphrase não deveria gravar chave privada")
	}

	// --legacy-plaintext preserva o caminho v1.
	priv3 := filepath.Join(dir, "legacy.key.json")
	pub3 := filepath.Join(dir, "legacy.pub.json")
	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", priv3, "--public-out", pub3, "--legacy-plaintext"}); err != nil {
		t.Fatalf("keygen --legacy-plaintext: %v", err)
	}
	kind, _, _, privB, err = keystore.ReadV1(priv3)
	if err != nil || kind != "signature-private" || len(privB) == 0 {
		t.Fatalf("legacy v1 ilegível: kind=%q priv=%d err=%v", kind, len(privB), err)
	}

	// Passphrase + plaintext seria configuração enganosa: rejeita.
	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", priv3, "--public-out", pub3,
		"--legacy-plaintext", "--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("--legacy-plaintext com --pass-env deveria falhar")
	}

	// --private-out == --public-out sobrescreveria a chave recém-gravada:
	// a guarda por caminho resolvido deve falhar antes de qualquer escrita.
	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", pub3, "--public-out", pub3,
		"--legacy-plaintext"}); err == nil {
		t.Fatal("private-out == public-out deveria falhar")
	}
	// Idem com grafia distinta que resolve para o mesmo arquivo ("/./").
	viaDot := filepath.Dir(priv3) + string(os.PathSeparator) + "." + string(os.PathSeparator) + filepath.Base(priv3)
	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", viaDot, "--public-out", priv3, "--legacy-plaintext"}); err == nil {
		t.Fatal("private-out './x' == public-out 'x' deveria falhar")
	}

	// KEM: v2 abre como Decrypter.
	kemPriv := filepath.Join(dir, "kem.key.json")
	kemPub := filepath.Join(dir, "kem.pub.json")
	if err := cmdCrypto([]string{"keygen", "--kem", "X-Wing",
		"--private-out", kemPriv, "--public-out", kemPub, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("keygen kem v2: %v", err)
	}
	d, err := keystore.OpenDecrypter("file:"+kemPriv, &keystore.OpenOptions{Passphrase: []byte("senha-secreta")})
	if err != nil {
		t.Fatalf("OpenDecrypter: %v", err)
	}
	if d.Algorithm() != "X-Wing" {
		t.Fatalf("kem algorithm %q", d.Algorithm())
	}
}

func TestCmdCertIssueSelf(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XPLIC_TEST_KEY_PASS", "senha-secreta")
	privURI, pubPath, pub := keygenV2(t, dir, "root", "ML-DSA-65+Ed25519", "XPLIC_TEST_KEY_PASS")
	certPath := filepath.Join(dir, "root.cert.json")

	if err := cmdCrypto([]string{"cert", "issue",
		"--key", privURI, "--subject", "CN=raiz-xpolio",
		"--subject-key", pubPath, "--ttl", "24h", "--out", certPath,
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("cert issue self: %v", err)
	}
	cert := leCert(t, certPath)
	if cert.Version != 2 {
		t.Fatalf("version %d, esperado 2", cert.Version)
	}
	if cert.Issuer != pqc.PublicKeyFingerprint("ML-DSA-65+Ed25519", pub) {
		t.Fatal("issuer fingerprint não corresponde à chave da raiz")
	}
	if err := pqc.VerifyCertificate(cert,
		&pqc.KeyPair{Algorithm: "ML-DSA-65+Ed25519", Public: pub}, time.Now().UTC()); err != nil {
		t.Fatalf("VerifyCertificate: %v", err)
	}
	// Self emitido com passphrase ERRADA deve falhar já na abertura.
	if err := cmdCrypto([]string{"cert", "issue",
		"--key", privURI, "--subject", "CN=x",
		"--subject-key", pubPath, "--ttl", "1h", "--out", filepath.Join(dir, "x.cert.json"),
		"--pass-env", "XPLIC_PASS_AUSENTE"}); err == nil {
		t.Fatal("cert issue com --pass-env não definida deveria falhar")
	}
}

func TestCmdCertIssueChain(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XPLIC_TEST_KEY_PASS", "senha-secreta")
	// Raiz composite, folha Ed25519 puro: elo cross-algorithm exige --issuer-cert.
	rootURI, rootPubPath, rootPub := keygenV2(t, dir, "root", "ML-DSA-65+Ed25519", "XPLIC_TEST_KEY_PASS")
	_, leafPubPath, _ := keygenV2(t, dir, "leaf", "Ed25519", "XPLIC_TEST_KEY_PASS")
	rootCertPath := filepath.Join(dir, "root.cert.json")
	leafCertPath := filepath.Join(dir, "leaf.cert.json")

	if err := cmdCrypto([]string{"cert", "issue",
		"--key", rootURI, "--subject", "CN=raiz-xpolio",
		"--subject-key", rootPubPath, "--ttl", "24h", "--out", rootCertPath,
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("cert issue raiz: %v", err)
	}
	// Sem --issuer-cert, subject em algoritmo diferente deve ser recusado.
	if err := cmdCrypto([]string{"cert", "issue",
		"--key", rootURI, "--subject", "app:billing",
		"--subject-key", leafPubPath, "--ttl", "24h", "--out", leafCertPath,
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("elo cross-algorithm sem --issuer-cert deveria falhar")
	}
	if err := cmdCrypto([]string{"cert", "issue",
		"--key", rootURI, "--subject", "app:billing",
		"--subject-key", leafPubPath, "--issuer-cert", rootCertPath,
		"--ttl", "24h", "--out", leafCertPath,
		"--app-id", "billing-service", "--cap", "execute, db.write",
		"--build", `{"compiler":"advplc 4.13.0","host":"build-01","commit":"a1b2c3"}`,
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("cert issue chain: %v", err)
	}
	// --build com dados após o objeto JSON é rejeitado (decode estrito).
	if err := cmdCrypto([]string{"cert", "issue",
		"--key", rootURI, "--subject", "app:x",
		"--subject-key", leafPubPath, "--issuer-cert", rootCertPath,
		"--ttl", "1h", "--out", filepath.Join(dir, "z.cert.json"),
		"--build", `{"compiler":"x"} {"host":"y"}`,
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("--build com trailing data deveria falhar")
	}
	rootCert := leCert(t, rootCertPath)
	leaf := leCert(t, leafCertPath)
	if leaf.AppID != "billing-service" {
		t.Fatalf("app_id %q", leaf.AppID)
	}
	if len(leaf.Capabilities) != 2 || leaf.Capabilities[0] != "execute" || leaf.Capabilities[1] != "db.write" {
		t.Fatalf("capabilities %v", leaf.Capabilities)
	}
	if leaf.Build == nil || leaf.Build.Compiler != "advplc 4.13.0" || leaf.Build.Host != "build-01" || leaf.Build.Commit != "a1b2c3" {
		t.Fatalf("build %+v", leaf.Build)
	}
	store := trust.DefaultStore()
	store.Roots = []trust.Root{{
		Fingerprint: pqc.PublicKeyFingerprint("ML-DSA-65+Ed25519", rootPub),
		Label:       "raiz-teste",
	}}
	if err := trust.ChainVerify([]*pqc.Certificate{leaf, rootCert}, store, nil, time.Now().UTC()); err != nil {
		t.Fatalf("ChainVerify: %v", err)
	}
	// Claims são assinadas: adulterar app_id quebra a verificação do elo.
	adulterado := *leaf
	adulterado.AppID = "outro-app"
	if err := trust.ChainVerify([]*pqc.Certificate{&adulterado, rootCert}, store, nil, time.Now().UTC()); err == nil {
		t.Fatal("cert com app_id adulterado não deveria verificar")
	}
}

func TestCmdCrlIssue(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XPLIC_TEST_KEY_PASS", "senha-secreta")
	rootURI, rootPubPath, rootPub := keygenV2(t, dir, "root", "ML-DSA-65+Ed25519", "XPLIC_TEST_KEY_PASS")
	_, leafPubPath, leafPub := keygenV2(t, dir, "leaf", "Ed25519", "XPLIC_TEST_KEY_PASS")
	rootCertPath := filepath.Join(dir, "root.cert.json")
	leafCertPath := filepath.Join(dir, "leaf.cert.json")
	crlDir := filepath.Join(dir, "crl.d")
	if err := os.MkdirAll(crlDir, 0o755); err != nil {
		t.Fatal(err)
	}
	crlPath := filepath.Join(crlDir, "revogacoes.json")

	for _, args := range [][]string{
		{"cert", "issue", "--key", rootURI, "--subject", "CN=raiz-xpolio",
			"--subject-key", rootPubPath, "--ttl", "24h", "--out", rootCertPath,
			"--pass-env", "XPLIC_TEST_KEY_PASS"},
		{"cert", "issue", "--key", rootURI, "--subject", "app:billing",
			"--subject-key", leafPubPath, "--issuer-cert", rootCertPath,
			"--ttl", "24h", "--out", leafCertPath,
			"--pass-env", "XPLIC_TEST_KEY_PASS"},
	} {
		if err := cmdCrypto(args); err != nil {
			t.Fatalf("%v: %v", args[:2], err)
		}
	}
	leafFP := pqc.PublicKeyFingerprint("Ed25519", leafPub)
	outroFP := pqc.PublicKeyFingerprint("Ed25519", rootPub[:32])
	if err := cmdCrypto([]string{"crl", "issue",
		"--key", rootURI, "--issuer-cert", rootCertPath,
		"--revoke", leafFP + "," + outroFP, "--reason", "key-compromise",
		"--out", crlPath, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("crl issue: %v", err)
	}
	crl, err := trust.LoadCRL(crlPath)
	if err != nil {
		t.Fatalf("LoadCRL: %v", err)
	}
	if err := trust.VerifyCRL(crl, &pqc.KeyPair{Algorithm: "ML-DSA-65+Ed25519", Public: rootPub}); err != nil {
		t.Fatalf("VerifyCRL: %v", err)
	}
	if len(crl.Revoked) != 2 || crl.Revoked[0].Fingerprint != leafFP || crl.Revoked[0].Reason != "key-compromise" {
		t.Fatalf("entries %+v", crl.Revoked)
	}
	if !trust.IsRevoked(leafFP, []*trust.CRL{crl}) || !trust.IsRevoked(outroFP, []*trust.CRL{crl}) {
		t.Fatal("IsRevoked não encontrou fingerprints revogados")
	}
	// CRL verificada derruba a cadeia da folha revogada.
	chain := []*pqc.Certificate{leCert(t, leafCertPath), leCert(t, rootCertPath)}
	store := trust.DefaultStore()
	store.Roots = []trust.Root{{Fingerprint: pqc.PublicKeyFingerprint("ML-DSA-65+Ed25519", rootPub)}}
	if err := trust.ChainVerify(chain, store, []*trust.CRL{crl}, time.Now().UTC()); !errors.Is(err, trust.ErrRevoked) {
		t.Fatalf("ChainVerify com folha revogada: %v", err)
	}
	// Fingerprint inválido é rejeitado na emissão.
	if err := cmdCrypto([]string{"crl", "issue",
		"--key", rootURI, "--issuer-cert", rootCertPath,
		"--revoke", "nao-e-fingerprint", "--out", filepath.Join(crlDir, "x.json"),
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("crl issue com fingerprint inválido deveria falhar")
	}
	// --issuer-cert que não corresponde à chave é rejeitado.
	if err := cmdCrypto([]string{"crl", "issue",
		"--key", rootURI, "--issuer-cert", leafCertPath,
		"--revoke", leafFP, "--out", filepath.Join(crlDir, "y.json"),
		"--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("crl issue com issuer-cert de outra chave deveria falhar")
	}
	// LoadCRLDir lê a CRL emitida (dir exclusivo: LoadCRLDir aborta em
	// *.json que não é CRL).
	crls, err := trust.LoadCRLDir(crlDir)
	if err != nil || len(crls) != 1 {
		t.Fatalf("LoadCRLDir: %v (n=%d)", err, len(crls))
	}
}

func TestCmdKeyMigrate(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XPLIC_TEST_KEY_PASS", "senha-secreta")
	v1 := filepath.Join(dir, "velha.key.json")
	pub := filepath.Join(dir, "velha.pub.json")
	v2 := filepath.Join(dir, "nova.key.json")

	if err := cmdCrypto([]string{"keygen", "--sig", "Ed25519",
		"--private-out", v1, "--public-out", pub, "--legacy-plaintext"}); err != nil {
		t.Fatalf("keygen v1: %v", err)
	}
	if err := cmdCrypto([]string{"key-migrate", "--in", v1, "--out", v2, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err != nil {
		t.Fatalf("key-migrate: %v", err)
	}
	signer, err := keystore.OpenSigner("file:"+v2, &keystore.OpenOptions{Passphrase: []byte("senha-secreta")})
	if err != nil {
		t.Fatalf("OpenSigner v2 migrado: %v", err)
	}
	_, _, pubV1, privV1, err := keystore.ReadV1(v1)
	if err != nil {
		t.Fatalf("v1 preservado deveria continuar legível: %v", err)
	}
	if string(signer.Public()) != string(pubV1) || len(privV1) == 0 {
		t.Fatal("chave migrada diverge do v1")
	}

	// Erros: in==out, destino existente, entrada já v2, sem passphrase.
	if err := cmdCrypto([]string{"key-migrate", "--in", v1, "--out", v1, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("in==out deveria falhar")
	}
	if err := cmdCrypto([]string{"key-migrate", "--in", v1, "--out", v2, "--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("out existente deveria falhar")
	}
	if err := cmdCrypto([]string{"key-migrate", "--in", v2, "--out", filepath.Join(dir, "z.json"), "--pass-env", "XPLIC_TEST_KEY_PASS"}); err == nil {
		t.Fatal("entrada já v2 deveria falhar")
	}
	if err := cmdCrypto([]string{"key-migrate", "--in", v1, "--out", filepath.Join(dir, "w.json")}); err == nil {
		t.Fatal("key-migrate sem passphrase deveria falhar em stdin não-TTY")
	}
}
