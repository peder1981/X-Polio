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

package db

// Cliente do License Server do Protheus para trava nomeada (LockByName) e
// numeração (GetSXENum). Com LegacyLockByName/LegacyAutoNum no padrão (1),
// o AppServer manda essas chamadas ao License Server ([LicenseClient] do
// appserver.ini). Para conviver com ele, o X-Polio fala o mesmo protocolo.
//
// Protocolo medido em 22/12/2026 (proxy TCP entre o AppServer 20.3.2.14 e o
// License Server 3.7.2 do Docker; nomes das chamadas em getLicenseStr() do
// libaplinux.so):
//
//   - handshake: o cliente manda 192 bytes ("--ADVANCEDPR--", versão 00 05,
//     data de build "20210324103317" em 0x73, 00 00 00 05 01 em 0x81, IP do
//     cliente em 0x86 e um id de 32 bits em 0xbc); o servidor responde 539
//     bytes começando com "--ADVANCEDPR--".
//   - mensagem: u32 tamanho do corpo; corpo = 21 ab, u32 tamanho do corpo,
//     u32 tamanho-10, u16 1, u16 comando e, quando há argumentos, u32 número
//     de argumentos e os valores. Tamanho com o bit 31 ligado = compactado:
//     u32 tamanho original e o corpo em zlib.
//   - valor: 'C' + texto terminado em zero, 'N' + double LE, 'L' + 1 byte
//     ('A' + u32 quantidade + valores só é lido; não apareceu no tráfego).
//   - resposta: comando c16e, u8 quantidade de valores e os valores.
//   - comandos: 6 MS_LOCKNAME e 7 MS_UNLOCKNAME (nome, ip, 0, id) -> N 1/0;
//     11 MS_LSGETNUM (chave, ip, 0, id) -> C número ou L .F. se a chave não
//     existe; 12 MS_LSCREATENUM (chave, valor) -> N 0, ou -12 se já existe;
//     13 MS_LSCONFIRMNUM e 14 MS_LSROLLBACKNUM (chave, número, ip, 0, id)
//     -> N 0; 11 (0x0b) sem argumentos abre a sessão (eco).
//
// O dono da trava é a sessão (conexão): outra sessão é recusada mesmo com o
// mesmo IP, e a trava sai quando a sessão fecha (medido). O Protheus usa uma
// sessão por AppServer, o X-Polio uma por processo.

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Comandos do License Server (índice de getLicenseStr no libaplinux.so).
const (
	lsCmdHello     = 0x0b // sem argumentos: abre a sessão (mesmo código do GetNum)
	lsCmdLockName  = 6
	lsCmdUnlock    = 7
	lsCmdGetNum    = 11
	lsCmdCreateNum = 12
	lsCmdConfirm   = 13
	lsCmdRollBack  = 14
	lsCmdReply     = 0xc16e
	lsMagic        = 0xab21
	lsHelloSize    = 192
	lsHelloReply   = 539
	lsMaxFrame     = 16 << 20
)

// LicenseClient é uma sessão com o License Server. Seguro para uso
// concorrente (as chamadas são serializadas, como no AppServer).
type LicenseClient struct {
	mu      sync.Mutex
	conn    net.Conn
	ip      string
	id      float64
	timeout time.Duration // limite de cada chamada
	broken  bool          // a conexão falhou: a sessão (e as travas dela) acabou
}

// DialLicenseServer abre a sessão. id identifica o cliente junto com o IP
// (o AppServer usa o número da thread); 0 usa o pid do processo. timeout
// vale para a conexão e para cada chamada.
func DialLicenseServer(addr string, id uint32, timeout time.Duration) (*LicenseClient, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, fmt.Errorf("license server %s: %w", addr, err)
	}
	if id == 0 {
		id = uint32(os.Getpid())
	}
	ip := ""
	if a, ok := c.LocalAddr().(*net.TCPAddr); ok {
		ip = a.IP.String()
	}
	lc := &LicenseClient{conn: c, ip: ip, id: float64(id), timeout: timeout}
	_ = c.SetDeadline(time.Now().Add(timeout))
	if err := lc.handshake(id); err != nil {
		c.Close()
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	return lc, nil
}

func lsHello(ip string, id uint32) []byte {
	b := make([]byte, lsHelloSize)
	copy(b, "--ADVANCEDPR--")
	b[0x0f] = 0x05
	copy(b[0x73:], "20210324103317")
	copy(b[0x81:], []byte{0, 0, 0, 5, 1})
	if len(ip) > 0x35 {
		ip = ip[:0x35]
	}
	copy(b[0x86:], ip)
	binary.LittleEndian.PutUint32(b[0xbc:], id)
	return b
}

