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

package webapp

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/advpl/compiler/pkg/webapp/frontend"
)

// fakeClient faz o papel do front-end: os mesmos POSTs, na mesma ordem.
type fakeClient struct {
	t    *testing.T
	base string
	sess string
	ws   *Server
}

func (c *fakeClient) post(op string, body any) map[string]json.RawMessage {
	c.t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(c.base+"/site-uuid/"+op, "application/x-www-form-urlencoded", strings.NewReader(string(b)))
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		c.t.Fatalf("%s: %s", op, raw)
	}
	return out
}

func (c *fakeClient) send(promise string, msg string) {
	c.post("request", map[string]any{"action": "execute", "event": "send", "thread": mainThread,
		"session": c.sess, "promise": promise, "message": json.RawMessage(msg)})
}

// poll devolve as mensagens decodificadas e a promise resolvida, se houver.
func (c *fakeClient) poll() ([]Packet, string) {
	out := c.post("response", map[string]any{"action": "polling", "session": c.sess})
	var msgs []Packet
	if m, ok := out["message"]; ok {
		if err := json.Unmarshal(m, &msgs); err != nil {
			c.t.Fatalf("message: %v: %s", err, m)
		}
	}
	var res struct{ Promise string }
	json.Unmarshal(out["result"], &res)
	return msgs, res.Promise
}

func TestSessaoYesNoEInput(t *testing.T) {
	fe := &frontend.Frontend{FS: fstest.MapFS{"index.html": {Data: []byte(`<script data-parameters='<%=getJSONParameters()%>'>`)}}}
	got := make(chan string, 2)
	ws := NewServer(fe, "U_TESTE", func(ui *Provider) error {
		if ui.MsgYesNo("Continuar?", "Pergunta") {
			got <- "sim"
		} else {
			got <- "nao"
		}
		got <- ui.InputText("Nome:", "padrão", false)
		return nil
	})
	srv := httptest.NewServer(ws)
	defer srv.Close()
	c := &fakeClient{t: t, base: srv.URL, ws: ws}

	// index com parâmetros injetados (escapados para atributo HTML)
	resp, _ := http.Get(srv.URL + "/")
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(page), `&#34;hideParamsForm&#34;:true`) {
		t.Fatalf("index sem parâmetros: %s", page)
	}

	start := c.post("start", map[string]any{"action": "start", "sessions": []string{}})
	json.Unmarshal(start["session"], &c.sess)
	if c.sess == "" || string(start["status"]) != `{"code":91,"description":"X-Polio"}` {
		t.Fatalf("start: %v", start)
	}

	c.send("p1", `{"comp":1,"type":41517,"prog":"U_TESTE","env":"XPOLIO","params":[]}`)
	msgs, prom := c.poll()
	for prom == "" || len(msgs) == 0 { // a resposta da promise e a tela podem vir em polls separados
		var m []Packet
		m, p := c.poll()
		msgs = append(msgs, m...)
		if p != "" {
			prom = p
		}
	}
	if prom != "p1" {
		t.Fatalf("promise = %q", prom)
	}
	dlg, botoes := dialogo(t, msgs)
	if len(botoes) != 2 {
		t.Fatalf("MsgYesNo com %d botões", len(botoes))
	}
	c.send("p2", `{"comp":`+itoa(botoes[0])+`,"type":32801}`) // clica "Sim"

	// O servidor fecha (MS_FORMEND) e só segue depois que o cliente confirma:
	// a tela seguinte não pode chegar antes do respond MS_FORMACTIVATE.
	fecha(t, c, dlg)
	if v := <-got; v != "sim" {
		t.Fatalf("MsgYesNo = %s", v)
	}

	// InputText: digita no GET (MS_UPDATEGETSERVERVALUE) e clica OK
	msgs = esperaTela(c)
	dlg, botoes = dialogo(t, msgs)
	get := uint32(0)
	for _, p := range msgs {
		if m, ok := p.Msg.(*MsgCREATEGET); ok {
			get = uint32(m.ID)
		}
	}
	c.send("", `{"comp":`+itoa(get)+`,"type":520,"value":{"type":"C","value":"Fulano"}}`)
	c.send("p3", `{"comp":`+itoa(botoes[0])+`,"type":32801}`)
	fecha(t, c, dlg)
	select {
	case v := <-got:
		if v != "Fulano" {
			t.Fatalf("InputText = %q", v)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("InputText não voltou")
	}

	// sessão desconhecida → 90
	c2 := &fakeClient{t: t, base: srv.URL, sess: "nada"}
	if st := c2.post("response", map[string]any{"action": "polling", "session": "nada"}); string(st["status"]) != `{"code":90}` {
		t.Fatalf("sessão inválida: %s", st["status"])
	}
}

// fecha espera o MS_FORMEND do diálogo, confere que nenhuma tela nova veio
// junto e responde como o front-end real (respond MS_FORMACTIVATE).
func fecha(t *testing.T, c *fakeClient, dlg uint32) {
	t.Helper()
	for {
		msgs, _ := c.poll()
		if temMsg(msgs, dlg, MS_FORMEND) {
			for _, p := range msgs {
				if _, ok := p.Msg.(*MsgCREATEDIALOG); ok {
					t.Fatal("tela nova antes da confirmação de fechamento")
				}
			}
			break
		}
	}
	time.Sleep(50 * time.Millisecond) // dá tempo de um programa (errado) mandar a próxima tela
	s := c.ws.session(c.sess)
	s.mu.Lock()
	pend := len(s.out)
	s.mu.Unlock()
	if pend > 0 {
		t.Fatalf("%d mensagens enfileiradas antes da confirmação de fechamento", pend)
	}
	c.post("request", map[string]any{"action": "execute", "event": "respond", "thread": mainThread,
		"session": c.sess, "message": json.RawMessage(`{"comp":` + itoa(dlg) + `,"type":32866}`)})
}

func esperaTela(c *fakeClient) []Packet {
	for {
		msgs, _ := c.poll()
		for _, p := range msgs {
			if _, ok := p.Msg.(*MsgFORMACTIVATE); ok {
				return msgs
			}
		}
	}
}

// dialogo confere a sequência mínima validada no front-end real e devolve o
// id do diálogo e os ids dos botões.
func dialogo(t *testing.T, msgs []Packet) (uint32, []uint32) {
	t.Helper()
	var dlg uint32
	var botoes []uint32
	for _, p := range msgs {
		switch m := p.Msg.(type) {
		case *MsgCREATEDIALOG:
			dlg = uint32(m.ID)
		case *MsgCREATEPUSHBUTTON:
			botoes = append(botoes, uint32(m.ID))
		}
	}
	for _, want := range []MsgType{MS_SETSTYLE, MS_SETTEXT, MS_SHOWWINDOW, MS_FORMACTIVATE} {
		if !temMsg(msgs, dlg, want) {
			t.Fatalf("diálogo %d sem %v", dlg, want)
		}
	}
	for _, b := range botoes {
		if !temMsg(msgs, b, MS_HASSRVCLICK) || !temMsg(msgs, b, MS_SETPARENTWINDOW) {
			t.Fatalf("botão %d sem HASSRVCLICK/SETPARENTWINDOW", b)
		}
	}
	return dlg, botoes
}

func temMsg(msgs []Packet, comp uint32, t MsgType) bool {
	for _, p := range msgs {
		if p.Comp == comp && p.Msg.MsgType() == t {
			return true
		}
	}
	return false
}

func itoa(n uint32) string { b, _ := json.Marshal(n); return string(b) }
