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

// Package webapp faz o X-Polio falar o protocolo JSON do front-end do
// SmartClient WebApp (TOTVS) — o front-end oficial desenha as telas e o
// X-Polio faz o papel do AppServer. Transporte: AJAX long-polling
// (/<site>/start|request|response|stop), o modo "websocket:false" do front-end.
package webapp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/advpl/compiler/pkg/webapp/frontend"
)

// trace (ADVPP_WEBAPP_TRACE=1) registra todo o tráfego com o front-end.
var trace = os.Getenv("ADVPP_WEBAPP_TRACE") != ""

// RunFunc executa o programa de uma sessão (uma aba do browser).
type RunFunc func(ui *Provider) error

const (
	maxSessions = 32
	maxBody     = 1 << 20
	pollWait    = 20 * time.Second
	environment = "XPOLIO"
	mainThread  = "MAIN_THREAD"
	firstCompID = 100 // ids 1.. são de sistema
)

// Server é o http.Handler do modo WebApp.
type Server struct {
	fe      *frontend.Frontend
	program string
	run     RunFunc

	mu       sync.Mutex
	sessions map[string]*session
}

// NewServer cria o servidor; program é o nome mostrado como programa inicial.
func NewServer(fe *frontend.Frontend, program string, run RunFunc) *Server {
	return &Server{fe: fe, program: program, run: run, sessions: map[string]*session{}}
}

func (srv *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case p == "/" || p == "/index.html":
		srv.index(w)
	case p == "/settings.json":
		writeJSON(w, srv.settings())
	case r.Method == http.MethodPost && strings.Count(p, "/") == 2:
		// /<site>/<operação>: o site é um uuid gerado pelo front-end
		srv.protocol(p[strings.LastIndexByte(p, '/')+1:], w, r)
	default:
		http.FileServerFS(srv.fe.FS).ServeHTTP(w, r)
	}
}

// settings é o que o webapp.so geraria a partir do appserver.ini: com
// hideParamsForm o front-end conecta direto, sem o formulário de parâmetros.
func (srv *Server) settings() map[string]any {
	return map[string]any{
		"programs":       []string{srv.program},
		"environments":   []string{environment},
		"communication":  []map[string]string{{"name": environment}},
		"websocket":      false,
		"hideParamsForm": true,
		"obfuscateJSON":  false,
	}
}

func (srv *Server) index(w http.ResponseWriter) {
	b, err := srv.fe.ReadFile("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	params, _ := json.Marshal(srv.settings())
	page := strings.ReplaceAll(string(b), "<%=getJSONParameters()%>", html.EscapeString(string(params)))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, page)
}

// envelope é o corpo de todo POST do front-end.
type envelope struct {
	Action  string          `json:"action"`
	Event   string          `json:"event"`
	Session string          `json:"session"`
	Thread  string          `json:"thread"`
	Promise string          `json:"promise"`
	Message json.RawMessage `json:"message"`
}

type status struct {
	Code        int    `json:"code"`
	Description string `json:"description,omitempty"`
}

// Códigos de status do protocolo (vistos no front-end).
const (
	stOK      = 200
	stStarted = 91
	stNoData  = 94
	stInvalid = 90
	stTooMany = 503
)

func (srv *Server) protocol(op string, w http.ResponseWriter, r *http.Request) {
	var env envelope
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil && len(body) > 0 {
		err = json.Unmarshal(body, &env)
	}
	if err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}
	if op == "start" {
		s := srv.newSession()
		if s == nil {
			writeJSON(w, map[string]any{"status": status{Code: stTooMany, Description: "sessões demais"}})
			return
		}
		writeJSON(w, map[string]any{"status": status{Code: stStarted, Description: "X-Polio"}, "session": s.id})
		return
	}
	s := srv.session(env.Session)
	if s == nil {
		writeJSON(w, map[string]any{"status": status{Code: stInvalid}})
		return
	}
	switch op {
	case "response":
		msgs, res := s.poll(r, pollWait)
		if msgs == nil && res == nil {
			writeJSON(w, map[string]any{"status": status{Code: stNoData}})
			return
		}
		if msgs == nil {
			msgs = []Packet{} // o front-end itera message: nunca null
		}
		out := map[string]any{"status": status{Code: stOK}, "thread": mainThread, "message": msgs}
		if res != nil {
			out["result"] = res
		}
		if trace {
			b, _ := json.Marshal(out)
			log.Printf("webapp -> %s", b)
		}
		writeJSON(w, out)
	case "request":
		srv.request(s, env)
		writeJSON(w, map[string]any{"status": status{Code: stOK}})
	case "stop":
		srv.drop(s)
		writeJSON(w, map[string]any{"status": status{Code: stOK}})
	default: // ping e afins
		writeJSON(w, map[string]any{"status": status{Code: stOK}})
	}
}

