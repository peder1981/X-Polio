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

// Package pqc implements a versioned cryptographic toolkit for X-Polio.
//
// The package intentionally exposes explicit algorithm identifiers. It is not
// a Aquele-Que-Não-Deve-Ser-Nomeado compile-token implementation and does not attempt interoperability
// with proprietary AppServer authentication formats.
package pqc

import (
	"crypto/rand"
	"crypto/sha3"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"

	circlsign "github.com/cloudflare/circl/sign"
	signschemes "github.com/cloudflare/circl/sign/schemes"
)

const signatureDomain = "XPolio-PQC-Signature-v1"

var pureSignatureSchemes = []string{
	"Ed25519",
	"Ed448",
	"ML-DSA-44",
	"ML-DSA-65",
	"ML-DSA-87",
	"SLH-DSA-SHA2-128s",
	"SLH-DSA-SHAKE-128s",
	"SLH-DSA-SHA2-128f",
	"SLH-DSA-SHAKE-128f",
	"SLH-DSA-SHA2-192s",
	"SLH-DSA-SHAKE-192s",
	"SLH-DSA-SHA2-192f",
	"SLH-DSA-SHAKE-192f",
	"SLH-DSA-SHA2-256s",
	"SLH-DSA-SHAKE-256s",
	"SLH-DSA-SHA2-256f",
	"SLH-DSA-SHAKE-256f",
}

var compositeSignatureSchemes = map[string][2]string{
	// Pairs selected by RFC 9980 for OpenPGP composite signatures. The wire
	// format here is X-Polio's explicit concatenated format, not OpenPGP packets.
	"ML-DSA-65+Ed25519": {"Ed25519", "ML-DSA-65"},
	"ML-DSA-87+Ed448":   {"Ed448", "ML-DSA-87"},
}

// KeyPair is a serialized key pair. Private may be nil when only the public
// half is available.
type KeyPair struct {
	Algorithm string
	Public    []byte
	Private   []byte
}

// SupportedSignatureAlgorithms returns every signature algorithm accepted by
// this package, in stable sorted order.
func SupportedSignatureAlgorithms() []string {
	out := append([]string(nil), pureSignatureSchemes...)
	for alg := range compositeSignatureSchemes {
		out = append(out, alg)
	}
	sort.Strings(out)
	return out
}

// canonicalSignatureAlgorithm resolve um identificador de algoritmo aceito
// (puro ou composite) para o nome canônico usado nos artefatos serializados.
func canonicalSignatureAlgorithm(name string) (string, error) {
	for _, alg := range pureSignatureSchemes {
		if strings.EqualFold(alg, name) {
			return alg, nil
		}
	}
	for alg := range compositeSignatureSchemes {
		if strings.EqualFold(alg, name) {
			return alg, nil
		}
	}
	return "", fmt.Errorf("esquema de assinatura não suportado: %s", name)
}

func lookupSignatureScheme(name string) (circlsign.Scheme, error) {
	scheme := signschemes.ByName(name)
	if scheme == nil || !containsCanonical(pureSignatureSchemes, scheme.Name()) {
		return nil, fmt.Errorf("esquema de assinatura não suportado: %s", name)
	}
	return scheme, nil
}

func signaturePublicKeySize(algorithm string) (int, error) {
	if parts, ok := compositeSignatureSchemes[algorithm]; ok {
		tradScheme, err := lookupSignatureScheme(parts[0])
		if err != nil {
			return 0, err
		}
		pqScheme, err := lookupSignatureScheme(parts[1])
		if err != nil {
			return 0, err
		}
		return tradScheme.PublicKeySize() + pqScheme.PublicKeySize(), nil
	}
	scheme, err := lookupSignatureScheme(algorithm)
	if err != nil {
		return 0, err
	}
	return scheme.PublicKeySize(), nil
}

// SignatureSeedSize devolve o tamanho da chave privada serializada (seed)
// de algorithm — para composites, a soma das seeds dos dois componentes.
// Útil para validar material importado antes de usar/gravar.
func SignatureSeedSize(algorithm string) (int, error) {
	if parts, ok := compositeSignatureSchemes[algorithm]; ok {
		tradScheme, err := lookupSignatureScheme(parts[0])
		if err != nil {
			return 0, err
		}
		pqScheme, err := lookupSignatureScheme(parts[1])
		if err != nil {
			return 0, err
		}
		return tradScheme.SeedSize() + pqScheme.SeedSize(), nil
	}
	scheme, err := lookupSignatureScheme(algorithm)
	if err != nil {
		return 0, err
	}
	return scheme.SeedSize(), nil
}

// GenerateSignatureKeyPair generates a key pair for a pure or composite
// signature algorithm.
func GenerateSignatureKeyPair(algorithm string) (*KeyPair, error) {
	if parts, ok := compositeSignatureSchemes[algorithm]; ok {
		trad, err := GenerateSignatureKeyPair(parts[0])
		if err != nil {
			return nil, err
		}
		pq, err := GenerateSignatureKeyPair(parts[1])
		if err != nil {
			return nil, err
		}
		return &KeyPair{
			Algorithm: algorithm,
			Public:    append(append([]byte(nil), trad.Public...), pq.Public...),
			Private:   append(append([]byte(nil), trad.Private...), pq.Private...),
		}, nil
	}

	scheme, err := lookupSignatureScheme(algorithm)
	if err != nil {
		return nil, err
	}
	seed := make([]byte, scheme.SeedSize())
	if _, err := rand.Read(seed); err != nil {
		return nil, fmt.Errorf("gerar seed %s: %w", algorithm, err)
	}
	pk, _ := scheme.DeriveKey(seed)
	pkBytes, err := pk.MarshalBinary()
	if err != nil {
		return nil, err
	}
	return &KeyPair{Algorithm: scheme.Name(), Public: pkBytes, Private: seed}, nil
}

