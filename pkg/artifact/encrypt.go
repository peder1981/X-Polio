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

package artifact

// encrypt.go — Task 12: cifragem KEM de artefatos (encrypt-then-sign).
//
// DECISÃO DE WIRE (onde mora o ciphertext): pqc.Seal produz um
// EncryptionEnvelope JSON que já carrega o ciphertext em base64 — gravá-lo
// inteiro no ENCBLOCK e o ct de novo na região de payload duplicaria o corpo
// cifrado. Escolha: a região de payload passa a ser o ciphertext AEAD cru
// (bytes binários), e o envelope gravado no envelope_json do ENCBLOCK vai com
// o campo ciphertext DETACADO ("") — o kem_ciphertext, nonce, algoritmo e
// metadados ficam no ENCBLOCK; o corpo fica no payload. Decrypt religa os
// dois antes de abrir. Consequências:
//   - nenhum byte de ct é gravado duas vezes (nem base64 dentro do JSON);
//   - payload_digest/SHA3-256 cobre o ciphertext: a assinatura do
//     encrypt-then-sign autentica o corpo cifrado sem decifrar;
//   - o ENCBLOCK inteiro (kem_ciphertext, nonce, metadados) é vinculado à
//     assinatura via contextDigest — e o kem_ciphertext ainda está no AAD
//     do AEAD, então trocá-lo quebra a autenticação do GCM mesmo sem sig.
//
// Composição: Encrypt só opera sobre artefato SEM trailer. Já cifrado →
// ErrEncrypted; já assinado → ErrAlreadySigned (cifrar mudaria o digest e
// mataria a assinatura — a ordem correta é compile → encrypt → sign). O
// trailer intermediário gravado por Encrypt tem sig_count=0, válido apenas
// com flags.encrypted; Sign o completa com a primeira assinatura sem
// precisar de Append.

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
)

// Encrypt cifra o payload do artefato em path in-place (escrita atômica,
// permissões preservadas): o arquivo passa a ser
//
//	ciphertext | ENCBLOCK | SIGBLOCK(sig_count=0, flags.encrypted) | magic
//
// O ciphertext é pqc.Seal(kemAlgorithm, kemPublicKey, payload) com o corpo
// AEAD detacado para a região de payload — ver a decisão de wire no topo do
// arquivo. O artefato resultante é válido para ParseTrailer/ExtractPayload,
// mas ainda NÃO está assinado: a ordem correta é encrypt→sign, de modo que a
// assinatura cubra o digest do ciphertext (verificável sem decifrar).
//
// Recusas:
//   - artefato com trailer e ENCBLOCK (já cifrado) → ErrEncrypted;
//   - artefato com trailer (assinado, com ou sem sigs válidas) →
//     ErrAlreadySigned: cifrar mudaria o digest e invalidaria a assinatura;
//   - kemAlgorithm/kemPublicKey vazios ou rejeitados por pqc.Encapsulate →
//     erro do Seal propagado com contexto.
func Encrypt(path string, kemAlgorithm string, kemPublicKey []byte) error {
	if kemAlgorithm == "" {
		return errors.New("artifact: algoritmo KEM ausente")
	}
	if len(kemPublicKey) == 0 {
		return errors.New("artifact: chave pública KEM ausente")
	}
	payload, trailer, err := ExtractPayload(path)
	if err != nil {
		return err // leitura, ErrMalformed ou ErrTampered propagam como estão
	}
	if trailer != nil {
		if trailer.Enc != nil {
			return fmt.Errorf("artifact: %w", ErrEncrypted)
		}
		return fmt.Errorf("artifact: %w — cifre antes de assinar (compile → encrypt → sign)", ErrAlreadySigned)
	}

	env, err := pqc.Seal(kemAlgorithm, kemPublicKey, payload)
	if err != nil {
		return fmt.Errorf("artifact: cifrar payload: %w", err)
	}
	ct, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		return fmt.Errorf("artifact: ciphertext do envelope ilegível: %w", err)
	}
	// Detached: o corpo AEAD mora na região de payload; o envelope_json do
	// ENCBLOCK carrega só o contexto de decifragem (kem_ct, nonce, metas).
	env.Ciphertext = ""

	nt := &Trailer{
		PayloadDigest: Digest(ct),
		PayloadLen:    uint64(len(ct)),
		Enc:           &EncBlock{Algorithm: kemAlgorithm, Envelope: env},
	}
	blob, err := marshalTrailer(nt)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("artifact: stat do artefato: %w", err)
	}
	out := make([]byte, 0, len(ct)+len(blob))
	out = append(out, ct...)
	out = append(out, blob...)
	return writeFileAtomic(path, out, info.Mode().Perm())
}

// Decrypt devolve o plaintext de um artefato cifrado. payload é o que
// ExtractPayload devolveu — a região de payload do artefato, que para
// artefato cifrado É o ciphertext AEAD detacado (ver decisão de wire no topo
// do arquivo). trailer.Enc é obrigatório: chamadores devem chegar aqui via
// Verify → ErrEncrypted, nunca por tentativa.
//
// O algoritmo do decrypter deve casar exatamente com o kem_alg do ENCBLOCK:
// divergência é erro do caller (ErrAlgorithmMismatch), não do artefato. O
// trailer nunca é mutado — o envelope é copiado e o ciphertext religado só
// na cópia, para que um marshalTrailer posterior sobre o mesmo trailer não
// embuta o ct no JSON.
//
// Falha de autenticação do AEAD (chave errada, kem_ct/nonce trocados) vem de
// pqc.OpenDecapsulator — o decrypter só decapsula; o segredo nunca sai do
// provider (mesmo contrato de keystore.Signer).
func Decrypt(payload []byte, trailer *Trailer, d keystore.Decrypter) ([]byte, error) {
	if d == nil {
		return nil, errors.New("artifact: decrypter ausente")
	}
	if trailer == nil {
		return nil, fmt.Errorf("artifact: %w", ErrUnsigned)
	}
	if trailer.Enc == nil || trailer.Enc.Envelope == nil {
		return nil, fmt.Errorf("artifact: %w — ENCBLOCK ausente, artefato não está cifrado", ErrMalformed)
	}
	if d.Algorithm() != trailer.Enc.Algorithm {
		return nil, fmt.Errorf("artifact: algoritmo do decrypter %q difere do kem_alg %q do artefato: %w",
			d.Algorithm(), trailer.Enc.Algorithm, ErrAlgorithmMismatch)
	}
	env := *trailer.Enc.Envelope // cópia: o trailer recebido nunca é mutado
	if env.Ciphertext != "" {
		// Nosso wire detaca o ct para a região de payload; envelope com
		// ciphertext embutido é wire ambíguo (duas fontes para o corpo).
		return nil, fmt.Errorf("artifact: envelope_json carrega ciphertext embutido; o corpo cifrado deve estar só na região de payload: %w", ErrMalformed)
	}
	env.Ciphertext = base64.StdEncoding.EncodeToString(payload)
	plain, err := pqc.OpenDecapsulator(trailer.Enc.Algorithm, d.Decapsulate, &env)
	if err != nil {
		return nil, fmt.Errorf("artifact: decifrar artefato: %w", err)
	}
	return plain, nil
}
