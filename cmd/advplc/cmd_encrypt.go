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

// cmd_encrypt.go — "advplc encrypt" e a integração de cifragem KEM do
// pipeline de artefatos (Task 12): `compile --encrypt-for` cifra o
// .bytecode recém-gravado e `exec --decrypt-key` decifra na carga.
//
// O wire e a composição encrypt-then-sign moram em pkg/artifact; este
// arquivo só resolve arquivos de chave e URIs e imprime resumos.

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/ui"
)

var encryptValueFlags = map[string]bool{"in": true, "key": true}

func printEncryptUsage() {
	fmt.Println(`uso: advplc encrypt --in app.bytecode --key kem.pub.json

Cifra o payload de um artefato (.bytecode) para uma chave pública KEM,
substituindo o conteúdo por ciphertext + ENCBLOCK (flags.encrypted). O
artefato NÃO fica assinado — a ordem correta é encrypt → sign, de modo que
a assinatura cubra o digest do ciphertext (encrypt-then-sign).

Opções:
  --in <path>    artefato a cifrar (obrigatória; aceita posicional)
  --key <path>   arquivo de chave KEM pública — o --public-out de
                 'advplc crypto keygen --kem ALG' (kind kem-public;
                 kem-private também é aceito, usa-se só a parte pública)

Recusas: artefato já cifrado (ErrEncrypted) ou já assinado
(ErrAlreadySigned — cifre antes de assinar).

Exemplos:
  advplc encrypt --in app.bytecode --key deploy.kem.pub.json
  advplc compile app.prw -o app.bytecode --encrypt-for deploy.kem.pub.json --sign --key file:build.key.json
  advplc exec app.bytecode --decrypt-key file:deploy.kem.json --pass-env XPLIC_KEY_PASS`)
}

func cmdEncrypt(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printEncryptUsage()
		return nil
	}
	f, err := parseFlagArgs(args, encryptValueFlags, nil)
	if err != nil {
		return err
	}
	in := f.values["in"]
	if in == "" && len(f.positionals) > 0 {
		in = f.positionals[0]
	}
	if in == "" {
		return errors.New("flag obrigatória ausente: --in")
	}
	if f.values["key"] == "" {
		return errors.New("flag obrigatória ausente: --key")
	}
	alg, pub, err := leChavePublicaKEM(f.values["key"])
	if err != nil {
		return err
	}
	return cifraArtefato(in, alg, pub)
}

// leChavePublicaKEM lê um arquivo de chave pública KEM (o --public-out de
// `crypto keygen --kem`, formato key file v1). kem-private também serve:
// o arquivo carrega a chave pública em claro e só ela é usada — cifrar não
// precisa de material privado.
func leChavePublicaKEM(path string) (algorithm string, publicKey []byte, err error) {
	kind, alg, pub, _, err := keystore.ReadV1(path)
	if err != nil {
		return "", nil, err
	}
	if kind != "kem-public" && kind != "kem-private" {
		return "", nil, fmt.Errorf("--key deve ser uma chave KEM (kem-public), veio %q", kind)
	}
	if len(pub) == 0 {
		return "", nil, fmt.Errorf("--key %s não contém chave pública", path)
	}
	return alg, pub, nil
}

// resolveEncryptFor resolve --encrypt-for a partir de Options — nil,nil
// quando a flag está ausente. compile a chama ANTES de compilar/gravar para
// falhar cedo (arquivo ilegível/kind errado não gera .bytecode em claro).
func resolveEncryptFor(opts *Options) (string, []byte, error) {
	if opts.encryptFor == "" {
		return "", nil, nil
	}
	alg, pub, err := leChavePublicaKEM(opts.encryptFor)
	if err != nil {
		return "", nil, fmt.Errorf("--encrypt-for %s: %w", opts.encryptFor, err)
	}
	return alg, pub, nil
}

// cifraArtefato cifra o artefato já gravado em path e imprime o resumo —
// a parte do fluxo que exige o arquivo existente (espelha carimbaArtefato).
func cifraArtefato(path, kemAlgorithm string, kemPublicKey []byte) error {
	if err := artifact.Encrypt(path, kemAlgorithm, kemPublicKey); err != nil {
		return err
	}
	fmt.Printf("cifrado: %s (kem=%s) — assine para selar (encrypt-then-sign)\n", path, kemAlgorithm)
	return nil
}

// abreDecrypterCLI abre o decrypter da URI. Se a chave exige passphrase
// (key file v2) e nenhuma foi resolvida, pede sem eco quando stdin é TTY e
// tenta de novo; sem TTY propaga keystore.ErrNoPassphrase. Key files v1
// abrem sem passphrase direto. Espelha abreSignerCLI.
func abreDecrypterCLI(uri string, popts *keystore.OpenOptions) (keystore.Decrypter, error) {
	decrypter, err := keystore.OpenDecrypter(uri, popts)
	if err == nil || !errors.Is(err, keystore.ErrNoPassphrase) {
		return decrypter, err
	}
	if !ui.IsTerminal(os.Stdin) {
		return nil, err
	}
	fmt.Fprint(os.Stderr, "Passphrase da chave: ")
	b, rerr := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if rerr != nil {
		return nil, fmt.Errorf("lendo passphrase: %w", rerr)
	}
	return keystore.OpenDecrypter(uri, &keystore.OpenOptions{Passphrase: b})
}

// decifraArtefatoExec é o caminho de decifragem do loader (`advplc exec`):
// Verify autenticou o artefato cifrado (sigs sobre o ciphertext) e terminou
// em ErrEncrypted — aqui re-extraímos payload+trailer e deciframos com o
// decrypter de --decrypt-key. A extração reconfer formato e digest antes de
// qualquer decapsulamento; devolve o plaintext para LoadBytecodeBytes.
func decifraArtefatoExec(path string, opts *Options) ([]byte, error) {
	if opts.decryptKey == "" {
		return nil, fmt.Errorf("artefato cifrado %s: informe --decrypt-key <uri> (ex.: file:deploy.kem.json)", path)
	}
	payload, trailer, err := artifact.ExtractPayload(path)
	if err != nil {
		return nil, fmt.Errorf("verificação do artefato %s: %w", path, err)
	}
	popts, err := resolveKeyPassphrase(opts.passEnv, opts.passFile)
	if err != nil {
		return nil, err
	}
	d, err := abreDecrypterCLI(opts.decryptKey, popts)
	if err != nil {
		return nil, err
	}
	plain, err := artifact.Decrypt(payload, trailer, d)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "decifrado: %s (kem=%s)\n", path, trailer.Enc.Algorithm)
	return plain, nil
}