func signatureMessage(algorithm string, message []byte) []byte {
	h := sha3.New512()
	h.Write([]byte(signatureDomain))
	h.Write([]byte{0})
	writeLengthPrefixed(h, []byte(algorithm))
	writeLengthPrefixed(h, message)
	return h.Sum(nil)
}

func writeLengthPrefixed(h interface{ Write([]byte) (int, error) }, b []byte) {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(b)))
	_, _ = h.Write(n[:])
	_, _ = h.Write(b)
}

// Sign signs message with privateKey. X-Polio signatures use a SHA3-512
// pre-hash bound to the X-Polio domain and algorithm identifier. Composite
// signatures sign that same digest with both components.
func Sign(algorithm string, privateKey, message []byte) ([]byte, error) {
	if parts, ok := compositeSignatureSchemes[algorithm]; ok {
		tradScheme, err := lookupSignatureScheme(parts[0])
		if err != nil {
			return nil, err
		}
		pqScheme, err := lookupSignatureScheme(parts[1])
		if err != nil {
			return nil, err
		}
		want := tradScheme.SeedSize() + pqScheme.SeedSize()
		if len(privateKey) != want {
			return nil, fmt.Errorf("chave privada composite com tamanho %d, esperado %d", len(privateKey), want)
		}
		digest := signatureMessage(algorithm, message)
		_, tradSK := tradScheme.DeriveKey(privateKey[:tradScheme.SeedSize()])
		_, pqSK := pqScheme.DeriveKey(privateKey[tradScheme.SeedSize():])
		tradSig := tradScheme.Sign(tradSK, digest, nil)
		pqSig := pqScheme.Sign(pqSK, digest, nil)
		return append(append([]byte(nil), tradSig...), pqSig...), nil
	}

	scheme, err := lookupSignatureScheme(algorithm)
	if err != nil {
		return nil, err
	}
	if len(privateKey) != scheme.SeedSize() {
		return nil, fmt.Errorf("chave privada %s com tamanho %d, esperado %d", algorithm, len(privateKey), scheme.SeedSize())
	}
	_, sk := scheme.DeriveKey(privateKey)
	digest := signatureMessage(algorithm, message)
	return scheme.Sign(sk, digest, nil), nil
}

// Verify verifies a signature. It returns an error rather than a boolean so
// malformed keys/signatures and cryptographic failures are both explicit.
func Verify(algorithm string, publicKey, message, signature []byte) error {
	if parts, ok := compositeSignatureSchemes[algorithm]; ok {
		tradScheme, err := lookupSignatureScheme(parts[0])
		if err != nil {
			return err
		}
		pqScheme, err := lookupSignatureScheme(parts[1])
		if err != nil {
			return err
		}
		wantPK := tradScheme.PublicKeySize() + pqScheme.PublicKeySize()
		wantSig := tradScheme.SignatureSize() + pqScheme.SignatureSize()
		if len(publicKey) != wantPK {
			return fmt.Errorf("chave pública composite com tamanho %d, esperado %d", len(publicKey), wantPK)
		}
		if len(signature) != wantSig {
			return fmt.Errorf("assinatura composite com tamanho %d, esperado %d", len(signature), wantSig)
		}
		tradPK, err := tradScheme.UnmarshalBinaryPublicKey(publicKey[:tradScheme.PublicKeySize()])
		if err != nil {
			return err
		}
		pqPK, err := pqScheme.UnmarshalBinaryPublicKey(publicKey[tradScheme.PublicKeySize():])
		if err != nil {
			return err
		}
		digest := signatureMessage(algorithm, message)
		ts := signature[:tradScheme.SignatureSize()]
		ps := signature[tradScheme.SignatureSize():]
		// Both components must verify. There is no minority/majority policy:
		// losing either branch invalidates the composite signature.
		if !tradScheme.Verify(tradPK, digest, ts, nil) {
			return errors.New("componente tradicional da assinatura inválido")
		}
		if !pqScheme.Verify(pqPK, digest, ps, nil) {
			return errors.New("componente pós-quântico da assinatura inválido")
		}
		return nil
	}

	scheme, err := lookupSignatureScheme(algorithm)
	if err != nil {
		return err
	}
	if len(publicKey) != scheme.PublicKeySize() {
		return fmt.Errorf("chave pública %s com tamanho %d, esperado %d", algorithm, len(publicKey), scheme.PublicKeySize())
	}
	if len(signature) != scheme.SignatureSize() {
		return fmt.Errorf("assinatura %s com tamanho %d, esperado %d", algorithm, len(signature), scheme.SignatureSize())
	}
	pk, err := scheme.UnmarshalBinaryPublicKey(publicKey)
	if err != nil {
		return err
	}
	digest := signatureMessage(algorithm, message)
	if !scheme.Verify(pk, digest, signature, nil) {
		return errors.New("assinatura inválida")
	}
	return nil
}

func containsCanonical(xs []string, want string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, want) {
			return true
		}
	}
	return false
}
