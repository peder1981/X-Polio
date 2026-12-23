package vm

// Leva 6 — telas de edição que gravam de volta nas variáveis do programa:
// grade editável de aHeader/aCols (MsGetDados, MsGetDB, Modelo2/Modelo3) e
// enchoice (MsMGet, Enchoice) sobre o SX3 do alias. O gravador genérico dos
// GETs é dlgControl.set (dialog.go).
//
// Protocolo da grade editável: o controle "grid" sai com edit=true; a UI
// devolve em Data[nome] o JSON de l6EditResp. Texto que não é JSON (UI que só
// escolhe linha) segue como escolha de linha, igual à grade comum.

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6EditGrid é o estado de uma grade editável de aHeader/aCols.
type l6EditGrid struct {
	obj                      *advplrt.ObjectValue // dono (nAt)
	g                        *gridState
	fonte                    func() (advplrt.Value, advplrt.Value) // aHeader, aCols
	linhaOk, tudoOk, fieldOk advplrt.Value
	editaveis                map[string]bool // aAlter (vazio: todas)
	leitura                  bool            // nOpc 2/5: só mostra
	canAdd, canDel           bool
	max                      int
	cur                      int // linha corrente (n)
	enviado                  [][]string
	mudancas                 []l6Mudanca
	pendentes                map[*advplrt.ArrayValue]bool // linhas editadas sem LinhaOk
	campos                   []string                     // nome de cada coluna (aHeader[i][2])
	tipos                    []string
	tams                     []int
	valids                   []string
}

// l6Mudanca é uma célula alterada: serve à validação e ao desfazer.
type l6Mudanca struct {
	row *advplrt.ArrayValue
	col int
	old advplrt.Value
}

type l6EditResp struct {
	N    int `json:"n"`
	Rows []struct {
		Src   int               `json:"src"` // linha de origem (1-based); 0: linha nova
		Del   bool              `json:"del"`
		Cells map[string]string `json:"cells"`
	} `json:"rows"`
}

// l6EditNovo cria o estado da grade e o liga ao controle.
func (v *VM) l6EditNovo(ctl *dlgControl, obj *advplrt.ObjectValue, nOpc int, linhaOk, tudoOk, fieldOk, aAlter advplrt.Value, apagar bool, max int, fonte func() (advplrt.Value, advplrt.Value)) {
	e := &l6EditGrid{obj: obj, g: ctl.grid, fonte: fonte, linhaOk: linhaOk, tudoOk: tudoOk, fieldOk: fieldOk,
		editaveis: map[string]bool{}, leitura: nOpc != 3 && nOpc != 4, canDel: apagar, canAdd: true, max: max, cur: 1,
		pendentes: map[*advplrt.ArrayValue]bool{}}
	for _, a := range arr(aAlter) {
		e.editaveis[strings.ToUpper(strings.TrimSpace(advplrt.ToString(a)))] = true
	}
	if e.leitura {
		e.canAdd, e.canDel = false, false
	}
	ctl.edit = e
}

func (e *l6EditGrid) carregaCols() {
	h, _ := e.fonte()
	e.campos, e.tipos, e.tams, e.valids = nil, nil, nil, nil
	for _, c := range arr(h) {
		col := arr(c)
		e.campos = append(e.campos, strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(col, 1)))))
		e.tipos = append(e.tipos, strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(col, 7)))))
		e.tams = append(e.tams, int(advplrt.ToFloat(at(col, 3))))
		e.valids = append(e.valids, strings.TrimSpace(advplrt.ToString(at(col, 5))))
	}
}

func (e *l6EditGrid) editavel(i int) bool {
	if e.leitura {
		return false
	}
	return len(e.editaveis) == 0 || e.editaveis[e.campos[i]]
}

// l6Celula é o valor da célula como a tela o edita.
func (v *VM) l6Celula(x advplrt.Value, tipo string) string {
	switch x.(type) {
	case *advplrt.DateValue:
		r, _ := v.callNat("DTOC", x)
		return strings.TrimSpace(advplrt.ToString(r))
	case *advplrt.BoolValue:
		if advplrt.ToBool(x) {
			return "T"
		}
		return "F"
	case *advplrt.NumberValue:
		return strings.TrimSpace(advplrt.ToString(x))
	}
	if x == nil || advplrt.IsNil(x) {
		return ""
	}
	return strings.TrimRight(advplrt.ToString(x), " ")
}