func (srv *Server) request(s *session, env envelope) {
	if trace {
		log.Printf("webapp <- %s %s promise=%q %s", env.Event, env.Action, env.Promise, env.Message)
	}
	var typ MsgType
	if (env.Event == "send" || env.Event == "respond") && len(env.Message) > 0 && string(env.Message) != "null" {
		var p Packet
		if err := json.Unmarshal(env.Message, &p); err != nil {
			// a promise é resolvida mesmo assim: senão o front-end trava esperando
			log.Printf("webapp: mensagem do front-end recusada: %v", err)
		} else {
			typ = p.Msg.MsgType()
			srv.deliver(s, p)
		}
	}
	if env.Promise != "" {
		s.resolve(result{Promise: env.Promise, Data: map[string]any{"type": typ}})
	}
}

// deliver: MS_REMOTESTARTED2 dispara o programa; o resto vai para a VM.
func (srv *Server) deliver(s *session, p Packet) {
	if _, ok := p.Msg.(*MsgREMOTESTARTED2); ok {
		s.mu.Lock()
		start := !s.started
		s.started = true
		s.mu.Unlock()
		if start {
			go srv.runSession(s)
		}
		return
	}
	select {
	case s.in <- p:
	default:
		log.Printf("webapp: fila de entrada cheia, descartado %v", p.Msg.MsgType())
	}
}

func (srv *Server) runSession(s *session) {
	defer srv.drop(s)
	if err := srv.run(&Provider{s: s}); err != nil {
		log.Printf("webapp: programa terminou com erro: %v", err)
	}
}

func (srv *Server) newSession() *session {
	b := make([]byte, 16)
	rand.Read(b)
	s := &session{
		id: hex.EncodeToString(b), in: make(chan Packet, 256),
		wake: make(chan struct{}, 1), quit: make(chan struct{}), nextID: firstCompID,
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.sessions) >= maxSessions {
		return nil
	}
	srv.sessions[s.id] = s
	return s
}

func (srv *Server) session(id string) *session {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	return srv.sessions[id]
}

// ponytail: sessão só sai do mapa pelo /stop (beacon de unload) ou fim do
// programa — aba morta sem beacon fica até o limite; expirar por polling
// parado se isso aparecer na prática.
func (srv *Server) drop(s *session) {
	srv.mu.Lock()
	delete(srv.sessions, s.id)
	srv.mu.Unlock()
	s.quitOnce.Do(func() { close(s.quit) })
}

type result struct {
	Promise string         `json:"promise"`
	Data    map[string]any `json:"data"`
}

type session struct {
	id   string
	in   chan Packet   // front-end → programa
	wake chan struct{} // acorda o long-poll
	quit chan struct{}

	quitOnce sync.Once
	mu       sync.Mutex
	started  bool
	out      []Packet // programa → front-end, entregues no próximo polling
	results  []result
	nextID   uint32
}

func (s *session) newID() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	return s.nextID
}

func (s *session) send(ps ...Packet) {
	s.mu.Lock()
	s.out = append(s.out, ps...)
	s.mu.Unlock()
	s.signal()
}

func (s *session) resolve(r result) {
	s.mu.Lock()
	s.results = append(s.results, r)
	s.mu.Unlock()
	s.signal()
}

func (s *session) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// poll espera até ter mensagens ou uma promise a resolver (uma por resposta:
// o envelope só tem um "result").
func (s *session) poll(r *http.Request, wait time.Duration) ([]Packet, *result) {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		s.mu.Lock()
		if len(s.out) > 0 || len(s.results) > 0 {
			msgs := s.out
			s.out = nil
			var res *result
			if len(s.results) > 0 {
				res = &s.results[0]
				s.results = s.results[1:]
			}
			s.mu.Unlock()
			return msgs, res
		}
		s.mu.Unlock()
		select {
		case <-s.wake:
		case <-timer.C:
			return nil, nil
		case <-r.Context().Done():
			return nil, nil
		case <-s.quit:
			return nil, nil
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("webapp: resposta: %v", err)
	}
}
