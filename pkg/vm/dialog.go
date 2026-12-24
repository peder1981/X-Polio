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
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// DialogUI é a extensão opcional de UIProvider para renderizar um MSDIALOG
// legado (fase 4 do renderer web). Recebe o spec em JSON, bloqueia até o
// usuário agir e devolve a ação (também JSON).
type DialogUI interface {
	Dialog(spec []byte) []byte
}

// dlgControl é um controle declarado via `@ x,y SAY/GET/BUTTON` — a posição
// original vira heurística de grade (ordenação por linha y, depois coluna x).
type dlgControl struct {
	Kind    string   `json:"kind"` // say | get | button | combo | radio | check | memo
	X       float64  `json:"x"`
	Y       float64  `json:"y"`
	Name    string   `json:"name,omitempty"`    // variável do GET
	Text    string   `json:"text,omitempty"`    // texto do SAY / rótulo do BUTTON
	Value   string   `json:"value,omitempty"`   // valor atual do GET
	Picture string   `json:"picture,omitempty"` // PICTURE do GET
	Width   float64  `json:"width,omitempty"`   // SIZE <w> do GET, em unidades PIXEL
	Index   int      `json:"index"`             // índice do BUTTON
	Options []string `json:"options,omitempty"` // combo/radio: Value é o índice 1-based da opção
	// grid (MsSelect, MBrowse, FWMarkBrowse...): colunas, linhas (com
	// "recno", "__mark" e "__cor") e se as linhas têm marca. A resposta
	// devolve em Data[Name] os recnos marcados (ou o escolhido), por vírgula.
	Columns []browseColumn   `json:"columns,omitempty"`
	Items   []map[string]any `json:"items,omitempty"`
	Mark    bool             `json:"mark,omitempty"`
	// grade editável (MsGetDados/MsGetDB/Modelo2/Modelo3): a UI deixa editar
	// as células de EditCols, marcar/desmarcar a exclusão (__del) e incluir/
	// excluir linhas; devolve em Data[Name] o JSON de l6EditResp.
	Edit     bool     `json:"edit,omitempty"`
	EditCols []string `json:"editCols,omitempty"`
	CanAdd   bool     `json:"canAdd,omitempty"`
	CanDel   bool     `json:"canDel,omitempty"`
	Max      int      `json:"max,omitempty"`

	valType string        // C | N | L — tipo original do GET para converter de volta
	action  advplrt.Value // codeblock do ACTION (button)
	frame   *CallFrame    // frame dono da variável do GET (writeback)
	grid    *gridState    // grade do browse (Kind "grid")
	edit    *l6EditGrid   // estado da grade editável (Kind "grid", Edit)
	// set grava o valor digitado no alvo do GET, qualquer que seja: Local,
	// Private/Public, M->CAMPO, campo de alias, elemento de array.
	set    func(advplrt.Value) error
	cancel bool // botão que descarta o que foi digitado (nada é gravado)
}

// webDialog é o estado Go de um MSDIALOG (campo Native do objeto).
type webDialog struct {
	title    string
	controls []*dlgControl
	onInit   advplrt.Value
	aviso    string                 // mensagem de validação mostrada ao reabrir a tela
	soBotao  bool                   // só um botão que confirma grava de volta (Esc/Cancelar descartam)
	timers   []*advplrt.ObjectValue // TTimer com OWND neste diálogo
	encerrou bool                   // oDlg:End() rodou num bloco (TTimer)
}

// dlgTimer: TTimer ativo no spec; a UI devolve {"action":"timer","index":i}
// a cada intervalo.
type dlgTimer struct {
	Index    int `json:"index"`
	Interval int `json:"interval"`
}

type dialogSpec struct {
	Title   string          `json:"title"`
	Rows    [][]*dlgControl `json:"rows"`
	Buttons []*dlgControl   `json:"buttons"`
	Timers  []dlgTimer      `json:"timers,omitempty"`
}

type dialogAction struct {
	Action string            `json:"action"` // button | close | timer
	Index  int               `json:"index"`
	Data   map[string]string `json:"data"`
}