// l6EditFill monta colunas e linhas do controle a partir do aHeader/aCols.
func (v *VM) l6EditFill(ctl *dlgControl) error {
	e := ctl.edit
	h, c := e.fonte()
	e.g.cols = headerCols(h)
	e.g.array = emptyGridArray(c)
	e.carregaCols()
	ctl.Columns, ctl.Items, ctl.Mark = nil, nil, false
	ctl.EditCols = nil
	for i, gc := range e.g.cols {
		ctl.Columns = append(ctl.Columns, browseColumn{Property: gc.field, Label: gc.title, Type: gc.tipo, Size: gc.size, Decimal: gc.dec})
		if i < len(e.campos) && e.editavel(i) {
			ctl.EditCols = append(ctl.EditCols, gc.field)
		}
	}
	e.enviado = nil
	for i, r := range e.g.array.Elements {
		row := arr(r)
		it := map[string]any{"recno": i + 1}
		var txt []string
		for j := range e.g.cols {
			t := v.l6Celula(at(row, j), e.tipos[j])
			it[strconv.Itoa(j+1)] = t
			txt = append(txt, t)
		}
		it["__del"] = len(row) > len(e.g.cols) && advplrt.ToBool(row[len(e.g.cols)])
		e.enviado = append(e.enviado, txt)
		ctl.Items = append(ctl.Items, it)
	}
	if n := int(advplrt.ToFloat(v.dynVal("N"))); n >= 1 && n <= len(e.g.array.Elements) {
		e.cur = n
	} else if e.cur < 1 || e.cur > len(e.g.array.Elements) {
		e.cur = 1
	}
	ctl.Value = strconv.Itoa(e.cur)
	ctl.Edit, ctl.CanAdd, ctl.CanDel, ctl.Max = !e.leitura, e.canAdd, e.canDel, e.max
	return nil
}

// l6Vazio é o valor de uma célula de linha nova, pelo tipo/tamanho do aHeader.
func (e *l6EditGrid) vazio(i int) advplrt.Value {
	switch e.tipos[i] {
	case "N":
		return advplrt.NewNumber(0)
	case "L":
		return advplrt.False
	case "D":
		return axVazio(sx3Campo{tipo: "D"})
	}
	return advplrt.NewString(strings.Repeat(" ", e.tams[i]))
}

// l6Valor converte o texto da célula de volta ao tipo da coluna.
func (v *VM) l6Valor(raw string, tipo string, tam int, modelo advplrt.Value) (advplrt.Value, error) {
	if tipo == "" {
		tipo = dlgValType(modelo)
	}
	switch tipo {
	case "N":
		return convertDialogValue(strings.ReplaceAll(raw, ",", "."), "N"), nil
	case "L":
		s := strings.ToUpper(strings.TrimSpace(raw))
		return advplrt.NewBool(s == "T" || s == ".T." || s == "TRUE" || s == "1"), nil
	case "D":
		return v.callNat("CTOD", advplrt.NewString(strings.TrimSpace(raw)))
	}
	if tam > 0 {
		r := []rune(raw)
		if len(r) > tam {
			raw = string(r[:tam])
		} else {
			raw += strings.Repeat(" ", tam-len(r))
		}
	}
	return advplrt.NewString(raw), nil
}

// l6EditApply grava o que a UI devolveu no aCols (o mesmo array do programa).
func (v *VM) l6EditApply(ctl *dlgControl, raw string) error {
	e := ctl.edit
	var resp l6EditResp
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil // texto que não é a resposta da grade: ignora
	}
	nc := len(e.g.cols)
	old := e.g.array.Elements
	if !e.leitura {
		var novas []advplrt.Value
		e.mudancas = nil
		for _, r := range resp.Rows {
			var row *advplrt.ArrayValue
			var antes []string
			if r.Src >= 1 && r.Src <= len(old) {
				row, _ = old[r.Src-1].(*advplrt.ArrayValue)
				antes = e.enviado[r.Src-1]
			} else if r.Src == 0 && e.canAdd && (e.max <= 0 || len(novas) < e.max) {
				row = advplrt.NewArray(nil)
				for j := 0; j < nc; j++ {
					row.Elements = append(row.Elements, e.vazio(j))
				}
				row.Elements = append(row.Elements, advplrt.False)
				antes = make([]string, nc)
				for j := range antes {
					antes[j] = v.l6Celula(row.Elements[j], e.tipos[j])
				}
			}
			if row == nil {
				continue
			}
			for j := 0; j < nc; j++ {
				t, ok := r.Cells[strconv.Itoa(j+1)]
				if !ok || t == antes[j] || !e.editavel(j) {
					continue
				}
				x, err := v.l6Valor(t, e.tipos[j], e.tams[j], at(row.Elements, j))
				if err != nil {
					return catchable(err)
				}
				for len(row.Elements) <= j {
					row.Elements = append(row.Elements, advplrt.Nil)
				}
				e.mudancas = append(e.mudancas, l6Mudanca{row: row, col: j, old: row.Elements[j]})
				row.Elements[j] = x
				e.pendentes[row] = true
			}
			if e.canDel {
				for len(row.Elements) <= nc {
					row.Elements = append(row.Elements, advplrt.False)
				}
				row.Elements[nc] = advplrt.NewBool(r.Del)
			}
			novas = append(novas, row)
		}
		if len(novas) == 0 && len(old) > 0 { // nunca deixa o aCols sem linha
			novas = old
		}
		e.g.array.Elements = novas
	}
	n := resp.N
	if n < 1 || n > len(e.g.array.Elements) {
		n = 1
	}
	e.cur = n
	v.l6EditCursor(e)
	return nil
}

