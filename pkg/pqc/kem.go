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
	"crypto/rand"
	"crypto/sha3"
	"errors"
	"fmt"
	"sort"

	"github.com/cloudflare/circl/dh/x25519"
	"github.com/cloudflare/circl/dh/x448"
	circlkem "github.com/cloudflare/circl/kem"
	kemschemes "github.com/cloudflare/circl/kem/schemes"
)

const compositeKEMDomain = "XPolio-Composite-KEM-KDF-v1"

var pureKEMSchemes = []string{
	"HPKE_KEM_P256_HKDF_SHA256",
	"HPKE_KEM_P384_HKDF_SHA384",
	"HPKE_KEM_P521_HKDF_SHA512",
	"HPKE_KEM_X25519_HKDF_SHA256",
	"HPKE_KEM_X448_HKDF_SHA512",
	"ML-KEM-512",
	"ML-KEM-768",
	"ML-KEM-1024",
	"X-Wing",
}

type compositeKEMSpec struct {
	mlkem string
	curve string
	xSize int
}

var compositeKEMSchemes = map[string]compositeKEMSpec{
	// Pairs selected by RFC 9980. The serialized construction is explicit and
	// versioned for X-Polio rather than wire-compatible with OpenPGP packets.
	"ML-KEM-768+X25519": {mlkem: "ML-KEM-768", curve: "X25519", xSize: x25519.Size},
	"ML-KEM-1024+X448":  {mlkem: "ML-KEM-1024", curve: "X448", xSize: x448.Size},
}

// SupportedKEMAlgorithms returns every safe, standardized or explicitly
// versioned hybrid KEM accepted by this package. Pre-standard Kyber hybrids,
// FrodoKEM and other experimental registry entries are deliberately absent.
func SupportedKEMAlgorithms() []string {
	out := append([]string(nil), pureKEMSchemes...)
	for alg := range compositeKEMSchemes {
		out = append(out, alg)
	}
	sort.Strings(out)
	return out
}

func lookupKEMScheme(name string) (circlkem.Scheme, error) {
	scheme := kemschemes.ByName(name)
	if scheme == nil || !containsCanonical(pureKEMSchemes, scheme.Name()) {
		return nil, fmt.Errorf("KEM não suportado: %s", name)
	}
	return scheme, nil
}

// KEMPrivateKeySize devolve o tamanho da chave privada serializada de
// algorithm — para composites, xSize + PrivateKeySize do ML-KEM interno.
// Útil para validar material importado antes de usar/gravar.
func KEMPrivateKeySize(algorithm string) (int, error) {
	if spec, ok := compositeKEMSchemes[algorithm]; ok {
		ml := kemschemes.ByName(spec.mlkem)
		if ml == nil {
			return 0, fmt.Errorf("ML-KEM interno indisponível: %s", spec.mlkem)
		}
		return spec.xSize + ml.PrivateKeySize(), nil
	}
	scheme, err := lookupKEMScheme(algorithm)
	if err != nil {
		return 0, err
	}
	return scheme.PrivateKeySize(), nil
}

// GenerateKEMKeyPair generates a pure or composite KEM key pair.
func GenerateKEMKeyPair(algorithm string) (*KeyPair, error) {
	if spec, ok := compositeKEMSchemes[algorithm]; ok {
		ml := kemschemes.ByName(spec.mlkem)
		if ml == nil {
			return nil, fmt.Errorf("ML-KEM interno indisponível: %s", spec.mlkem)
		}
		mlPK, mlSK, err := ml.GenerateKeyPair()
		if err != nil {
			return nil, err
		}
		mlPKBytes, err := mlPK.MarshalBinary()
		if err != nil {
			return nil, err
		}
		mlSKBytes, err := mlSK.MarshalBinary()
		if err != nil {
			return nil, err
		}
		xsk := make([]byte, spec.xSize)
		if _, err := rand.Read(xsk); err != nil {
			return nil, err
		}
		xpk, err := xPublic(spec.curve, xsk)
		if err != nil {
			return nil, err
		}
		return &KeyPair{
			Algorithm: algorithm,
			Public:    append(append([]byte(nil), xpk...), mlPKBytes...),
			Private:   append(append([]byte(nil), xsk...), mlSKBytes...),
		}, nil
	}

	scheme, err := lookupKEMScheme(algorithm)
	if err != nil {
		return nil, err
	}
	pk, sk, err := scheme.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	pkBytes, err := pk.MarshalBinary()
	if err != nil {
		return nil, err
	}
	skBytes, err := sk.MarshalBinary()
	if err != nil {
		return nil, err
	}
	return &KeyPair{Algorithm: scheme.Name(), Public: pkBytes, Private: skBytes}, nil
}

