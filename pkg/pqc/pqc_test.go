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

package pqc

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"
)

func TestSignatureRoundTripRepresentativeAlgorithms(t *testing.T) {
	for _, alg := range []string{"Ed25519", "ML-DSA-65", "ML-DSA-65+Ed25519"} {
		t.Run(alg, func(t *testing.T) {
			kp, err := GenerateSignatureKeyPair(alg)
			if err != nil {
				t.Fatalf("GenerateSignatureKeyPair: %v", err)
			}
			msg := []byte("transação de teste do compilador")
			sig, err := Sign(alg, kp.Private, msg)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}
			if err := Verify(alg, kp.Public, msg, sig); err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if err := Verify(alg, kp.Public, []byte("mensagem adulterada"), sig); err == nil {
				t.Fatal("assinatura deveria falhar para mensagem adulterada")
			}
		})
	}
}

func TestCompositeSignatureRequiresBothComponents(t *testing.T) {
	kp, err := GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("documento")
	sig, err := Sign("ML-DSA-65+Ed25519", kp.Private, msg)
	if err != nil {
		t.Fatal(err)
	}
	// Ed25519 é o primeiro componente e tem 64 bytes: corromper só ele deve
	// invalidar o composite mesmo com a parte ML-DSA intacta.
	sig[0] ^= 1
	if err := Verify("ML-DSA-65+Ed25519", kp.Public, msg, sig); err == nil {
		t.Fatal("composite aceitou componente Ed25519 adulterado")
	}
}

