package vm

import (
	"strconv"
	"strings"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// FWExecStatement / FWPreparedStatement: consulta com parâmetros "?".
// O Protheus troca cada "?" por literal escapado (aspas simples dobradas)
// e entrega a consulta final em GetFixQuery; o X-Polio faz o mesmo, o que
// vale nos quatro bancos.

type l6Stmt struct {
	query  string
	params map[int]string
}

func newFWExecStatementObject() *advplrt.ObjectValue {
	obj := advplrt.NewObject("FWExecStatement", nil)
	obj.Native = &l6Stmt{params: map[int]string{}}
	return obj
}

func newFWPreparedStatementObject() *advplrt.ObjectValue {
	obj := advplrt.NewObject("FWPreparedStatement", nil)
	obj.Native = &l6Stmt{params: map[int]string{}}
	return obj
}

// l6Quote devolve o literal SQL de um texto: vazio vira um espaço, como no
// Protheus (campo CHAR nunca é nulo).
func l6Quote(s string, backslash bool) string {
	if s == "" {
		s = " "
	}
	return db.SQLString(s, backslash)
}

func l6FmtNum(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// fix monta a consulta final trocando TODO "?" em ordem, inclusive os que
// estão dentro de literal (medido no Protheus: 'SELECT ”?” ...' recebe o
// parâmetro 1); "?" sem parâmetro informado fica como está.
func (s *l6Stmt) fix() string {
	var b strings.Builder
	idx := 0
	for _, r := range s.query {
		if r != '?' {
			b.WriteRune(r)
			continue
		}
		idx++
		if p, ok := s.params[idx]; ok {
			b.WriteString(p)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (v *VM) callL6StmtMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	st, ok := obj.Native.(*l6Stmt)
	if !ok {
		return advplrt.NewError(obj.ClassName + ": objeto sem estado interno")
	}
	pos := func() (int, error) {
		a := getArg(args, 0)
		if _, isNum := a.(*advplrt.NumberValue); !isNum {
			return 0, advplrt.NewError(obj.ClassName + ":" + method + " - posição do parâmetro deve ser numérica")
		}
		return int(advplrt.ToFloat(a)), nil
	}
	switch method {
	case "NEW":
		st.query = advplrt.ToString(getArg(args, 0))
		v.push(obj)
	case "SETQUERY":
		st.query = advplrt.ToString(getArg(args, 0))
		st.params = map[int]string{}
		v.push(advplrt.Nil)
	case "SETSTRING":
		n, err := pos()
		if err != nil {
			return err
		}
		st.params[n] = l6Quote(advplrt.ToString(getArg(args, 1)), v.sqlBackslash())
		v.push(advplrt.Nil)
	case "SETNUMERIC":
		n, err := pos()
		if err != nil {
			return err
		}
		st.params[n] = l6FmtNum(advplrt.ToFloat(getArg(args, 1)))
		v.push(advplrt.Nil)
	case "SETDATE":
		n, err := pos()
		if err != nil {
			return err
		}
		d, err := v.callNat("DTOS", getArg(args, 1))
		if err != nil {
			return catchable(err)
		}
		ds := advplrt.ToString(d)
		if strings.TrimSpace(ds) == "" {
			ds = "        " // data vazia: oito espaços (medido)
		}
		st.params[n] = "'" + ds + "'"
		v.push(advplrt.Nil)
	case "SETIN":
		n, err := pos()
		if err != nil {
			return err
		}
		arr, isArr := getArg(args, 1).(*advplrt.ArrayValue)
		if !isArr {
			return advplrt.NewError(obj.ClassName + ":SetIn - o valor deve ser um array")
		}
		parts := make([]string, 0, len(arr.Elements))
		for _, e := range arr.Elements {
			if _, isStr := e.(*advplrt.StringValue); !isStr {
				return advplrt.NewError("argument error in function Len() on PROTECSQLSTRING")
			}
			parts = append(parts, l6Quote(advplrt.ToString(e), v.sqlBackslash()))
		}
		st.params[n] = strings.Join(parts, ",")
		v.push(advplrt.Nil)
	case "SETUNSAFE":
		n, err := pos()
		if err != nil {
			return err
		}
		st.params[n] = advplrt.ToString(getArg(args, 1))
		v.push(advplrt.Nil)
	case "GETFIXQUERY":
		v.push(advplrt.NewString(st.fix()))
	case "OPENALIAS":
		r, err := v.callNat("MPSYSOPENQUERY", advplrt.NewString(st.fix()), getArg(args, 0))
		if err != nil {
			return catchable(err)
		}
		v.push(r)
	case "EXECSCALAR":
		r, err := v.callNat("MPSYSEXECSCALAR", advplrt.NewString(st.fix()), getArg(args, 0))
		if err != nil {
			return catchable(err)
		}
		v.push(r)
	case "DESTROY":
		st.params = map[int]string{}
		v.push(advplrt.Nil)
	default:
		return advplrt.NewError("unknown method " + method + " on " + obj.ClassName)
	}
	return nil
}