func xPublic(curve string, secret []byte) ([]byte, error) {
	switch curve {
	case "X25519":
		if len(secret) != x25519.Size {
			return nil, errors.New("chave X25519 com tamanho inválido")
		}
		var sk, pk x25519.Key
		copy(sk[:], secret)
		x25519.KeyGen(&pk, &sk)
		return append([]byte(nil), pk[:]...), nil
	case "X448":
		if len(secret) != x448.Size {
			return nil, errors.New("chave X448 com tamanho inválido")
		}
		var sk, pk x448.Key
		copy(sk[:], secret)
		x448.KeyGen(&pk, &sk)
		return append([]byte(nil), pk[:]...), nil
	default:
		return nil, fmt.Errorf("curva ECDH não suportada: %s", curve)
	}
}

func xShared(curve string, secret, public []byte) ([]byte, error) {
	switch curve {
	case "X25519":
		if len(secret) != x25519.Size || len(public) != x25519.Size {
			return nil, errors.New("chave X25519 com tamanho inválido")
		}
		var sk, pk, ss x25519.Key
		copy(sk[:], secret)
		copy(pk[:], public)
		if !x25519.Shared(&ss, &sk, &pk) {
			return nil, errors.New("chave pública X25519 de baixa ordem")
		}
		return append([]byte(nil), ss[:]...), nil
	case "X448":
		if len(secret) != x448.Size || len(public) != x448.Size {
			return nil, errors.New("chave X448 com tamanho inválido")
		}
		var sk, pk, ss x448.Key
		copy(sk[:], secret)
		copy(pk[:], public)
		if !x448.Shared(&ss, &sk, &pk) {
			return nil, errors.New("chave pública X448 de baixa ordem")
		}
		return append([]byte(nil), ss[:]...), nil
	default:
		return nil, fmt.Errorf("curva ECDH não suportada: %s", curve)
	}
}

func compositeKEMKDF(algorithm string, mlSS, xSS, xCT, xPK []byte) []byte {
	h := sha3.New256()
	h.Write([]byte(compositeKEMDomain))
	h.Write([]byte{0})
	writeLengthPrefixed(h, []byte(algorithm))
	writeLengthPrefixed(h, mlSS)
	writeLengthPrefixed(h, xSS)
	writeLengthPrefixed(h, xCT)
	writeLengthPrefixed(h, xPK)
	return h.Sum(nil)
}

