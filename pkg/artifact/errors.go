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

import "errors"

// Erros sentinela de ParseTrailer/ExtractPayload/Verify. Todos os erros
// retornados pelo parser e pelo verificador embrulham um destes via %w —
// use errors.Is para classificar a falha sem depender do texto da mensagem.
var (
	// ErrUnsigned é classificação, não falha: o arquivo não termina com o
	// magic "XPOLIOSIG\x01", logo é um artefato legado v0 sem trailer.
	ErrUnsigned = errors.New("artefato sem trailer de assinatura")
	// ErrMalformed indica trailer corrompido ou hostilmente construído:
	// magic truncado, sigblock_len inconsistente com o tamanho real,
	// offsets fora dos limites, sig_count/alg_id_len/sig_len/chain_len
	// absurdos ou JSON de cadeia/envelope inválido.
	ErrMalformed = errors.New("trailer de assinatura malformado")
	// ErrTampered indica artefato adulterado: o SHA3-256 do payload extraído
	// não confere com o digest gravado no trailer. Distingue adulteração de
	// autoria inválida (esta última é detectada na verificação de assinatura).
	ErrTampered = errors.New("artefato adulterado: digest do payload não confere")
	// ErrAlreadySigned é usado por Sign (Task 9) para rejeitar re-assinatura
	// de artefato que já possui trailer com sig_count > 0, e por Encrypt
	// (Task 12) para rejeitar cifragem de artefato assinado — cifrar muda o
	// digest e invalidaria a assinatura (a ordem correta é encrypt→sign).
	ErrAlreadySigned = errors.New("artefato já possui trailer de assinatura")
	// ErrEncrypted é usado por Verify (flags.encrypted checado depois das
	// assinaturas) e por Encrypt sobre artefato já cifrado: o payload
	// cifrado exige um keystore.Decrypter para voltar a ser lido.
	ErrEncrypted = errors.New("artefato cifrado: decrypter ausente")
	// ErrAlgorithmMismatch é usado por Decrypt quando o algoritmo KEM do
	// decrypter difere do kem_alg gravado no ENCBLOCK — chave certa do
	// tipo errado, erro do caller e não do artefato.
	ErrAlgorithmMismatch = errors.New("algoritmo do decrypter difere do artefato")
	// ErrInsufficientSigs indica trailer íntegro cujo número de assinaturas
	// não atinge policy.min_signatures do trust store. É falha de política,
	// não de formato nem de criptografia — as assinaturas presentes podem
	// ser todas válidas.
	ErrInsufficientSigs = errors.New("assinaturas insuficientes para a política do trust store")
	// ErrBadSignature indica assinatura criptograficamente inválida sobre
	// signaturePayload(alg, digest, contextDigest) — cobre também strip de
	// ENCBLOCK/flags (contexto divergente) e é distinto de ErrTampered (digest do
	// payload divergente): adulteração de conteúdo e autoria inválida são
	// diagnósticos diferentes.
	ErrBadSignature = errors.New("assinatura do artefato inválida")
	// ErrManifestMismatch indica release adulterado: um arquivo do
	// diretório verificado diverge do manifesto (hash ou tamanho) ou está
	// ausente. É o análogo do ErrTampered para o manifesto de release —
	// adulteração de conteúdo, distinta de autoria inválida
	// (ErrBadSignature sobre o corpo do manifesto).
	ErrManifestMismatch = errors.New("arquivo diverge do manifesto de release")
)
