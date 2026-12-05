package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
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
	if err := cmdCrypto([]string{"keygen", "--sig", "ML-DSA-65+Ed25519", "--private-out", sigPriv, "--public-out", sigPub}); err != nil {
		t.Fatalf("keygen sig: %v", err)
	}
	if err := cmdCrypto([]string{"sign", "--key", sigPriv, "--in", msg, "--out", sig}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := cmdCrypto([]string{"verify", "--key", sigPub, "--in", msg, "--sig", sig}); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := cmdCrypto([]string{"keygen", "--kem", "X-Wing", "--private-out", kemPriv, "--public-out", kemPub}); err != nil {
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