func TestSLHDSAIsRegisteredAndRoundTrips(t *testing.T) {
	alg := "SLH-DSA-SHAKE-128f"
	if !containsString(SupportedSignatureAlgorithms(), alg) {
		t.Fatalf("%s não registrado", alg)
	}
	kp, err := GenerateSignatureKeyPair(alg)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := Sign(alg, kp.Private, []byte("hash-based"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(alg, kp.Public, []byte("hash-based"), sig); err != nil {
		t.Fatal(err)
	}
}

func TestKEMRoundTripRepresentativeAlgorithms(t *testing.T) {
	for _, alg := range []string{"ML-KEM-768", "X-Wing", "ML-KEM-768+X25519", "ML-KEM-1024+X448"} {
		t.Run(alg, func(t *testing.T) {
			kp, err := GenerateKEMKeyPair(alg)
			if err != nil {
				t.Fatalf("GenerateKEMKeyPair: %v", err)
			}
			ct, ss1, err := Encapsulate(alg, kp.Public)
			if err != nil {
				t.Fatalf("Encapsulate: %v", err)
			}
			ss2, err := Decapsulate(alg, kp.Private, ct)
			if err != nil {
				t.Fatalf("Decapsulate: %v", err)
			}
			if !bytes.Equal(ss1, ss2) {
				t.Fatal("shared secrets divergem")
			}
		})
	}
}

func TestEnvelopeRoundTripAndTamper(t *testing.T) {
	kp, err := GenerateKEMKeyPair("X-Wing")
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("segredo da transação")
	env, err := Seal("X-Wing", kp.Public, plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open("X-Wing", kp.Private, env)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("plaintext diverge: %q", got)
	}
	raw, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 1
	env.Ciphertext = base64.StdEncoding.EncodeToString(raw)
	if _, err := Open("X-Wing", kp.Private, env); err == nil {
		t.Fatal("envelope adulterado deveria falhar")
	}
}

func TestSelfSignedCertificateRoundTrip(t *testing.T) {
	kp, err := GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	cert, err := IssueCertificate(kp, "CN=lab-xpolio", kp.Public, now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(cert, &KeyPair{Algorithm: kp.Algorithm, Public: kp.Public}, now.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(cert, &KeyPair{Algorithm: kp.Algorithm, Public: kp.Public}, now.Add(2*time.Hour)); err == nil {
		t.Fatal("certificado expirado deveria falhar")
	}
}

func TestChainIssueVerifyCrossAlgorithm(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	at := now.Add(30 * time.Minute)

	issuerComposite, err := GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	issuerPub := &KeyPair{Algorithm: issuerComposite.Algorithm, Public: issuerComposite.Public}
	leafEd, err := GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	leafPQ, err := GenerateSignatureKeyPair("ML-DSA-65")
	if err != nil {
		t.Fatal(err)
	}

	newLegacyCert := func(subjectAlg string, subjectPK []byte) *Certificate {
		cert := &Certificate{
			Version:          1,
			ID:               "0123456789abcdef",
			Issuer:           publicKeyFingerprint(issuerComposite.Algorithm, issuerComposite.Public),
			Subject:          "CN=legado",
			SubjectAlgorithm: subjectAlg,
			SubjectPublicKey: base64.StdEncoding.EncodeToString(subjectPK),
			NotBefore:        now.UTC().Format(time.RFC3339),
			NotAfter:         now.Add(time.Hour).UTC().Format(time.RFC3339),
		}
		body, err := canonicalCertificate(cert)
		if err != nil {
			t.Fatal(err)
		}
		sig, err := Sign(issuerComposite.Algorithm, issuerComposite.Private, body)
		if err != nil {
			t.Fatal(err)
		}
		cert.SignatureAlgorithm = issuerComposite.Algorithm
		cert.Signature = base64.StdEncoding.EncodeToString(sig)
		return cert
	}

	t.Run("emissor composite certifica folha Ed25519", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if cert.Version != 2 {
			t.Fatalf("version=%d, esperado 2", cert.Version)
		}
		if cert.SubjectAlgorithm != "Ed25519" || cert.SignatureAlgorithm != issuerComposite.Algorithm {
			t.Fatalf("algoritmos inesperados: subject=%q signature=%q", cert.SubjectAlgorithm, cert.SignatureAlgorithm)
		}
		if err := VerifyCertificate(cert, issuerPub, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("emissor Ed25519 certifica folha ML-DSA-65", func(t *testing.T) {
		issuerEd, err := GenerateSignatureKeyPair("Ed25519")
		if err != nil {
			t.Fatal(err)
		}
		cert, err := IssueCertificateChain(issuerEd, "ML-DSA-65", "CN=folha-pq", leafPQ.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if err := VerifyCertificate(cert, &KeyPair{Algorithm: issuerEd.Algorithm, Public: issuerEd.Public}, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("IssueCertificate emite v2 mesmo algoritmo", func(t *testing.T) {
		cert, err := IssueCertificate(issuerComposite, "CN=auto", issuerComposite.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if cert.Version != 2 || cert.SubjectAlgorithm != issuerComposite.Algorithm {
			t.Fatalf("version=%d subject_alg=%q", cert.Version, cert.SubjectAlgorithm)
		}
		if err := VerifyCertificate(cert, issuerPub, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("v1 mesmo algoritmo ainda verifica", func(t *testing.T) {
		cert := newLegacyCert(issuerComposite.Algorithm, issuerComposite.Public)
		if err := VerifyCertificate(cert, issuerPub, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("v1 cross-algorithm é rejeitado mesmo com assinatura válida", func(t *testing.T) {
		cert := newLegacyCert("ML-DSA-65", leafPQ.Public)
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado v1 cross-algorithm deveria ser rejeitado")
		}
	})

	t.Run("subjectAlg desconhecido falha", func(t *testing.T) {
		if _, err := IssueCertificateChain(issuerComposite, "Ed666", "CN=x", leafEd.Public, now, time.Hour); err == nil {
			t.Fatal("algoritmo de subject desconhecido deveria falhar")
		}
	})

	t.Run("subject_public_key com tamanho errado falha", func(t *testing.T) {
		if _, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=x", leafEd.Public[:16], now, time.Hour); err == nil {
			t.Fatal("chave de subject truncada deveria falhar")
		}
		if _, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=x", leafPQ.Public, now, time.Hour); err == nil {
			t.Fatal("chave de subject de outro algoritmo deveria falhar")
		}
	})

	t.Run("subject_algorithm adulterado falha", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		cert.SubjectAlgorithm = "ML-DSA-65"
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado v2 com subject_algorithm adulterado passou na verificação")
		}
	})

	t.Run("signature_algorithm adulterado falha", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		cert.SignatureAlgorithm = "Ed25519"
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado com signature_algorithm adulterado passou na verificação")
		}
	})

	t.Run("version adulterada falha", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		cert.Version = 1
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado v2 rebaixado para v1 passou na verificação")
		}
		legacy := newLegacyCert(issuerComposite.Algorithm, issuerComposite.Public)
		legacy.Version = 2
		if err := VerifyCertificate(legacy, issuerPub, at); err == nil {
			t.Fatal("certificado v1 promovido para v2 passou na verificação")
		}
	})

	t.Run("campos obrigatórios vazios falham", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		cert.Subject = ""
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado sem subject passou na verificação")
		}
		cert, err = IssueCertificateChain(issuerComposite, "Ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		cert.ID = ""
		if err := VerifyCertificate(cert, issuerPub, at); err == nil {
			t.Fatal("certificado sem id passou na verificação")
		}
	})

	t.Run("subjectAlg é normalizado para o nome canônico", func(t *testing.T) {
		cert, err := IssueCertificateChain(issuerComposite, "ed25519", "CN=folha-ed", leafEd.Public, now, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if cert.SubjectAlgorithm != "Ed25519" {
			t.Fatalf("subject_algorithm=%q, esperado nome canônico Ed25519", cert.SubjectAlgorithm)
		}
		if err := VerifyCertificate(cert, issuerPub, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("not_after fora do alcance RFC3339 falha na emissão", func(t *testing.T) {
		far := time.Date(9900, 1, 1, 0, 0, 0, 0, time.UTC)
		if _, err := IssueCertificateChain(issuerComposite, "Ed25519", "CN=futuro", leafEd.Public, far, 200*365*24*time.Hour); err == nil {
			t.Fatal("emissão com not_after além do ano 9999 deveria falhar")
		}
	})
}

func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func TestCompositeKEMRejectsLowOrderEphemeralPublicKey(t *testing.T) {
	alg := "ML-KEM-768+X25519"
	kp, err := GenerateKEMKeyPair(alg)
	if err != nil {
		t.Fatal(err)
	}
	ct, _, err := Encapsulate(alg, kp.Public)
	if err != nil {
		t.Fatal(err)
	}
	// Os primeiros 32 bytes são a chave pública efêmera X25519. Zero é um
	// ponto de baixa ordem e deve ser rejeitado antes de qualquer KDF.
	for i := 0; i < 32; i++ {
		ct[i] = 0
	}
	if _, err := Decapsulate(alg, kp.Private, ct); err == nil {
		t.Fatal("decapsulamento aceitou chave efêmera de baixa ordem")
	}
}

func TestCompositeKEMRejectsLowOrderEphemeralPublicKeyX448(t *testing.T) {
	// Espelho do teste X25519 para o par RFC 9980 com X448: os primeiros
	// 56 bytes do ciphertext composite são a chave efêmera X448 — zero é
	// ponto de baixa ordem e deve falhar antes do KDF (x448.Shared
	// devolve false → erro).
	alg := "ML-KEM-1024+X448"
	kp, err := GenerateKEMKeyPair(alg)
	if err != nil {
		t.Fatal(err)
	}
	ct, _, err := Encapsulate(alg, kp.Public)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 56; i++ {
		ct[i] = 0
	}
	if _, err := Decapsulate(alg, kp.Private, ct); err == nil {
		t.Fatal("decapsulamento X448 aceitou chave efêmera de baixa ordem")
	}
}

func TestCompositeKEMRejectsLowOrderRecipientPublicKey(t *testing.T) {
	// Direção oposta: a chave pública do DESTINATÁRIO zerada (componente
	// ECDH de baixa ordem) deve ser rejeitada já no Encapsulate — sem
	// segredo ECDH válido não há composite a produzir.
	for _, tc := range []struct {
		alg   string
		xSize int
	}{
		{"ML-KEM-768+X25519", 32},
		{"ML-KEM-1024+X448", 56},
	} {
		t.Run(tc.alg, func(t *testing.T) {
			kp, err := GenerateKEMKeyPair(tc.alg)
			if err != nil {
				t.Fatal(err)
			}
			pk := append([]byte(nil), kp.Public...)
			for i := 0; i < tc.xSize; i++ {
				pk[i] = 0
			}
			if _, _, err := Encapsulate(tc.alg, pk); err == nil {
				t.Fatal("encapsulamento aceitou chave pública de baixa ordem")
			}
		})
	}
}

func TestEnvelopeRejectsAlgorithmMismatch(t *testing.T) {
	kp, err := GenerateKEMKeyPair("X-Wing")
	if err != nil {
		t.Fatal(err)
	}
	env, err := Seal("X-Wing", kp.Public, []byte("dado"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open("ML-KEM-768", kp.Private, env); err == nil {
		t.Fatal("Open aceitou algoritmo divergente do envelope")
	}
}

func TestCertificateRejectsTampering(t *testing.T) {
	kp, err := GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cert, err := IssueCertificate(kp, "CN=original", kp.Public, now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cert.Subject = "CN=adulterado"
	if err := VerifyCertificate(cert, &KeyPair{Algorithm: kp.Algorithm, Public: kp.Public}, now.Add(time.Minute)); err == nil {
		t.Fatal("certificado adulterado passou na verificação")
	}
}

func TestCompositeSizesMatchRFC9980Artifacts(t *testing.T) {
	sigKP, err := GenerateSignatureKeyPair("ML-DSA-65+Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(sigKP.Public), 32+1952; got != want {
		t.Errorf("composite public size=%d, want %d", got, want)
	}
	if got, want := len(sigKP.Private), 32+32; got != want {
		t.Errorf("composite private seed size=%d, want %d", got, want)
	}
	sig, err := Sign("ML-DSA-65+Ed25519", sigKP.Private, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(sig), 64+3309; got != want {
		t.Errorf("composite signature size=%d, want %d", got, want)
	}

	kemKP, err := GenerateKEMKeyPair("ML-KEM-768+X25519")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(kemKP.Public), 32+1184; got != want {
		t.Errorf("composite KEM public size=%d, want %d", got, want)
	}
	ct, ss, err := Encapsulate("ML-KEM-768+X25519", kemKP.Public)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(ct), 32+1088; got != want {
		t.Errorf("composite KEM ciphertext size=%d, want %d", got, want)
	}
	if got, want := len(ss), 32; got != want {
		t.Errorf("composite shared secret size=%d, want %d", got, want)
	}
}

func TestPrivateKeySizesMatchGeneratedKeys(t *testing.T) {
	for _, alg := range []string{"Ed25519", "ML-DSA-65", "ML-DSA-65+Ed25519"} {
		kp, err := GenerateSignatureKeyPair(alg)
		if err != nil {
			t.Fatal(err)
		}
		want, err := SignatureSeedSize(alg)
		if err != nil {
			t.Fatal(err)
		}
		if len(kp.Private) != want {
			t.Fatalf("SignatureSeedSize(%s)=%d, chave gerada tem %d", alg, want, len(kp.Private))
		}
	}
	for _, alg := range []string{"ML-KEM-768", "ML-KEM-768+X25519"} {
		kp, err := GenerateKEMKeyPair(alg)
		if err != nil {
			t.Fatal(err)
		}
		want, err := KEMPrivateKeySize(alg)
		if err != nil {
			t.Fatal(err)
		}
		if len(kp.Private) != want {
			t.Fatalf("KEMPrivateKeySize(%s)=%d, chave gerada tem %d", alg, want, len(kp.Private))
		}
	}
	if _, err := SignatureSeedSize("Ed666"); err == nil {
		t.Fatal("algoritmo de assinatura desconhecido deveria falhar")
	}
	if _, err := KEMPrivateKeySize("ML-KEM-999"); err == nil {
		t.Fatal("KEM desconhecido deveria falhar")
	}
}