// registerDialogNatives adiciona as funções dessugarizadas do DSL de diálogo
// (DEFINE MSDIALOG / @ x,y SAY|GET|BUTTON / ACTIVATE MSDIALOG).
func (v *VM) registerDialogNatives(natives map[string]func([]advplrt.Value) (advplrt.Value, error)) {
	natives["MSDIALOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// MSDIALOG(x1, y1, x2, y2, title) — coordenadas ignoradas na web
		dlg := &webDialog{title: advplrt.ToString(getArg(args, 4))}
		v.curDialog = dlg
		obj := advplrt.NewObject("MsDialog", nil)
		obj.Native = dlg
		return obj, nil
	}

	natives["AT_SAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if dlg := v.curDialog; dlg != nil {
			dlg.controls = append(dlg.controls, &dlgControl{
				Kind: "say",
				Y:    advplrt.ToFloat(getArg(args, 0)), // @ linha,coluna: 1º é a linha
				X:    advplrt.ToFloat(getArg(args, 1)),
				Text: advplrt.ToString(getArg(args, 2)),
			})
		}
		return advplrt.Nil, nil
	}

	atGet := func(args []advplrt.Value) (advplrt.Value, error) {
		if dlg := v.curDialog; dlg != nil {
			val := getArg(args, 3)
			ctl := &dlgControl{
				Kind:    "get",
				Y:       advplrt.ToFloat(getArg(args, 0)), // @ linha,coluna
				X:       advplrt.ToFloat(getArg(args, 1)),
				Name:    advplrt.ToString(getArg(args, 2)),
				Value:   v.dlgTexto(val),
				Picture: dialogClause(args, 4, "PICTURE"),
				Width:   dialogClauseFloat(args, 4, "SIZE"),
				valType: dlgValType(val),
				frame:   v.current,
			}
			if blk := dialogClauseValue(args, 4, "SETTER"); isBlock(blk) {
				ctl.set = func(x advplrt.Value) error {
					_, err := v.callBlockSync(blk, x)
					return err
				}
			}
			dlg.controls = append(dlg.controls, ctl)
		}
		return advplrt.Nil, nil
	}
	natives["AT_GET"] = atGet
	natives["AT_MSGET"] = atGet
	natives["AT_MSSAY"] = natives["AT_SAY"]

	natives["AT_BUTTON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if dlg := v.curDialog; dlg != nil {
			ctl := &dlgControl{
				Kind:   "button",
				Y:      advplrt.ToFloat(getArg(args, 0)), // @ linha,coluna
				X:      advplrt.ToFloat(getArg(args, 1)),
				Text:   advplrt.ToString(getArg(args, 2)),
				action: dialogClauseValue(args, 3, "ACTION"),
			}
			dlg.controls = append(dlg.controls, ctl)
		}
		return advplrt.Nil, nil
	}

	natives["AT_BOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, nil // decorativo: sem equivalente na grade web
	}

	natives["ACTIVATE_MSDIALOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if feito, err := v.l8AtivaObj(getArg(args, 0), args); feito {
			return advplrt.Nil, err
		}
		dlg := v.curDialog
		if obj, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
			if d, ok := obj.Native.(*webDialog); ok {
				dlg = d
			}
		}
		if dlg == nil {
			return advplrt.Nil, fmt.Errorf("ACTIVATE MSDIALOG sem DEFINE MSDIALOG anterior")
		}
		if len(args) > 1 {
			dlg.onInit = args[1]
		}
		err := v.runDialog(dlg)
		v.curDialog = nil
		return advplrt.Nil, err
	}
}