func (c *LicenseClient) handshake(id uint32) error {
	if _, err := c.conn.Write(lsHello(c.ip, id)); err != nil {
		return fmt.Errorf("license server handshake: %w", err)
	}
	resp := make([]byte, lsHelloReply)
	if _, err := io.ReadFull(c.conn, resp); err != nil {
		return fmt.Errorf("license server handshake: %w", err)
	}
	if !bytes.HasPrefix(resp, []byte("--ADVANCEDPR--")) {
		return errors.New("license server handshake: resposta inesperada")
	}
	if _, err := c.call(lsCmdHello, nil, false); err != nil {
		return fmt.Errorf("license server sessão: %w", err)
	}
	return nil
}

// Close encerra a sessão; o License Server libera o que ela segurava.
func (c *LicenseClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.broken = true
	return c.conn.Close()
}

// Broken: a sessão acabou (erro de conexão ou de protocolo, ou Close). O
// License Server soltou as travas dela; não dá para seguir nela.
func (c *LicenseClient) Broken() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.broken
}

// lsEncode monta o corpo de uma chamada (sem o u32 de tamanho externo).
func lsEncode(cmd uint16, args []any, withArgs bool) ([]byte, error) {
	var p bytes.Buffer
	p.Write([]byte{0x21, 0xab, 0, 0, 0, 0, 0, 0, 0, 0})
	_ = binary.Write(&p, binary.LittleEndian, uint16(1))
	_ = binary.Write(&p, binary.LittleEndian, cmd)
	if withArgs {
		_ = binary.Write(&p, binary.LittleEndian, uint32(len(args)))
		for _, a := range args {
			if err := lsPutValue(&p, a); err != nil {
				return nil, err
			}
		}
	}
	b := p.Bytes()
	binary.LittleEndian.PutUint32(b[2:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)-10))
	return b, nil
}

func lsPutValue(p *bytes.Buffer, a any) error {
	switch x := a.(type) {
	case string:
		if strings.IndexByte(x, 0) >= 0 {
			return errors.New("license server: texto com byte zero")
		}
		p.WriteByte('C')
		p.WriteString(x)
		p.WriteByte(0)
	case float64:
		p.WriteByte('N')
		_ = binary.Write(p, binary.LittleEndian, math.Float64bits(x))
	case bool:
		p.WriteByte('L')
		if x {
			p.WriteByte(1)
		} else {
			p.WriteByte(0)
		}
	default:
		return fmt.Errorf("license server: tipo de argumento %T", a)
	}
	return nil
}

func lsGetValue(b []byte) (any, int, error) {
	if len(b) == 0 {
		return nil, 0, errors.New("license server: valor truncado")
	}
	switch b[0] {
	case 'C':
		k := bytes.IndexByte(b[1:], 0)
		if k < 0 {
			return nil, 0, errors.New("license server: texto sem terminador")
		}
		return string(b[1 : 1+k]), k + 2, nil
	case 'N':
		if len(b) < 9 {
			return nil, 0, errors.New("license server: número truncado")
		}
		return math.Float64frombits(binary.LittleEndian.Uint64(b[1:9])), 9, nil
	case 'L':
		if len(b) < 2 {
			return nil, 0, errors.New("license server: lógico truncado")
		}
		return b[1] != 0, 2, nil
	case 'A':
		if len(b) < 5 {
			return nil, 0, errors.New("license server: array truncado")
		}
		n := int(binary.LittleEndian.Uint32(b[1:5]))
		if n > len(b) {
			return nil, 0, errors.New("license server: array inválido")
		}
		out := make([]any, 0, n)
		i := 5
		for j := 0; j < n; j++ {
			v, used, err := lsGetValue(b[i:])
			if err != nil {
				return nil, 0, err
			}
			out = append(out, v)
			i += used
		}
		return out, i, nil
	}
	return nil, 0, fmt.Errorf("license server: tipo de valor %q", b[0])
}

// lsDecodeReply lê os valores de uma resposta c16e.
func lsDecodeReply(body []byte) ([]any, error) {
	if len(body) < 14 || binary.LittleEndian.Uint16(body) != lsMagic {
		return nil, errors.New("license server: mensagem inválida")
	}
	if cmd := binary.LittleEndian.Uint16(body[12:]); cmd != lsCmdReply {
		return nil, fmt.Errorf("license server: resposta com comando %#x", cmd)
	}
	if len(body) == 14 {
		return nil, nil
	}
	n := int(body[14])
	out := make([]any, 0, n)
	i := 15
	for j := 0; j < n; j++ {
		v, used, err := lsGetValue(body[i:])
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		i += used
	}
	return out, nil
}

