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

// Package keystore abstrai onde o material privado mora. A chave privada
// nunca sai do provider: operações de assinatura e decapsulamento acontecem
// dentro dele.
package keystore

import (
	"fmt"
	"os"
	"strings"
)

// Signer assina mensagens com a chave privada mantida pelo provider.
type Signer interface {
	Algorithm() string
	// Public devolve a chave pública; implementações devem retornar uma
	// cópia, nunca o slice interno.
	Public() []byte
	Sign(msg []byte) ([]byte, error)
}

// Decrypter decapsula ciphertexts KEM com a chave privada do provider.
type Decrypter interface {
	Algorithm() string
	// Public devolve a chave pública; implementações devem retornar uma
	// cópia, nunca o slice interno.
	Public() []byte
	Decapsulate(ciphertext []byte) ([]byte, error)
}

// OpenOptions carrega parâmetros de abertura de chave. A passphrase nunca vem
// de argumento posicional de CLI: o caller resolve via PassEnv (nome de
// variável de ambiente), prompt sem echo ou arquivo 0600 e preenche
// Passphrase. Providers devem zerar cópias derivadas após o uso.
type OpenOptions struct {
	Passphrase []byte
	PassEnv    string
}

// resolvePassphrase devolve a passphrase efetiva: Passphrase quando
// preenchida, senão o conteúdo da variável de ambiente PassEnv.
func (o *OpenOptions) resolvePassphrase() ([]byte, error) {
	if o == nil {
		return nil, nil
	}
	if len(o.Passphrase) > 0 {
		return o.Passphrase, nil
	}
	if o.PassEnv == "" {
		return nil, nil
	}
	v := os.Getenv(o.PassEnv)
	if v == "" {
		return nil, fmt.Errorf("keystore: variável de ambiente %q vazia ou não definida", o.PassEnv)
	}
	return []byte(v), nil
}

// Providers registrados por scheme de URI. Cada provider recebe a URI
// completa e interpreta seu próprio formato. Novos backends (pkcs11://,
// kms-aws:) entram aqui; os mapas são variáveis para injeção em testes.
var (
	signerProviders = map[string]func(uri string, opts *OpenOptions) (Signer, error){
		"file": openFileSigner,
	}
	decrypterProviders = map[string]func(uri string, opts *OpenOptions) (Decrypter, error){
		"file": openFileDecrypter,
	}
)

// OpenSigner resolve a URI de chave e abre um Signer no provider do scheme.
// O provider file: aceita file:path, file:///abs/path e file://localhost/path
// (authority não-vazia que não seja localhost é rejeitada — não há
// transporte remoto).
func OpenSigner(uri string, opts *OpenOptions) (Signer, error) {
	open, err := providerFor(signerProviders, uri)
	if err != nil {
		return nil, err
	}
	return open(uri, opts)
}

// OpenDecrypter resolve a URI de chave e abre um Decrypter no provider do
// scheme. O provider file: aceita file:path, file:///abs/path e
// file://localhost/path (mesma regra de OpenSigner).
func OpenDecrypter(uri string, opts *OpenOptions) (Decrypter, error) {
	open, err := providerFor(decrypterProviders, uri)
	if err != nil {
		return nil, err
	}
	return open(uri, opts)
}

func providerFor[T any](providers map[string]T, uri string) (T, error) {
	var zero T
	scheme, _, found := strings.Cut(uri, ":")
	if !found || scheme == "" {
		return zero, fmt.Errorf("keystore: URI de chave sem scheme: %q", uri)
	}
	// Scheme é case-insensitive (RFC 3986); o resto da URI não é tocado.
	open, ok := providers[strings.ToLower(scheme)]
	if !ok {
		// Reporta só o scheme: a URI pode carregar credenciais
		// (ex.: pkcs11://token?pin=…) e não deve vazar em logs/erros.
		return zero, fmt.Errorf("keystore: scheme de chave não suportado: %q", scheme)
	}
	return open, nil
}

// openFileSigner e openFileDecrypter estão em file.go: despacham pelo campo
// version — v2 cifrado em file.go, v1 legado read-only em legacy.go.
