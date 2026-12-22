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
	"fmt"
	"log"
	"regexp"
	"runtime"
	"time"
)

// Provider implementa vm.UIProvider e vm.DialogUI sobre uma sessão do
// front-end WebApp: cada pedido de UI vira um TDialog real, modal.
type Provider struct{ s *session }

// Estilo do diálogo: WS_CAPTION | WS_SYSMENU | DS_MODALFRAME (título e "×").
const dialogStyle = 12582912 | 524288 | 128

// SW_SHOW do MS_SHOWWINDOW.
const swShow = 5

// endTimeout limita a espera pela confirmação de fechamento do cliente.
const endTimeout = 10 * time.Second

type ctlKind int

const (
	kSay ctlKind = iota
	kGet
	kButton
)

type control struct {
	kind       ctlKind
	text       string // say/button
	name       string // get: variável
	value      string // get: valor inicial
	password   bool
	x, y, w, h float64
}

// formResult: button = índice do botão clicado (na ordem dos botões), -1 se
// o usuário fechou no "×"; values = último valor de cada GET, por nome.
type formResult struct {
	button int
	values map[string]string
}

// form desenha o diálogo, espera um clique ou o fechamento e o destrói.
func (p *Provider) form(title string, ctls []control) formResult {
	s := p.s
	dlg := s.newID()
	w, h := 300.0, 120.0
	for _, c := range ctls {
		w = max(w, c.x+c.w+20)
		h = max(h, c.y+c.h+50) // + barra de título
	}
	ps := []Packet{
		{1, &MsgCREATEDIALOG{ID: int64(dlg)}},
		{dlg, &MsgSETSTYLE{NStyle: dialogStyle}}, // cria o widget: antes do texto
		{dlg, &MsgSETBOUNDS{LRealCoord: true, NWidth: w, NHeight: h}},
		{dlg, &MsgSETTEXT{CText: title}},
	}
	ids := make([]uint32, len(ctls))
	gets := map[uint32]string{}
	buttons := map[uint32]int{}
	for i, c := range ctls {
		id := s.newID()
		ids[i] = id
		var create Msg
		switch c.kind {
		case kSay:
			create = &MsgCREATESAY{ID: int64(id), OwnerID: int64(dlg)}
		case kGet:
			create = &MsgCREATEGET{ID: int64(id), OwnerID: int64(dlg)}
			gets[id] = c.name
		default:
			create = &MsgCREATEPUSHBUTTON{ID: int64(id), OwnerID: int64(dlg)} // TButton com legenda
			buttons[id] = len(buttons)
		}
		ps = append(ps, Packet{1, create},
			Packet{id, &MsgSETPARENTWINDOW{Handle: int64(dlg)}},
			Packet{id, &MsgSETBOUNDS{LRealCoord: true, NLeft: c.x, NTop: c.y, NWidth: c.w, NHeight: c.h}})
		switch c.kind {
		case kGet:
			if c.password {
				ps = append(ps, Packet{id, &MsgSETPASSWORD{Lpassword: true}})
			}
			ps = append(ps, Packet{id, &MsgUPDATECLIENTVALUE{Value: Value{Type: "C", Value: c.value}}})
		case kButton:
			ps = append(ps, Packet{id, &MsgSETTEXT{CText: c.text}},
				Packet{id, &MsgHASSRVCLICK{Lclick: true}}) // sem isto o botão não emite MS_CLICK
		default:
			ps = append(ps, Packet{id, &MsgSETTEXT{CText: c.text}})
		}
		ps = append(ps, Packet{id, &MsgSHOW{}})
	}
	ps = append(ps, Packet{dlg, &MsgSHOWWINDOW{NShow: swShow}}, Packet{dlg, &MsgFORMACTIVATE{}})
	s.send(ps...)

	res := formResult{button: -1, values: map[string]string{}}
	for _, c := range ctls {
		if c.kind == kGet {
			res.values[c.name] = c.value
		}
	}
	for {
		var pk Packet
		select {
		case pk = <-s.in:
		case <-s.quit:
			// aba fechada com diálogo aberto: encerra a goroutine do programa
			// (os defers da VM rodam), como no modo PO-UI.
			runtime.Goexit()
		}
		switch m := pk.Msg.(type) {
		case *MsgUPDATEGETSERVERVALUE: // o GET manda o valor ao perder o foco
			if name, ok := gets[pk.Comp]; ok {
				res.values[name] = valueString(m.Value.Value)
			}
		case *MsgCLICK:
			if b, ok := buttons[pk.Comp]; ok {
				res.button = b
				p.end(dlg)
				return res
			}
		case *MsgSYSCLOSE:
			if pk.Comp == dlg {
				p.end(dlg)
				return res
			}
		}
	}
}

// end fecha o diálogo e espera o cliente confirmar (respond MS_FORMACTIVATE).
// Sem esperar, a próxima tela é criada antes do finalize assíncrono do
// cliente, cujo popWindow desempilha a janela NOVA — e ela para de receber
// cliques.
func (p *Provider) end(dlg uint32) {
	s := p.s
	s.send(Packet{dlg, &MsgFORMEND{}})
	timeout := time.After(endTimeout)
	for {
		select {
		case pk := <-s.in:
			if _, ok := pk.Msg.(*MsgFORMACTIVATE); ok && pk.Comp == dlg {
				return
			}
		case <-timeout:
			log.Printf("webapp: diálogo %d sem confirmação de fechamento em %v", dlg, endTimeout)
			return
		case <-s.quit:
			runtime.Goexit()
		}
	}
}

