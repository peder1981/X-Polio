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

package trust

import "errors"

// Erros sentinela de ChainVerify. Todos os erros retornados pela
// verificação de cadeia embrulham um destes via %w — use errors.Is para
// classificar a falha sem depender do texto da mensagem.
var (
	// ErrBadChain indica cadeia malformada ou criptograficamente quebrada:
	// tamanho fora de [1,3], elo ausente, chave do emissor ilegível,
	// assinatura de um elo inválida ou raiz que não é autoassinada.
	ErrBadChain = errors.New("cadeia de certificados inválida")
	// ErrUntrusted indica cadeia íntegra cuja raiz não está ancorada no
	// trust store (fingerprint ausente ou not_after da root vencido).
	ErrUntrusted = errors.New("raiz fora do trust store")
	// ErrExpired indica elo fora da janela de validade no instante de
	// verificação. Not-yet-valid e expirado compartilham o sentinel.
	ErrExpired = errors.New("certificado fora da janela de validade")
	// ErrRevoked indica elo cujo fingerprint de subject consta em uma CRL.
	// Revogar a raiz equivale a distrust — aplica-se a todos os elos.
	ErrRevoked = errors.New("certificado revogado")
	// ErrCRLMissing indica política revocation=required sem CRL aplicável
	// e verificada cobrindo algum elo da cadeia.
	ErrCRLMissing = errors.New("crl exigida pela política ausente")
	// ErrInvalidCRL indica CRL aplicável à cadeia (Issuer == emissor de
	// algum elo) que não verifica: estrutura inválida, binding de emissor
	// quebrado ou assinatura adulterada. Em qualquer política — inclusive
	// best-effort, que tolera AUSÊNCIA de CRL, nunca CRL adulterada.
	ErrInvalidCRL = errors.New("crl inválida ou adulterada")
)