func (v *VM) l6EditCursor(e *l6EditGrid) {
	if _, ok := v.dynEnv["N"]; ok {
		v.dynEnv["N"] = advplrt.NewNumber(float64(e.cur))
	}
	if e.obj != nil {
		e.obj.SetProp("NAT", advplrt.NewNumber(float64(e.cur)))
	}
}

func (e *l6EditGrid) linha(row *advplrt.ArrayValue) int {
	for i, r := range e.g.array.Elements {
		if r == row {
			return i + 1
		}
	}
	return 0
}

// l6EditValida roda FieldOk (X3_VALID da coluna e cFieldOk), os gatilhos SX7 e
// o cLinhaOk das linhas editadas. Devolve o aviso da 1ª recusa; a célula
// recusada volta ao valor de antes.
func (v *VM) l6EditValida(dlg *webDialog) (string, error) {
	for _, ctl := range dlg.controls {
		e := ctl.edit
		if ctl.Kind != "grid" || e == nil || e.leitura {
			continue
		}
		defer v.l6EditCursor(e)
		prevRV := v.readVar
		for _, m := range e.mudancas {
			lin := e.linha(m.row)
			campo := e.campos[m.col]
			if lin == 0 || campo == "" {
				continue
			}
			v.dynEnv["N"] = advplrt.NewNumber(float64(lin))
			prevMem, tinha := v.dynEnv[campo]
			v.dynEnv[campo] = m.row.Elements[m.col]
			v.readVar = "M->" + campo
			ok := true
			var err error
			for _, x := range []advplrt.Value{advplrt.NewString(e.valids[m.col]), e.fieldOk} {
				if ok, err = v.evalOk(x); err != nil || !ok {
					break
				}
			}
			if tinha {
				v.dynEnv[campo] = prevMem
			} else {
				delete(v.dynEnv, campo)
			}
			v.readVar = prevRV
			if err != nil {
				return "", err
			}
			if !ok {
				m.row.Elements[m.col] = m.old
				e.mudancas = nil
				return fmt.Sprintf("Campo %s da linha %d recusado pela validação.", campo, lin), nil
			}
			if v.dbEngine != nil {
				if _, err := v.callNat("RUNTRIGGER", advplrt.NewNumber(2), advplrt.NewNumber(float64(lin)), advplrt.Nil, advplrt.Nil, advplrt.NewString(campo)); err != nil {
					return "", err
				}
			}
		}
		e.mudancas = nil
		for row := range e.pendentes {
			lin := e.linha(row)
			if lin == 0 {
				delete(e.pendentes, row)
				continue
			}
			if len(row.Elements) > len(e.g.cols) && advplrt.ToBool(row.Elements[len(e.g.cols)]) {
				delete(e.pendentes, row) // linha excluída não valida
				continue
			}
			if _, ok := v.dynEnv["N"]; ok {
				v.dynEnv["N"] = advplrt.NewNumber(float64(lin))
			}
			ok, err := v.evalOk(e.linhaOk)
			if err != nil {
				return "", err
			}
			if !ok {
				return fmt.Sprintf("Linha %d recusada pela validação (LinhaOk).", lin), nil
			}
			delete(e.pendentes, row)
		}
	}
	return "", nil
}

// l6Ench é o estado da enchoice (MsMGet/Enchoice).
type l6Ench struct {
	tudoOk advplrt.Value
}