func valueString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// Medidas aproximadas da fonte padrão do front-end (Arial 11px).
const (
	charW   = 7.0
	sayH    = 17.0
	getH    = 22.0
	buttonH = 26.0
	margin  = 20.0
)

func textW(s string) float64 { return float64(len([]rune(s)))*charW + 8 }

var reLines = regexp.MustCompile(`\r?\n|(?i)<br\s*/?>`)

// message monta texto + botões alinhados à direita no rodapé.
func message(text string, labels ...string) []control {
	var ctls []control
	y := margin
	for _, line := range reLines.Split(text, -1) {
		ctls = append(ctls, control{kind: kSay, text: line, x: margin, y: y, w: textW(line), h: sayH})
		y += sayH + 2
	}
	return append(ctls, footer(ctls, y+10, labels...)...)
}

func footer(above []control, y float64, labels ...string) []control {
	right := 280.0
	for _, c := range above {
		right = max(right, c.x+c.w)
	}
	var bs []control
	x := right
	for i := len(labels) - 1; i >= 0; i-- {
		w := max(textW(labels[i])+20, 80)
		x -= w
		bs = append([]control{{kind: kButton, text: labels[i], x: x, y: y, w: w, h: buttonH}}, bs...)
		x -= 8
	}
	return bs
}

func (p *Provider) MsgInfo(msg, title string)  { p.form(title, message(msg, "OK")) }
func (p *Provider) MsgStop(msg, title string)  { p.form(title, message(msg, "OK")) }
func (p *Provider) MsgAlert(msg, title string) { p.form(title, message(msg, "OK")) }

func (p *Provider) MsgYesNo(msg, title string) bool {
	return p.form(title, message(msg, "Sim", "Não")).button == 0
}

// Menu: um botão por opção, empilhados; 1-based, 0 se fechou.
func (p *Provider) Menu(items []string, title string) int {
	w := 200.0
	for _, it := range items {
		w = max(w, textW(it)+40)
	}
	ctls := make([]control, len(items))
	for i, it := range items {
		ctls[i] = control{kind: kButton, text: it, x: margin, y: margin + float64(i)*(buttonH+6), w: w, h: buttonH}
	}
	return p.form(title, ctls).button + 1
}

func (p *Provider) InputText(prompt, def string, bIsPassword bool) string {
	ctls := []control{
		{kind: kSay, text: prompt, x: margin, y: margin, w: textW(prompt), h: sayH},
		{kind: kGet, name: "v", value: def, password: bIsPassword, x: margin, y: margin + sayH + 4, w: 260, h: getH},
	}
	res := p.form("", append(ctls, footer(ctls, margin+sayH+getH+18, "OK", "Cancelar")...))
	if res.button != 0 {
		return def
	}
	return res.values["v"]
}

// dialogSpec/dialogAction espelham o contrato JSON de vm.DialogUI
// (pkg/vm/dialog.go): spec in, ação out.
type dlgSpecCtl struct {
	Kind  string  `json:"kind"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Name  string  `json:"name"`
	Text  string  `json:"text"`
	Value string  `json:"value"`
	Width float64 `json:"width"`
	Index int     `json:"index"`
}

type dlgSpec struct {
	Title   string          `json:"title"`
	Rows    [][]*dlgSpecCtl `json:"rows"`
	Buttons []*dlgSpecCtl   `json:"buttons"`
}

type dlgAction struct {
	Action string            `json:"action"`
	Index  int               `json:"index"`
	Data   map[string]string `json:"data"`
}

// Dialog implementa vm.DialogUI: o MSDIALOG vai com as coordenadas do
// próprio fonte (@ linha,coluna em pixels), sem a grade do modo PO-UI.
// ponytail: coordenadas sem PIXEL (linha/coluna de texto) não são
// convertidas — converter quando um fonte real precisar.
func (p *Provider) Dialog(spec []byte) []byte {
	var sp dlgSpec
	if err := json.Unmarshal(spec, &sp); err != nil {
		return nil // runDialog trata como fechado
	}
	var ctls []control
	for _, row := range sp.Rows {
		for _, c := range row {
			switch c.Kind {
			case "say":
				ctls = append(ctls, control{kind: kSay, text: c.Text, x: c.X, y: c.Y, w: textW(c.Text), h: sayH})
			case "get":
				w := c.Width
				if w <= 0 {
					w = 120
				}
				ctls = append(ctls, control{kind: kGet, name: c.Name, value: c.Value, x: c.X, y: c.Y, w: w, h: getH})
			}
		}
	}
	idx := map[int]int{} // posição do botão no formulário → Index do spec
	for _, b := range sp.Buttons {
		idx[len(idx)] = b.Index
		ctls = append(ctls, control{kind: kButton, text: b.Text, x: b.X, y: b.Y, w: max(textW(b.Text)+20, 80), h: buttonH})
	}
	res := p.form(sp.Title, ctls)
	act := dlgAction{Action: "close", Data: res.values}
	if res.button >= 0 {
		act.Action, act.Index = "button", idx[res.button]
	}
	out, _ := json.Marshal(act)
	return out
}
