package vm

import (
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// FWBulk: inserção em lote numa tabela física.
//
//	FWBulk():CanBulk()        -> .T. quando há banco
//	FWBulk():New(cTabela[, nLimite])
//	SetFields(aCampos)        -> campos: {cNome, ...} (estrutura do DbStruct) ou cNome
//	AddData(aValores)         -> .T.; grava ao chegar ao limite
//	Flush() / Close()         -> .T. ou .F. com GetError()
//	GetError(), Destroy()
//
// D_E_L_E_T_ e R_E_C_N_O_ são preenchidos quando a tabela os tem e não vêm
// em SetFields.
// ponytail: um INSERT por linha (sem INSERT de várias linhas); o limite
// padrão de 1000 linhas não foi medido.
type l8dBulk struct {
	tabela string
	campos []string
	linhas [][]advplrt.Value
	limite int
	erro   string
}

func l8dNewBulk() *advplrt.ObjectValue {
	o := advplrt.NewObject("FWBulk", nil)
	o.Native = &l8dBulk{limite: 1000}
	return o
}

func (b *l8dBulk) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "CANBULK":
		_, ok := v.tcSQLEngine()
		return advplrt.NewBool(ok), nil
	case "NEW":
		b.tabela = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		if n := int(advplrt.ToFloat(getArg(args, 1))); n > 0 {
			b.limite = n
		}
		return obj, nil
	case "SETFIELDS":
		b.campos = nil
		for _, e := range arr(getArg(args, 0)) {
			if a, ok := e.(*advplrt.ArrayValue); ok {
				e = at(a.Elements, 0)
			}
			b.campos = append(b.campos, strings.ToUpper(strings.TrimSpace(advplrt.ToString(e))))
		}
		return advplrt.Nil, nil
	case "ADDDATA":
		a := arr(getArg(args, 0))
		if len(a) != len(b.campos) {
			b.erro = fmt.Sprintf("FWBulk: AddData com %d valores para %d campos", len(a), len(b.campos))
			return advplrt.False, nil
		}
		b.linhas = append(b.linhas, append([]advplrt.Value(nil), a...))
		if len(b.linhas) >= b.limite {
			return advplrt.NewBool(v.l8dBulkFlush(b)), nil
		}
		return advplrt.True, nil
	case "FLUSH", "CLOSE":
		return advplrt.NewBool(v.l8dBulkFlush(b)), nil
	case "GETERROR":
		return advplrt.NewString(b.erro), nil
	case "DESTROY", "RESET":
		b.linhas, b.erro = nil, ""
		return advplrt.Nil, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// l8dBulkFlush grava as linhas pendentes; em erro guarda a mensagem.
func (v *VM) l8dBulkFlush(b *l8dBulk) bool {
	if len(b.linhas) == 0 {
		return true
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		b.erro = "FWBulk: sem conexão com o banco"
		return false
	}
	if b.tabela == "" || len(b.campos) == 0 {
		b.erro = "FWBulk: informe a tabela (New) e os campos (SetFields)"
		return false
	}
	have := v.l4Cols(b.tabela)
	cols := append([]string(nil), b.campos...)
	tem := metodos(cols...)
	delAuto := have["D_E_L_E_T_"] && !tem["D_E_L_E_T_"]
	recAuto := have["R_E_C_N_O_"] && !tem["R_E_C_N_O_"]
	if delAuto {
		cols = append(cols, "D_E_L_E_T_")
	}
	if recAuto {
		cols = append(cols, "R_E_C_N_O_")
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	q := "INSERT INTO " + b.tabela + " (" + strings.Join(cols, ", ") + ") VALUES (" + marks + ")"
	for len(b.linhas) > 0 {
		vals := make([]any, 0, len(cols))
		for _, x := range b.linhas[0] {
			vals = append(vals, mvcSQLValue(nil, x))
		}
		if delAuto {
			vals = append(vals, " ")
		}
		if recAuto {
			n, err := mvcNextRecno(eng, b.tabela)
			if err != nil {
				b.erro = "FWBulk: " + err.Error()
				return false
			}
			vals = append(vals, n)
		}
		if err := eng.Exec(q, vals...); err != nil {
			b.erro = "FWBulk: " + err.Error()
			return false
		}
		b.linhas = b.linhas[1:]
	}
	return true
}

func (v *VM) registerLeva8d(n map[string]nativeFn) {
	n["FWBULK"] = func(args []advplrt.Value) (advplrt.Value, error) { return l8dNewBulk(), nil }
	l8dRegistraUtil(n)
}
