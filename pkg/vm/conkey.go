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

package vm

import (
	"os"
	"time"
	"unicode/utf8"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"golang.org/x/term"
)

// conKeyStall é o tempo máximo de espera por bytes que completam uma
// sequência parcial do ConKey. Uma seta (ESC [ A) pode chegar em vários
// pacotes e o ESC sozinho também é uma tecla válida — sem esse teto, um
// ESC solto num ConKey() bloqueante esperaria a sequência completa para
// sempre. 150ms é folga de sobra para terminais locais e PTYs.
const conKeyStall = 150 * time.Millisecond

// conKeyStatus é o resultado de conKeyWaitMore (ver conkey_unix.go e
// conkey_windows.go — a espera por dados no stdin é específica de plataforma).
type conKeyStatus int

const (
	conKeyData    conKeyStatus = iota // bytes novos em v.conKeyPending
	conKeyTimeout                     // tempo esgotado sem dados
	conKeyEOF                         // stdin fechou (EOF)
	conKeyRetry                       // espera interrompida (ex.: EINTR); tentar de novo
)

// conKey implementa o nativo ConKey([nMs]) — leitura de UMA tecla por vez
// para jogos/CLI em tempo real (AdvOS). Regras:
//
//   - ConKey() sem argumento (ou negativo): bloqueia até uma tecla chegar.
//   - ConKey(0): poll — devolve na hora, "" se não houver tecla.
//   - ConKey(n), n > 0: espera até n milissegundos.
//
// Retorno (string):
//   - caractere imprimível: "a", " ", "\t", "\r" (Enter), etc. — um rune UTF-8;
//   - setas: "UP", "DOWN", "LEFT", "RIGHT" (ESC [ A-D e ESC O A-D);
//   - "HOME"/"END"/"DELETE" (ESC [ H/F, ESC O H/F e ESC [ 1~/3~/4~/7~/8~);
//   - ESC sozinho: "ESC"; Ctrl+C (byte 3): "CTRL+C";
//   - demais bytes de controle voltam como string de 1 byte (ex.: "\x01");
//   - timeout ou EOF: "" (vazio — não dá para distinguir os dois casos).
//
// Raw mode: o primeiro ConKey num terminal faz term.MakeRaw e MANTÉM o
// modo raw entre chamadas (essencial: sem isso cada tecla voltaria ao modo
// canonical e exigiria Enter). O estado original é restaurado quando a
// execução de nível superior termina (defer em Run/RunFunction). Em stdin
// não-terminal (pipe) não há raw mode, mas a leitura por tecla funciona.
//
// NÃO misture ConIn e ConKey no mesmo programa: o ConIn usa um bufio.Reader
// próprio e o ConKey lê o fd direto. O ConKey drena o que o ConIn já tiver
// bufferizado, mas bytes que o ConIn ler depois não voltam para o ConKey.
func (v *VM) conKey(arg advplrt.Value) advplrt.Value {
	fd := int(os.Stdin.Fd())
	v.ensureConKeyRaw(fd)
	v.drainConInBuffer()

	ms := -1
	if !advplrt.IsNil(arg) {
		ms = int(advplrt.ToFloat(arg))
	}

	// deadline: ms < 0 = sem deadline (bloqueia); ms == 0 = poll (deadline
	// já vencido — a primeira espera usa timeout 0 e só confirma o que já
	// está pendente ou legível no fd).
	var deadline time.Time
	hasDeadline := ms >= 0
	if ms > 0 {
		deadline = time.Now().Add(time.Duration(ms) * time.Millisecond)
	}

	for {
		if key, n, need := parseConKeyKey(v.conKeyPending); !need {
			v.conKeyPending = v.conKeyPending[n:]
			return advplrt.NewString(key)
		}

		// Precisa de mais bytes. O teto de conKeyStall só se aplica quando
		// já há bytes pendentes formando uma sequência incompleta — sem
		// pendência, a espera é o deadline inteiro (ou infinita, no modo
		// bloqueante), senão um ConKey() sem tecla travaria à toa.
		wait := time.Duration(-1)
		if hasDeadline {
			wait = time.Until(deadline)
			if wait < 0 {
				wait = 0
			}
		}
		if len(v.conKeyPending) > 0 && (wait < 0 || wait > conKeyStall) {
			wait = conKeyStall
		}

		switch v.conKeyWaitMore(wait) {
		case conKeyData, conKeyRetry:
			continue
		case conKeyEOF:
			v.conKeyPending = nil
			return advplrt.NewString("")
		default: // conKeyTimeout
			if len(v.conKeyPending) > 0 {
				// Sequência incompleta no teto do stall: resolve à força —
				// ESC pendente vira "ESC", UTF-8 truncado vira RuneError.
				key, n := forceConKeyKey(v.conKeyPending)
				v.conKeyPending = v.conKeyPending[n:]
				return advplrt.NewString(key)
			}
			return advplrt.NewString("")
		}
	}
}

// ensureConKeyRaw coloca o stdin em raw mode na primeira chamada, guardando
// o estado anterior em v.conKeyOld para o restore no fim da execução. Em
// stdin não-terminal (pipe/redirect) não há o que fazer — a leitura por
// tecla funciona do mesmo jeito via select/poll.
func (v *VM) ensureConKeyRaw(fd int) {
	if v.conKeyOld != nil || !term.IsTerminal(fd) {
		return
	}
	if old, err := term.MakeRaw(fd); err == nil {
		v.conKeyOld = old
	}
}

