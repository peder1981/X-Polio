package vm

import (
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo impr: impressão e relatórios (TReport, impressão antiga).
// Valores medidos no Protheus real em job (sem impressora).

func (v *VM) registerLeva6Impr(n map[string]nativeFn) {
	pgEject := false

	// TRepInUse(): .T. quando o TReport (release 4) está em uso.
	n["TREPINUSE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["GETPRINTERSESSION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString("PRINTER_"), nil
	}
	// SetPgEject([lEjeta]): sem argumento lê o estado (inicial .F.); com
	// argumento grava e devolve Nil.
	n["SETPGEJECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 || advplrt.IsNil(getArg(args, 0)) {
			return advplrt.NewBool(pgEject), nil
		}
		pgEject = advplrt.ToBool(getArg(args, 0))
		return advplrt.Nil, nil
	}
	n["_PROW"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("PROW") }
	n["_PCOL"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("PCOL") }
	n["_DEVPOS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := v.callNat("SETPRC", args...); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, nil
	}
	// PrintOut(cTexto): imprime na posição corrente da impressão antiga.
	n["PRINTOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.legacy()
		l.put(l.row, l.col, v.formatValue(getArg(args, 0), ""))
		return advplrt.Nil, nil
	}
	n["RETURNPRTOBJ"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// IsPrinter(): consulta a impressora do cliente; em job o Protheus
	// derruba a thread com este erro.
	n["ISPRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := v.uiProvider.(DialogUI); ok {
			return advplrt.True, nil
		}
		return advplrt.Nil, advplrt.NewError("Function IsPrinter2() - client side - isn't available in JOB")
	}

	// FWPrinterXlsx():New() devolve o objeto; Activate depende do printer.exe do
	// cliente e em job levanta o erro abaixo (medido). Os demais métodos não
	// têm efeito sem o arquivo ativo.
	n["FWPRINTERXLSX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWPrinterXlsx", nil)
		o.Native = &l6PrnXlsx{}
		return o, nil
	}
	n["TRPOSITION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("TRPosition", nil)
		o.Native = &l6TrPos{}
		o.SetProp("CALIAS", advplrt.NewString(""))
		o.SetProp("CCLASSNAME", advplrt.NewString("TRPOSITION"))
		o.SetProp("CNICKNAME", advplrt.NewString(""))
		o.SetProp("LSEEK", advplrt.True)
		o.SetProp("NORDER", advplrt.NewNumber(1))
		o.SetProp("OPARENT", advplrt.Nil)
		o.SetProp("OREPORT", advplrt.Nil)
		o.SetProp("UFORMULA", advplrt.Nil)
		o.SetProp("UVALUE", advplrt.Nil)
		return o, nil
	}
}

// l6TrPos: TRPosition — posiciona uma tabela relacionada a cada linha da
// seção do TReport. O estado vive nas propriedades do objeto (o programa
// pode ler e atribuir cAlias, nOrder, lSeek, uFormula direto).
type l6TrPos struct{}

// l6ImprPosicoes guarda as posições de cada seção, na ordem de criação.
var l6ImprPosicoes sync.Map // *trSection -> []*advplrt.ObjectValue

func (l6TrPos) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		if p, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
			obj.SetProp("OPARENT", p)
			if s, ok := p.Native.(*trSection); ok {
				obj.SetProp("OREPORT", s.rep.obj)
				l, _ := l6ImprPosicoes.Load(s)
				ps, _ := l.([]*advplrt.ObjectValue)
				l6ImprPosicoes.Store(s, append(ps, obj))
			}
		}
		if a, ok := getArg(args, 1).(*advplrt.StringValue); ok {
			obj.SetProp("CALIAS", a)
		}
		switch o := getArg(args, 2).(type) {
		case *advplrt.NumberValue:
			obj.SetProp("NORDER", o)
		case *advplrt.StringValue:
			obj.SetProp("NORDER", advplrt.Nil) // apelido de índice, não posição
		}
		if isBlock(getArg(args, 3)) {
			obj.SetProp("UFORMULA", getArg(args, 3))
		}
		if len(args) > 4 && !advplrt.IsNil(getArg(args, 4)) {
			obj.SetProp("LSEEK", advplrt.NewBool(advplrt.ToBool(getArg(args, 4))))
		}
		return obj, nil
	case "SETORDER":
		obj.SetProp("NORDER", getArg(args, 0))
	case "SETTABLE":
		obj.SetProp("CALIAS", getArg(args, 0))
	case "SETNICKNAME":
		obj.SetProp("CNICKNAME", getArg(args, 0))
	case "SETFORMULA":
		obj.SetProp("UFORMULA", getArg(args, 0))
	case "CLASSNAME":
		return advplrt.NewString("TRPOSITION"), nil
	case "EXECUTE":
		return advplrt.Nil, v.l6ImprExecPos(obj)
	}
	return advplrt.Nil, nil
}

// l6ImprExecPos: (cAlias)->(DbSetOrder(nOrder), DbSeek(Eval(uFormula))),
// sem trocar a área corrente.
func (v *VM) l6ImprExecPos(obj *advplrt.ObjectValue) error {
	alias := strings.TrimSpace(advplrt.ToString(obj.Props["CALIAS"]))
	if alias == "" {
		return nil
	}
	var chave advplrt.Value = advplrt.Nil
	if f := obj.Props["UFORMULA"]; isBlock(f) {
		x, err := v.callBlockSync(f)
		if err != nil {
			return err
		}
		chave = x
	}
	volta := v.currentAlias
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return err
	}
	defer func() {
		if volta != "" {
			_, _ = v.callNat("DBSELECTAREA", advplrt.NewString(volta))
		}
	}()
	if ord, ok := obj.Props["NORDER"].(*advplrt.NumberValue); ok {
		if _, err := v.callNat("DBSETORDER", ord); err != nil {
			return err
		}
	}
	if !advplrt.ToBool(obj.Props["LSEEK"]) || advplrt.IsNil(chave) {
		return nil
	}
	_, err := v.callNat("DBSEEK", chave)
	return err
}

// l6ImprApplyPositions executa as posições da seção; chamada antes de ler as
// células de cada linha (trPrintLine).
func (v *VM) l6ImprApplyPositions(s *trSection) error {
	l, ok := l6ImprPosicoes.Load(s)
	if !ok {
		return nil
	}
	for _, o := range l.([]*advplrt.ObjectValue) {
		if err := v.l6ImprExecPos(o); err != nil {
			return err
		}
	}
	return nil
}

// l6PrnXlsx: FWPrinterXlsx sem o printer.exe (job/lote).
type l6PrnXlsx struct{}

func (l6PrnXlsx) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "ACTIVATE":
		return advplrt.Nil, advplrt.NewError("erro no par\u00e2metroFwPrinterXlsx: Vers\u00e3o da printer.exe n\u00e3o suporta a gera\u00e7\u00e3o de arquivos .xlsx.")
	case "GETSTATUSPRINTER":
		return advplrt.NewNumber(0), nil
	}
	return advplrt.Nil, nil
}
