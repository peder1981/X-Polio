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
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha3"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

const envelopeVersion = 1
const envelopeDomain = "XPolio-PQC-Envelope-v1"

// EncryptionEnvelope is the versioned JSON representation produced by Seal.
// All binary fields are standard base64 so the envelope can be transported in
// JSON/text systems without a bespoke parser.
type EncryptionEnvelope struct {
	Version       int    `json:"version"`
	Algorithm     string `json:"algorithm"`
	KEMCiphertext string `json:"kem_ciphertext"`
	Nonce         string `json:"nonce"`
	Ciphertext    string `json:"ciphertext"`
	CreatedAt     string `json:"created_at"`
}

func envelopeKey(sharedSecret []byte, algorithm string) []byte {
	h := sha3.New256()
	h.Write([]byte(envelopeDomain))
	h.Write([]byte{0})
	writeLengthPrefixed(h, []byte(algorithm))
	writeLengthPrefixed(h, sharedSecret)
	return h.Sum(nil)
}

func envelopeAAD(algorithm string, kemCiphertext []byte) []byte {
	h := sha3.New256()
	h.Write([]byte(envelopeDomain))
	h.Write([]byte{0})
	writeLengthPrefixed(h, []byte(algorithm))
	writeLengthPrefixed(h, kemCiphertext)
	return h.Sum(nil)
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Seal encrypts plaintext to a KEM public key using AES-256-GCM. The
// AEAD additional data binds the algorithm and KEM ciphertext, preventing an
// attacker from transplanting the body into another algorithm context.
func Seal(algorithm string, publicKey, plaintext []byte) (*EncryptionEnvelope, error) {
	kemCT, ss, err := Encapsulate(algorithm, publicKey)
	if err != nil {
		return nil, err
	}
	defer zeroBytes(ss)
	key := envelopeKey(ss, algorithm)
	defer zeroBytes(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	aad := envelopeAAD(algorithm, kemCT)
	body := aead.Seal(nil, nonce, plaintext, aad)
	return &EncryptionEnvelope{
		Version:       envelopeVersion,
		Algorithm:     algorithm,
		KEMCiphertext: base64.StdEncoding.EncodeToString(kemCT),
		Nonce:         base64.StdEncoding.EncodeToString(nonce),
		Ciphertext:    base64.StdEncoding.EncodeToString(body),
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// Open decrypts an envelope produced by Seal. The algorithm argument must
// match the envelope algorithm exactly; silent algorithm negotiation is not
// allowed.
func Open(algorithm string, privateKey []byte, env *EncryptionEnvelope) ([]byte, error) {
	return OpenDecapsulator(algorithm, func(kemCiphertext []byte) ([]byte, error) {
		return Decapsulate(algorithm, privateKey, kemCiphertext)
	}, env)
}

// OpenDecapsulator decrypts an envelope produced by Seal using an external
// decapsulation function — the variant of Open for keystore.Decrypter-style
// providers where the private key never leaves the provider boundary. The
// returned shared secret is zeroed after the key derivation, like Open.
func OpenDecapsulator(algorithm string, decapsulate func(kemCiphertext []byte) ([]byte, error), env *EncryptionEnvelope) ([]byte, error) {
	if env == nil {
		return nil, errors.New("envelope ausente")
	}
	if env.Version != envelopeVersion {
		return nil, fmt.Errorf("versão de envelope %d não suportada", env.Version)
	}
	if env.Algorithm != algorithm {
		return nil, fmt.Errorf("algoritmo do envelope %q difere do solicitado %q", env.Algorithm, algorithm)
	}
	kemCT, err := base64.StdEncoding.DecodeString(env.KEMCiphertext)
	if err != nil {
		return nil, fmt.Errorf("kem_ciphertext inválido: %w", err)
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return nil, fmt.Errorf("nonce inválido: %w", err)
	}
	body, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		return nil, fmt.Errorf("ciphertext inválido: %w", err)
	}
	ss, err := decapsulate(kemCT)
	if err != nil {
		return nil, err
	}
	defer zeroBytes(ss)
	key := envelopeKey(ss, algorithm)
	defer zeroBytes(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != aead.NonceSize() {
		return nil, fmt.Errorf("nonce com tamanho %d, esperado %d", len(nonce), aead.NonceSize())
	}
	plain, err := aead.Open(nil, nonce, body, envelopeAAD(algorithm, kemCT))
	if err != nil {
		return nil, errors.New("falha de autenticação/decifragem do envelope")
	}
	return plain, nil
}