// New(cAlias, nReg, nOpc, aCRA, cLetras, cTexto, aAcho, aPos, aCpos, nModelo,
// nColMens, cMensagem, cTudoOk, oWnd, lF3, lMemoria, ...): um SAY + GET por
// campo do SX3 (virtuais e filial fora; aAcho filtra). O valor vem e volta
// pelas variáveis de memória M->CAMPO (lMemoria ou M->CAMPO já existente) ou
// pelo próprio registro do alias, posicionado em nReg.
func (e *l6Ench) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, v.l6EnchNew(e, args)
	case "TUDOOK":
		ok, err := v.evalOk(e.tudoOk)
		return advplrt.NewBool(ok), err
	case "ISENABLED", "LACTIVE":
		return advplrt.True, nil
	}
	return semEfeitoVal(obj, method, enchSemEfeito) // Refresh, Hide, Show, SetFocus...: sem efeito na tela
}

func (v *VM) l6EnchNew(e *l6Ench, args []advplrt.Value) error {
	if err := v.l6TelaVisual(); err != nil {
		return err
	}
	d := v.dialogOf(getArg(args, 13))
	if d == nil {
		return advplrt.NewError("MsMGet: sem janela (DEFINE MSDIALOG) para a enchoice")
	}
	e.tudoOk = getArg(args, 12)
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	nOpc := int(advplrt.ToFloat(getArg(args, 2)))
	campos, err := v.axCampos(alias, getArg(args, 6))
	if err != nil {
		return catchable(err)
	}
	pos := arr(getArg(args, 7))
	top, left := advplrt.ToFloat(at(pos, 0)), advplrt.ToFloat(at(pos, 1))
	editaveis := map[string]bool{}
	for _, c := range arr(getArg(args, 8)) {
		editaveis[strings.ToUpper(strings.TrimSpace(advplrt.ToString(c)))] = true
	}
	memoria := advplrt.ToBool(getArg(args, 15))
	if !memoria && len(campos) > 0 {
		_, memoria = v.dynEnv[strings.ToUpper(campos[0].campo)]
	}
	nReg := int(advplrt.ToFloat(getArg(args, 1)))
	var reg map[string]advplrt.Value
	if !memoria && v.dbEngine != nil && alias != "" {
		if reg, nReg, err = v.axLer(alias, nReg, campos); err != nil {
			return catchable(err)
		}
	}
	for i, f := range campos {
		f := f
		nome := strings.ToUpper(f.campo)
		y := top + float64(i*20)
		rot := f.descr
		if rot == "" {
			rot = f.campo
		}
		var cur advplrt.Value
		if memoria {
			if x, ok := v.dynEnv[nome]; ok {
				cur = advplrt.Deref(x)
			}
		} else {
			cur = reg[f.campo]
		}
		if cur == nil || advplrt.IsNil(cur) {
			cur = axVazio(f)
		}
		get := &dlgControl{Kind: "get", Name: "M->" + nome, Y: y, X: left + 100, Value: v.axTexto(cur, f), valType: dlgValType(cur)}
		if nOpc != 3 && nOpc != 4 || (len(editaveis) > 0 && !editaveis[nome]) {
			get.Kind, get.Text, get.Name = "say", get.Value, ""
		}
		get.set = func(x advplrt.Value) error {
			if s, ok := x.(*advplrt.StringValue); ok && f.tam > 0 {
				x = advplrt.NewString(padR(s.Val, f.tam))
			}
			if memoria {
				v.dynEnv[nome] = x
				if v.dbEngine != nil {
					_, err := v.callNat("RUNTRIGGER", advplrt.NewNumber(1), advplrt.Nil, advplrt.Nil, advplrt.Nil, advplrt.NewString(nome))
					return err
				}
				return nil
			}
			return v.withArea(alias, func() error {
				if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(nReg))); err != nil {
					return err
				}
				if _, err := v.callNat("RECLOCK", advplrt.NewString(alias), advplrt.False); err != nil {
					return err
				}
				if err := v.dbEngine.FieldPut(f.campo, x); err != nil {
					return err
				}
				_, err := v.callNat("MSUNLOCK")
				return err
			})
		}
		d.controls = append(d.controls, &dlgControl{Kind: "say", Text: rot, Y: y, X: left}, get)
	}
	return nil
}

func (v *VM) registerLeva6Tela2(n map[string]nativeFn) {
	n["MSMGET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("MsMGet", nil)
		o.Native = &l6Ench{}
		return o, nil
	}
	// Enchoice(...) tem os mesmos argumentos do New do MsMGet
	n["ENCHOICE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("MsMGet", nil)
		e := &l6Ench{}
		o.Native = e
		_, err := e.NativeCallMethod(v, o, "NEW", args)
		return o, err
	}
}
