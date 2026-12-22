package db

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
)

// FakeLicenseServer imita o License Server só nos comandos de trava nomeada
// e numeração (mesma semântica medida no servidor real), para testes sem o
// Docker. Escuta em 127.0.0.1; Addr() dá o endereço.
type FakeLicenseServer struct {
	ln    net.Listener
	mu    sync.Mutex
	locks map[string]net.Conn
	nums  map[string]*fakeNum
	conns map[net.Conn]bool
	drop  map[uint16]bool // comando que derruba a conexão depois de executado, sem responder
	count map[uint16]int  // comandos executados
}

type fakeNum struct {
	next string
	free []string // devolvidos por RollBack, entregues antes do next
}

func NewFakeLicenseServer() (*FakeLicenseServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &FakeLicenseServer{ln: ln, locks: map[string]net.Conn{}, nums: map[string]*fakeNum{},
		conns: map[net.Conn]bool{}, drop: map[uint16]bool{}, count: map[uint16]int{}}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s, nil
}

func (s *FakeLicenseServer) Addr() string { return s.ln.Addr().String() }
func (s *FakeLicenseServer) Close() error { return s.ln.Close() }

// DropAll derruba todas as sessões abertas (o servidor solta as travas delas).
func (s *FakeLicenseServer) DropAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
}

// DropOn: a próxima chamada do comando cmd é executada e a conexão cai sem
// resposta (como um timeout depois de o servidor ter feito a operação).
func (s *FakeLicenseServer) DropOn(cmd uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop[cmd] = true
}

// Count: quantas vezes o comando cmd foi executado.
func (s *FakeLicenseServer) Count(cmd uint16) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.count[cmd]
}

func (s *FakeLicenseServer) serve(c net.Conn) {
	s.mu.Lock()
	s.conns[c] = true
	s.mu.Unlock()
	defer func() {
		c.Close()
		s.mu.Lock()
		delete(s.conns, c)
		for k, d := range s.locks {
			if d == c {
				delete(s.locks, k)
			}
		}
		s.mu.Unlock()
	}()
	hello := make([]byte, lsHelloSize)
	if _, err := io.ReadFull(c, hello); err != nil {
		return
	}
	resp := make([]byte, lsHelloReply)
	copy(resp, "--ADVANCEDPR--\x00\x00\x05")
	if _, err := c.Write(resp); err != nil {
		return
	}
	lc := &LicenseClient{conn: c}
	for {
		body, err := lc.readBody()
		if err != nil || len(body) < 14 {
			return
		}
		cmd := binary.LittleEndian.Uint16(body[12:])
		var out []byte
		if len(body) == 14 {
			out = body // abertura de sessão: eco
		} else {
			args, err := lsFakeArgs(body[14:])
			if err != nil {
				return
			}
			out = lsFakeReply(s.handle(c, cmd, args))
			s.mu.Lock()
			cai := s.drop[cmd]
			delete(s.drop, cmd)
			s.mu.Unlock()
			if cai {
				return
			}
		}
		frame := binary.LittleEndian.AppendUint32(nil, uint32(len(out)))
		if _, err := c.Write(append(frame, out...)); err != nil {
			return
		}
	}
}

func lsFakeArgs(b []byte) ([]any, error) {
	if len(b) < 4 {
		return nil, fmt.Errorf("argc")
	}
	n := int(binary.LittleEndian.Uint32(b))
	var out []any
	i := 4
	for j := 0; j < n; j++ {
		v, used, err := lsGetValue(b[i:])
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		i += used
	}
	return out, nil
}

func lsFakeReply(v any) []byte {
	b := []byte{0x21, 0xab, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0x6e, 0xc1, 1}
	var p bytes.Buffer
	_ = lsPutValue(&p, v)
	b = append(b, p.Bytes()...)
	binary.LittleEndian.PutUint32(b[2:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)-10))
	return b
}

func (s *FakeLicenseServer) handle(c net.Conn, cmd uint16, a []any) any {
	str := func(i int) string { x, _ := a[i].(string); return x }
	s.mu.Lock()
	defer s.mu.Unlock()
	s.count[cmd]++
	switch cmd {
	case lsCmdLockName:
		if d, ok := s.locks[str(0)]; ok && d != c {
			return 0.0
		}
		s.locks[str(0)] = c
		return 1.0
	case lsCmdUnlock:
		if s.locks[str(0)] != c {
			return 0.0
		}
		delete(s.locks, str(0))
		return 1.0
	case lsCmdGetNum:
		n := s.nums[str(0)]
		if n == nil {
			return false
		}
		if k := len(n.free); k > 0 {
			r := n.free[k-1]
			n.free = n.free[:k-1]
			return r
		}
		r := n.next
		n.next = fakeSoma1(r)
		return r
	case lsCmdCreateNum:
		if s.nums[str(0)] != nil {
			return -12.0
		}
		s.nums[str(0)] = &fakeNum{next: str(1)}
		return 0.0
	case lsCmdRollBack:
		if n := s.nums[str(0)]; n != nil {
			n.free = append(n.free, str(1))
		}
		return 0.0
	case lsCmdConfirm:
		return 0.0
	}
	return -1.0
}

// ponytail: só sufixo numérico, como os testes usam.
func fakeSoma1(s string) string {
	n, err := strconv.Atoi(s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%0*d", len(s), n+1)
}

// Comandos para DropOn/Count nos testes de outros pacotes.
const (
	FakeCmdLockName = lsCmdLockName
	FakeCmdUnlock   = lsCmdUnlock
	FakeCmdGetNum   = lsCmdGetNum
)