// restoreConKey devolve o terminal ao modo anterior ao primeiro ConKey.
// Chamado por defer no fim de Run/RunFunction (só quando a VM fica sem
// frames — chamadas internas de RunFunction não restauram no meio do jogo).
func (v *VM) restoreConKey() {
	if v.conKeyOld == nil {
		return
	}
	term.Restore(int(os.Stdin.Fd()), v.conKeyOld)
	v.conKeyOld = nil
}

// drainConInBuffer move para conKeyPending os bytes que o bufio.Reader do
// ConIn já leu do fd mas ainda não consumiu — sem isso o ConKey perderia
// teclas digitadas adiantadas enquanto um ConIn estava ativo.
func (v *VM) drainConInBuffer() {
	if v.stdinReader == nil {
		return
	}
	for v.stdinReader.Buffered() > 0 {
		b, err := v.stdinReader.ReadByte()
		if err != nil {
			return
		}
		v.conKeyPending = append(v.conKeyPending, b)
	}
}

// parseConKeyKey tenta extrair UMA tecla do início de buf.
// Devolve (tecla, bytes consumidos, precisaDeMaisBytes).
func parseConKeyKey(buf []byte) (string, int, bool) {
	if len(buf) == 0 {
		return "", 0, true
	}
	b := buf[0]
	switch {
	case b == 0x1b: // ESC — pode ser tecla ESC ou início de sequência
		return parseConKeyEsc(buf)
	case b == 3: // Ctrl+C
		return "CTRL+C", 1, false
	case b < 0x20 || b == 0x7f:
		// Enter ("\r"), Tab ("\t"), Ctrl+A..Z e DEL: devolve o byte cru,
		// o programa compara com Chr()/"\xNN" como quiser.
		return string(buf[:1]), 1, false
	case !utf8.FullRune(buf):
		return "", 0, true // sequência UTF-8 multi-byte ainda incompleta
	default:
		r, size := utf8.DecodeRune(buf)
		return string(r), size, false
	}
}

// parseConKeyEsc trata buf começando com ESC (0x1b).
func parseConKeyEsc(buf []byte) (string, int, bool) {
	if len(buf) == 1 {
		return "", 0, true // ESC solto ou introducer de sequência — aguarda
	}
	switch buf[1] {
	case '[': // CSI: ESC [ <final> ou ESC [ <n> ~
		if len(buf) < 3 {
			return "", 0, true
		}
		switch buf[2] {
		case 'A', 'B', 'C', 'D', 'H', 'F':
			return conKeyEscName(buf[2]), 3, false
		case '1', '3', '4', '7', '8': // Home/Delete/End no formato "ESC [ n ~"
			if len(buf) < 4 {
				return "", 0, true
			}
			if buf[3] != '~' {
				return "ESC", 1, false
			}
			return conKeyTildeName(buf[2]), 4, false
		default:
			// Sequência CSI não reconhecida (ex.: ESC [ Z shift-tab,
			// F-keys ESC [ 11 ~): reporta ESC e deixa o resto pendente.
			return "ESC", 1, false
		}
	case 'O': // SS3 (application cursor mode): ESC O <letra>
		if len(buf) < 3 {
			return "", 0, true
		}
		if name, ok := conKeySS3Name(buf[2]); ok {
			return name, 3, false
		}
		return "ESC", 1, false
	default:
		// ESC seguido de byte solto: a tecla é ESC; o byte seguinte será
		// lido como a próxima tecla na próxima chamada.
		return "ESC", 1, false
	}
}

// forceConKeyKey resolve um pending travado (stall de conKeyStall sem a
// sequência completar): ESC pendente vira "ESC"; qualquer outra coisa é
// decodificada como rune (UTF-8 truncado vira RuneError, byte a byte).
func forceConKeyKey(buf []byte) (string, int) {
	if buf[0] == 0x1b {
		return "ESC", 1
	}
	r, size := utf8.DecodeRune(buf)
	return string(r), size
}

// conKeyEscName mapeia o byte final de ESC [ <b> e ESC O <b> para o nome
// da tecla. 'H'/'F' são Home/End no modo application do xterm.
func conKeyEscName(b byte) string {
	switch b {
	case 'A':
		return "UP"
	case 'B':
		return "DOWN"
	case 'C':
		return "RIGHT"
	case 'D':
		return "LEFT"
	case 'H':
		return "HOME"
	case 'F':
		return "END"
	}
	return ""
}

// conKeySS3Name é o mesmo mapa do CSI para a forma ESC O <letra>, com ok
// para distinguir final desconhecido.
func conKeySS3Name(b byte) (string, bool) {
	name := conKeyEscName(b)
	return name, name != ""
}

// conKeyTildeName mapeia o dígito de ESC [ <n> ~ (Home/Delete/End).
func conKeyTildeName(b byte) string {
	switch b {
	case '1', '7':
		return "HOME"
	case '3':
		return "DELETE"
	case '4', '8':
		return "END"
	}
	return ""
}