// callMsDialogMethod atende os métodos usuais do objeto de diálogo.
// args não é usado: nenhum destes métodos recebe parâmetro (ACTIVATE/END/
// CLOSE/DEACTIVATE/NEW) — mantido só para uniformidade de assinatura com
// os demais dispatchers de classe nativa (callFormBrowseMethod etc.).
func (v *VM) callMsDialogMethod(obj *advplrt.ObjectValue, method string, _ []advplrt.Value) error {
	dlg, ok := obj.Native.(*webDialog)
	if !ok {
		return fmt.Errorf("MsDialog: objeto sem estado interno")
	}
	switch method {
	case "ACTIVATE":
		if err := v.runDialog(dlg); err != nil {
			return err
		}
		v.curDialog = nil
		v.push(advplrt.Nil)
	case "END", "CLOSE":
		dlg.encerrou = true
		v.push(advplrt.Nil)
	case "DEACTIVATE", "NEW":
		v.push(advplrt.Nil)
	default:
		return errSemMetodo(obj, method)
	}
	return nil
}

// runDialog envia o diálogo à UI, espera a ação do usuário, grava os GETs de
// volta nas variáveis e executa o ACTION do botão clicado.
func (v *VM) runDialog(dlg *webDialog) error {
	ui, ok := v.uiProvider.(DialogUI)
	if !ok {
		return fmt.Errorf("MSDIALOG: requer o modo web (advplc serve)")
	}
	// Os blocos rodam nesta VM (callBlockSync): ON INIT e ACTION gravam nas
	// variáveis do programa (nOpc := 1) e o erro deles volta ao programa.
	if isBlock(dlg.onInit) {
		if _, err := v.callBlockSync(dlg.onInit); err != nil {
			return err
		}
		dlg.onInit = nil // EnchoiceBar no ON INIT não pode duplicar botões
	}
	act, err := v.runDialogAct(ui, dlg)
	if err != nil || act == nil {
		return err
	}
	// ponytail: todo clique de botão fecha o diálogo após rodar o ACTION —
	// os codeblocks deste runtime não capturam locais (oDlg:End() etc.),
	// então o ciclo continuar-aberto viria sem ter como ser encerrado
	if act.Action == "button" {
		for _, ctl := range dlg.controls {
			if ctl.Kind == "button" && ctl.Index == act.Index && ctl.action != nil {
				if isBlock(ctl.action) {
					if _, err := v.callBlockSync(ctl.action); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// dlgCancelaRe: botões cujo clique não deve validar as grades editáveis.
var dlgCancelaRe = regexp.MustCompile(`(?i)cancel|sair|fechar|voltar|abandon|esc`)

// runDialogAct mostra o diálogo e grava de volta os valores digitados, sem
// rodar o ACTION. Reabre a tela (com o aviso) enquanto a validação das
// grades editáveis recusar. Devolve nil quando a sessão foi encerrada.
func (v *VM) runDialogAct(ui DialogUI, dlg *webDialog) (*dialogAction, error) {
	for {
		for _, ctl := range dlg.controls {
			if ctl.Kind != "grid" {
				continue
			}
			var err error
			if ctl.edit != nil {
				err = v.l6EditFill(ctl)
			} else {
				err = v.gridControl(ctl)
			}
			if err != nil {
				return nil, err
			}
		}
		spec := buildDialogSpec(dlg)
		data, _ := json.Marshal(spec)

		var act dialogAction
		if err := json.Unmarshal(ui.Dialog(data), &act); err != nil {
			return nil, nil // sessão encerrada: fecha o diálogo
		}
		var btn *dlgControl
		if act.Action == "button" {
			for _, c := range spec.Buttons {
				if c.Index == act.Index {
					btn = c
				}
			}
		}
		descarta := (btn != nil && btn.cancel) || (dlg.soBotao && btn == nil)
		if act.Action == "timer" {
			descarta = false
		}

		// marcas e linha escolhida das grades valem também ao fechar
		for _, ctl := range dlg.controls {
			if ctl.Kind != "grid" {
				continue
			}
			raw, ok := act.Data[ctl.Name]
			if !ok {
				continue // fechou sem devolver a grade (Esc): marcas ficam como estão
			}
			if ctl.edit != nil && strings.HasPrefix(raw, "{") {
				if !descarta {
					if err := v.l6EditApply(ctl, raw); err != nil {
						return nil, err
					}
				}
				continue
			}
			if err := v.gridApply(ctl.grid, raw); err != nil {
				return nil, err
			}
			if ctl.edit != nil && ctl.grid.selRecno > 0 { // UI que só escolhe a linha
				ctl.edit.cur = ctl.grid.selRecno
			}
		}
		// writeback: valor digitado volta para o alvo do GET
		if !descarta {
			for _, ctl := range dlg.controls {
				if ctl.Kind != "get" || ctl.Name == "" {
					continue
				}
				raw, ok := act.Data[ctl.Name]
				if !ok {
					continue
				}
				if err := v.dlgGrava(ctl, raw); err != nil {
					return nil, err
				}
				ctl.Value = raw // redesenho (TTimer, validação) mostra o digitado
			}
		}
		if act.Action == "timer" {
			if act.Index >= 0 && act.Index < len(dlg.timers) {
				if b := dlg.timers[act.Index].Props["BACTION"]; isBlock(b) {
					if _, err := v.callBlockSync(b); err != nil {
						return nil, err
					}
				}
			}
			if dlg.encerrou {
				if c, ok := ui.(interface{ DialogClose() }); ok {
					c.DialogClose() // a tela ficou aberta esperando o tique
				}
				return nil, nil
			}
			v.dlgReleGets(dlg)
			continue
		}
		if btn != nil && !descarta && !dlgCancelaRe.MatchString(btn.Text) {
			msg, err := v.l6EditValida(dlg)
			if err != nil {
				return nil, err
			}
			if msg != "" {
				dlg.aviso = msg
				continue
			}
		}
		dlg.aviso = ""
		return &act, nil
	}
}

// dlgReleGets atualiza o texto de cada GET com o valor atual do alvo (o
// bloco do TTimer pode ter mudado a variável).
func (v *VM) dlgReleGets(dlg *webDialog) {
	for _, ctl := range dlg.controls {
		if ctl.Kind != "get" || ctl.Name == "" {
			continue
		}
		var x advplrt.Value
		switch {
		case ctl.set != nil:
			continue // bloco SETTER só grava
		case ctl.frame != nil:
			if slot, ok := v.localSlot(ctl.frame, ctl.Name); ok {
				x = ctl.frame.Locals[slot]
			}
		}
		if x == nil {
			x = v.dynEnv[strings.ToUpper(ctl.Name)]
		}
		if x != nil {
			ctl.Value = v.dlgTexto(x)
		}
	}
}

// dlgGrava converte o texto digitado e grava no alvo do GET.
func (v *VM) dlgGrava(ctl *dlgControl, raw string) error {
	x, err := v.dlgConvert(raw, ctl.valType)
	if err != nil {
		return catchable(err)
	}
	switch {
	case ctl.set != nil:
		return ctl.set(x)
	case ctl.frame != nil:
		if slot, ok := v.localSlot(ctl.frame, ctl.Name); ok {
			ctl.frame.Locals[slot] = x
			return nil
		}
	}
	// Private/Public declarada fora do frame do GET
	if _, ok := v.dynEnv[strings.ToUpper(ctl.Name)]; ok {
		v.dynEnv[strings.ToUpper(ctl.Name)] = x
	}
	return nil
}

// dlgValType: tipo do valor do GET para converter o texto de volta.
func dlgValType(val advplrt.Value) string {
	if _, ok := val.(*advplrt.DateValue); ok {
		return "D"
	}
	return valueTypeOf(val)
}

// dlgTexto é o valor do GET como a tela o edita (data em DD/MM/AAAA).
func (v *VM) dlgTexto(val advplrt.Value) string {
	if _, ok := val.(*advplrt.DateValue); ok {
		r, _ := v.callNat("DTOC", val)
		return strings.TrimSpace(advplrt.ToString(r))
	}
	return strings.TrimRight(advplrt.ToString(val), " ")
}

// dlgConvert é convertDialogValue com o tipo data (CTOD).
func (v *VM) dlgConvert(raw, valType string) (advplrt.Value, error) {
	if valType == "D" {
		return v.callNat("CTOD", advplrt.NewString(strings.TrimSpace(raw)))
	}
	return convertDialogValue(raw, valType), nil
}

// buildDialogSpec aplica a heurística de grade: ordena por (y, x) e agrupa
// controles com y próximo na mesma linha; botões vão para o rodapé.
func buildDialogSpec(dlg *webDialog) *dialogSpec {
	spec := &dialogSpec{Title: dlg.title, Rows: [][]*dlgControl{}, Buttons: []*dlgControl{}}
	for i, t := range dlg.timers {
		if advplrt.ToBool(t.Props["LACTIVE"]) {
			spec.Timers = append(spec.Timers, dlgTimer{Index: i, Interval: max(int(advplrt.ToFloat(t.Props["NINTERVAL"])), 1)})
		}
	}

	fields := []*dlgControl{}
	if dlg.aviso != "" {
		fields = append(fields, &dlgControl{Kind: "say", Text: dlg.aviso, Y: -1})
	}
	for _, ctl := range dlg.controls {
		if ctl.Kind == "button" {
			ctl.Index = len(spec.Buttons)
			spec.Buttons = append(spec.Buttons, ctl)
		} else {
			fields = append(fields, ctl)
		}
	}
	sort.SliceStable(fields, func(i, j int) bool {
		if fields[i].Y != fields[j].Y {
			return fields[i].Y < fields[j].Y
		}
		return fields[i].X < fields[j].X
	})

	const rowTolerance = 8.0 // pixels: SAY e GET da mesma linha raramente têm y idêntico
	var row []*dlgControl
	lastY := -1e9
	for _, ctl := range fields {
		if len(row) > 0 && ctl.Y-lastY > rowTolerance {
			spec.Rows = append(spec.Rows, row)
			row = nil
		}
		row = append(row, ctl)
		lastY = ctl.Y
	}
	if len(row) > 0 {
		spec.Rows = append(spec.Rows, row)
	}
	return spec
}

// localSlot resolve o slot de uma variável local pelo nome (case-insensitive).
func (v *VM) localSlot(frame *CallFrame, name string) (int, bool) {
	info, ok := v.bc.Functions[frame.FuncName]
	if !ok || info.LocalNames == nil {
		return 0, false
	}
	if slot, ok := info.LocalNames[name]; ok {
		return slot, true
	}
	for n, slot := range info.LocalNames {
		if strings.EqualFold(n, name) {
			return slot, true
		}
	}
	return 0, false
}

func valueTypeOf(val advplrt.Value) string {
	switch val.(type) {
	case *advplrt.NumberValue:
		return "N"
	case *advplrt.BoolValue:
		return "L"
	default:
		return "C"
	}
}

func convertDialogValue(raw, valType string) advplrt.Value {
	switch valType {
	case "N":
		n, _ := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		return advplrt.NewNumber(n)
	case "L":
		return advplrt.NewBool(raw == "true" || strings.EqualFold(raw, ".T."))
	default:
		return advplrt.NewString(raw)
	}
}

// dialogClause busca o valor string de uma cláusula etiquetada
// ("PICTURE", "@!", ...) a partir da posição from dos args.
func dialogClause(args []advplrt.Value, from int, clause string) string {
	if val := dialogClauseValue(args, from, clause); val != nil {
		return advplrt.ToString(val)
	}
	return ""
}

// dialogClauseFloat lê a primeira componente numérica de uma cláusula —
// `SIZE <largura>,<altura>` chega como os args "SIZE", largura, altura, e
// para dimensionar um GET só a largura interessa. Devolve 0 quando a
// cláusula não foi declarada, deixando a decisão de tamanho para a UI.
func dialogClauseFloat(args []advplrt.Value, from int, clause string) float64 {
	if val := dialogClauseValue(args, from, clause); val != nil {
		return advplrt.ToFloat(val)
	}
	return 0
}

func dialogClauseValue(args []advplrt.Value, from int, clause string) advplrt.Value {
	for i := from; i < len(args)-1; i++ {
		if s, ok := args[i].(*advplrt.StringValue); ok && strings.EqualFold(s.Val, clause) {
			return args[i+1]
		}
	}
	return nil
}