func (c *LicenseClient) readBody() ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(c.conn, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(hdr[:])
	comp := n&0x80000000 != 0
	n &^= 0x80000000
	if n > lsMaxFrame {
		return nil, errors.New("license server: mensagem grande demais")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(c.conn, b); err != nil {
		return nil, err
	}
	if !comp {
		return b, nil
	}
	if len(b) < 4 {
		return nil, errors.New("license server: mensagem compactada truncada")
	}
	raw := binary.LittleEndian.Uint32(b)
	if raw > lsMaxFrame {
		return nil, errors.New("license server: mensagem grande demais")
	}
	zr, err := zlib.NewReader(bytes.NewReader(b[4:]))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	out := make([]byte, raw)
	if _, err := io.ReadFull(zr, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *LicenseClient) call(cmd uint16, args []any, withArgs bool) ([]any, error) {
	body, err := lsEncode(cmd, args, withArgs)
	if err != nil {
		return nil, err
	}
	frame := make([]byte, 4, 4+len(body))
	binary.LittleEndian.PutUint32(frame, uint32(len(body)))
	frame = append(frame, body...)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken {
		return nil, errors.New("license server: sessão encerrada")
	}
	lim := c.timeout
	if lim <= 0 {
		lim = 10 * time.Second
	}
	_ = c.conn.SetDeadline(time.Now().Add(lim))
	defer c.conn.SetDeadline(time.Time{})
	// qualquer falha daqui em diante deixa o fluxo sem sincronia: a sessão
	// acaba (fecha a conexão; o servidor solta as travas dela)
	quebra := func(err error) error {
		c.broken = true
		c.conn.Close()
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return fmt.Errorf("license server: sem resposta em %v", lim)
		}
		return fmt.Errorf("license server: %w", err)
	}
	if _, err := c.conn.Write(frame); err != nil {
		return nil, quebra(err)
	}
	resp, err := c.readBody()
	if err != nil {
		return nil, quebra(err)
	}
	if !withArgs {
		return nil, nil // abertura de sessão: o servidor ecoa o comando
	}
	v, err := lsDecodeReply(resp)
	if err != nil {
		c.broken = true
		c.conn.Close()
	}
	return v, err
}

func (c *LicenseClient) owner(args ...any) []any {
	return append(args, c.ip, 0.0, c.id)
}

func lsNum(v []any) (float64, error) {
	if len(v) == 1 {
		if n, ok := v[0].(float64); ok {
			return n, nil
		}
	}
	return 0, fmt.Errorf("license server: resposta inesperada %v", v)
}

// LockName trava o nome (já montado como o LockByName monta). false: outro
// cliente segura. A mesma sessão pode travar de novo (devolve true).
func (c *LicenseClient) LockName(nome string) (bool, error) {
	v, err := c.call(lsCmdLockName, c.owner(nome), true)
	if err != nil {
		return false, err
	}
	n, err := lsNum(v)
	return n == 1, err
}

// UnlockName solta o nome; false quando a sessão não o segurava.
func (c *LicenseClient) UnlockName(nome string) (bool, error) {
	v, err := c.call(lsCmdUnlock, c.owner(nome), true)
	if err != nil {
		return false, err
	}
	n, err := lsNum(v)
	return n == 1, err
}

// GetNum reserva o próximo número da chave. ok=false: a chave não existe
// (quem chama cria com CreateNum).
func (c *LicenseClient) GetNum(chave string) (num string, ok bool, err error) {
	v, err := c.call(lsCmdGetNum, c.owner(chave), true)
	if err != nil {
		return "", false, err
	}
	if len(v) == 1 {
		switch x := v[0].(type) {
		case string:
			return x, true, nil
		case bool:
			return "", false, nil
		}
	}
	return "", false, fmt.Errorf("license server: resposta inesperada %v", v)
}

// CreateNum cria a chave com o próximo número a entregar. Devolve o código
// do servidor: 0 criada, -12 já existia.
func (c *LicenseClient) CreateNum(chave, valor string) (int, error) {
	v, err := c.call(lsCmdCreateNum, []any{chave, valor}, true)
	if err != nil {
		return 0, err
	}
	n, err := lsNum(v)
	return int(n), err
}

// ConfirmNum confirma o número reservado (não volta mais).
func (c *LicenseClient) ConfirmNum(chave, num string) (int, error) {
	v, err := c.call(lsCmdConfirm, c.owner(chave, num), true)
	if err != nil {
		return 0, err
	}
	n, err := lsNum(v)
	return int(n), err
}

// RollBackNum devolve o número reservado; o próximo GetNum o entrega de novo.
func (c *LicenseClient) RollBackNum(chave, num string) (int, error) {
	v, err := c.call(lsCmdRollBack, c.owner(chave, num), true)
	if err != nil {
		return 0, err
	}
	n, err := lsNum(v)
	return int(n), err
}