// Encapsulate creates a KEM ciphertext and shared secret for publicKey.
func Encapsulate(algorithm string, publicKey []byte) (ciphertext, sharedSecret []byte, err error) {
	if spec, ok := compositeKEMSchemes[algorithm]; ok {
		ml := kemschemes.ByName(spec.mlkem)
		if ml == nil {
			return nil, nil, fmt.Errorf("ML-KEM interno indisponível: %s", spec.mlkem)
		}
		if len(publicKey) != spec.xSize+ml.PublicKeySize() {
			return nil, nil, fmt.Errorf("chave pública composite com tamanho %d, esperado %d", len(publicKey), spec.xSize+ml.PublicKeySize())
		}
		xPK := publicKey[:spec.xSize]
		mlPKBytes := publicKey[spec.xSize:]
		xsk := make([]byte, spec.xSize)
		defer zeroBytes(xsk)
		if _, err := rand.Read(xsk); err != nil {
			return nil, nil, err
		}
		xCT, err := xPublic(spec.curve, xsk)
		if err != nil {
			return nil, nil, err
		}
		xSS, err := xShared(spec.curve, xsk, xPK)
		if err != nil {
			return nil, nil, err
		}
		mlPK, err := ml.UnmarshalBinaryPublicKey(mlPKBytes)
		if err != nil {
			return nil, nil, err
		}
		mlCT, mlSS, err := ml.Encapsulate(mlPK)
		if err != nil {
			return nil, nil, err
		}
		defer zeroBytes(mlSS)
		defer zeroBytes(xSS)
		ct := append(append([]byte(nil), xCT...), mlCT...)
		ss := compositeKEMKDF(algorithm, mlSS, xSS, xCT, xPK)
		return ct, ss, nil
	}

	scheme, err := lookupKEMScheme(algorithm)
	if err != nil {
		return nil, nil, err
	}
	if len(publicKey) != scheme.PublicKeySize() {
		return nil, nil, fmt.Errorf("chave pública %s com tamanho %d, esperado %d", algorithm, len(publicKey), scheme.PublicKeySize())
	}
	pk, err := scheme.UnmarshalBinaryPublicKey(publicKey)
	if err != nil {
		return nil, nil, err
	}
	return scheme.Encapsulate(pk)
}

// Decapsulate recovers the shared secret from ciphertext using privateKey.
func Decapsulate(algorithm string, privateKey, ciphertext []byte) ([]byte, error) {
	if spec, ok := compositeKEMSchemes[algorithm]; ok {
		ml := kemschemes.ByName(spec.mlkem)
		if ml == nil {
			return nil, fmt.Errorf("ML-KEM interno indisponível: %s", spec.mlkem)
		}
		wantSK := spec.xSize + ml.PrivateKeySize()
		wantCT := spec.xSize + ml.CiphertextSize()
		if len(privateKey) != wantSK {
			return nil, fmt.Errorf("chave privada composite com tamanho %d, esperado %d", len(privateKey), wantSK)
		}
		if len(ciphertext) != wantCT {
			return nil, fmt.Errorf("ciphertext composite com tamanho %d, esperado %d", len(ciphertext), wantCT)
		}
		xsk := privateKey[:spec.xSize]
		mlSKBytes := privateKey[spec.xSize:]
		xCT := ciphertext[:spec.xSize]
		mlCT := ciphertext[spec.xSize:]
		xPK, err := xPublic(spec.curve, xsk)
		if err != nil {
			return nil, err
		}
		xSS, err := xShared(spec.curve, xsk, xCT)
		if err != nil {
			return nil, err
		}
		mlSK, err := ml.UnmarshalBinaryPrivateKey(mlSKBytes)
		if err != nil {
			return nil, err
		}
		mlSS, err := ml.Decapsulate(mlSK, mlCT)
		if err != nil {
			return nil, err
		}
		defer zeroBytes(mlSS)
		defer zeroBytes(xSS)
		return compositeKEMKDF(algorithm, mlSS, xSS, xCT, xPK), nil
	}

	scheme, err := lookupKEMScheme(algorithm)
	if err != nil {
		return nil, err
	}
	if len(privateKey) != scheme.PrivateKeySize() {
		return nil, fmt.Errorf("chave privada %s com tamanho %d, esperado %d", algorithm, len(privateKey), scheme.PrivateKeySize())
	}
	if len(ciphertext) != scheme.CiphertextSize() {
		return nil, fmt.Errorf("ciphertext %s com tamanho %d, esperado %d", algorithm, len(ciphertext), scheme.CiphertextSize())
	}
	sk, err := scheme.UnmarshalBinaryPrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return scheme.Decapsulate(sk, ciphertext)
}
