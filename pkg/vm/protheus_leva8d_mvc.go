package vm

import (
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 8d: métodos do FWFormGridModel/FWFormFieldsModel que faltavam.

type mvcSubL8d struct {
	unique     []string // SetUniqueLine
	maxLine    int      // SetMaxLine
	onlyQuery  bool     // SetOnlyQuery: não grava
	delAllLine bool     // SetDelAllLine
	noCopy     []string // SetFldNoCopy
	filtro     string   // SetLoadFilter, já em SQL
}

// mvcSubSemEfeito: legítimos sem efeito fora da tela.
var mvcSubSemEfeito = metodos("SetUseOldGrid")

// l8dMvcSub: ok=false quando o método não é daqui.
func (v *VM) l8dMvcSub(s *mvcSub, method string, args []advplrt.Value) (bool, error) {
	nil0 := func() (bool, error) { return true, v.push(advplrt.Nil) }
	switch method {
	case "SETFLDNOCOPY":
		// Campos que a operação de cópia não leva (a cópia ainda não existe
		// no X-Polio: a lista fica guardada).
		s.l8d.noCopy = strs(getArg(args, 0))
		return nil0()
	case "SETLPRE":
		s.bLinePre = getArg(args, 0)
		return nil0()
	case "SETLPOST":
		s.bLinePost = getArg(args, 0)
		return nil0()
	case "SETONLYQUERY":
		s.l8d.onlyQuery = len(args) == 0 || advplrt.IsNil(getArg(args, 0)) || advplrt.ToBool(getArg(args, 0))
		return nil0()
	}
	if !s.Grid {
		return false, nil
	}
	switch method {
	case "SETUNIQUELINE":
		s.l8d.unique = nil
		for _, c := range strs(getArg(args, 0)) {
			if c = strings.TrimSpace(c); c != "" {
				s.l8d.unique = append(s.l8d.unique, c)
			}
		}
		return nil0()
	case "SETMAXLINE":
		s.l8d.maxLine = int(advplrt.ToFloat(getArg(args, 0)))
		return nil0()
	case "SETDELALLLINE":
		s.l8d.delAllLine = len(args) == 0 || advplrt.ToBool(getArg(args, 0))
		return nil0()
	case "SETLOADFILTER":
		f, err := s.l8dMontaFiltro(getArg(args, 0), getArgString(args, 1, ""))
		if err != nil {
			return true, err
		}
		s.l8d.filtro = f
		return nil0()
	case "CANCLEARDATA":
		m := s.model
		return true, v.push(advplrt.NewBool(m.Active && m.Op != mvcOpView && m.Op != mvcOpDelete && !s.OnlyView))
	case "CLEARDATA":
		// ClearData([lInit], [lBlankLine]): tira todas as linhas do grid;
		// com lBlankLine, deixa uma linha em branco.
		s.Lines, s.Cur = nil, 0
		if advplrt.ToBool(getArg(args, 1)) {
			l := s.blankLine()
			s.Lines = append(s.Lines, l)
			if err := v.mvcRunInits(s, l, true); err != nil {
				return true, err
			}
		}
		return nil0()
	case "ISEMPTY":
		vivas := 0
		vazia := true
		for _, l := range s.Lines {
			if l.Deleted {
				continue
			}
			vivas++
			if !l.Inserted || len(l.Upd) > 0 {
				vazia = false
			}
		}
		return true, v.push(advplrt.NewBool(vivas == 0 || (vivas == 1 && vazia)))
	}
	if mvcSubSemEfeito[method] {
		return nil0()
	}
	return false, nil
}

// l8dLinhaRepetida: com SetUniqueLine, a linha viva i não pode repetir os
// valores dos campos em outra linha viva anterior.
func (s *mvcSub) l8dLinhaRepetida(i int) string {
	if len(s.l8d.unique) == 0 {
		return ""
	}
	chave := func(l *mvcLine) string {
		var b strings.Builder
		for _, c := range s.l8d.unique {
			if f := s.St.field(c); f != nil {
				b.WriteString(strings.TrimRight(advplrt.ToString(l.Vals[f.ID]), " "))
			}
			b.WriteByte(0)
		}
		return b.String()
	}
	k := chave(s.Lines[i])
	for j := 0; j < i; j++ {
		if !s.Lines[j].Deleted && chave(s.Lines[j]) == k {
			return fmt.Sprintf("%s: linha %d repete a linha %d nos campos %s", s.ID, i+1, j+1, strings.Join(s.l8d.unique, ", "))
		}
	}
	return ""
}

// Operadores de MVC_LOADFILTER_* (fwmvcdef.ch).
var mvcLoadFilterOps = map[int]string{1: "=", 2: "<>", 3: "<", 4: "<=", 5: ">", 6: ">="}

// l8dMontaFiltro traduz SetLoadFilter(aLoadFilter, cLoadFilter) para SQL.
// aLoadFilter: {{cCampo, cValor, nOperador}}, com cValor já em SQL (ex.:
// "'S'"), como no Protheus; cLoadFilter: expressão SQL acrescentada com AND.
func (s *mvcSub) l8dMontaFiltro(a advplrt.Value, expr string) (string, error) {
	var partes []string
	if arr, ok := a.(*advplrt.ArrayValue); ok {
		for _, e := range arr.Elements {
			it, ok := e.(*advplrt.ArrayValue)
			if !ok || len(it.Elements) < 2 {
				continue
			}
			campo := strings.TrimSpace(advplrt.ToString(it.Elements[0]))
			f := s.St.field(campo)
			if f == nil || !identRe.MatchString(f.ID) {
				return "", fmt.Errorf("%s:SetLoadFilter: campo %q não existe na estrutura", s.ID, campo)
			}
			val := strings.TrimSpace(advplrt.ToString(it.Elements[1]))
			op := 1
			if len(it.Elements) > 2 && !advplrt.IsNil(it.Elements[2]) {
				op = int(advplrt.ToFloat(it.Elements[2]))
			}
			switch op {
			case 7, 8: // contém / não contém: valor literal entre aspas
				lit := strings.Trim(val, "'")
				if strings.ContainsAny(lit, "'%_") {
					return "", fmt.Errorf("%s:SetLoadFilter: valor %q inválido para contém", s.ID, val)
				}
				neg := ""
				if op == 8 {
					neg = "NOT "
				}
				partes = append(partes, f.ID+" "+neg+"LIKE '%"+lit+"%'")
			case 9, 10: // está contido em uma lista
				lista := strings.TrimSuffix(strings.TrimPrefix(val, "("), ")")
				neg := ""
				if op == 10 {
					neg = "NOT "
				}
				partes = append(partes, f.ID+" "+neg+"IN ("+lista+")")
			default:
				sinal, ok := mvcLoadFilterOps[op]
				if !ok {
					return "", fmt.Errorf("%s:SetLoadFilter: operador %d desconhecido", s.ID, op)
				}
				partes = append(partes, f.ID+" "+sinal+" "+val)
			}
		}
	}
	if e := strings.TrimSpace(expr); e != "" {
		partes = append(partes, "("+e+")")
	}
	if len(partes) == 0 {
		return "", nil
	}
	return strings.Join(partes, " AND "), nil
}

func (s *mvcSub) l8dFiltroCarga() string {
	if s.l8d.filtro == "" {
		return ""
	}
	return " AND " + s.l8d.filtro
}
