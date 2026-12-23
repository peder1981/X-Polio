package vm

import (
	advplrt "github.com/advpl/compiler/pkg/runtime"
	"strconv"
	"strings"
	"time"
)

// l7Feriados são os feriados da tabela genérica 63 do SX5: X5_DESCRI começa
// com "DD/MM" (feriado anual) ou "DD/MM/AA" (só naquele ano). Registros cujo
// início não é data (ex.: "*USO RESERVADO LOCALIZACAO*") são ignorados.
type l7Feriados struct {
	anual map[[2]int]bool // {mês, dia}
	anoAA map[[3]int]bool // {ano, mês, dia}
}

func (f *l7Feriados) eFeriado(t time.Time) bool {
	if f == nil {
		return false
	}
	return f.anual[[2]int{int(t.Month()), t.Day()}] || f.anoAA[[3]int{t.Year(), int(t.Month()), t.Day()}]
}

func l7DigitosN(s string, n int) (int, bool) {
	if len(s) < n {
		return 0, false
	}
	for i := 0; i < n; i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	r, _ := strconv.Atoi(s[:n])
	return r, true
}

// l7ParseFeriado lê o início de X5_DESCRI. ok=false se não começa com data.
func l7ParseFeriado(d string) (ano, mes, dia int, ok bool) {
	d = strings.TrimLeft(d, " ")
	dia, ok1 := l7DigitosN(d, 2)
	if !ok1 || len(d) < 5 || d[2] != '/' {
		return 0, 0, 0, false
	}
	mes, ok2 := l7DigitosN(d[3:], 2)
	if !ok2 || mes < 1 || mes > 12 || dia < 1 || dia > 31 {
		return 0, 0, 0, false
	}
	if len(d) >= 8 && d[5] == '/' {
		if aa, ok3 := l7DigitosN(d[6:], 2); ok3 {
			if aa >= 80 {
				return 1900 + aa, mes, dia, true
			}
			return 2000 + aa, mes, dia, true
		}
	}
	return 0, mes, dia, true
}

// l7FeriadosSX5 lê (uma vez por empresa/filial/engine, no cache do
// dicionário) a tabela 63 do SX5. Sem SX5 ou com erro devolve nil: só fim de
// semana.
func (v *VM) l7FeriadosSX5() *l7Feriados {
	c := v.l6Cache()
	if c.feriados != nil {
		return c.feriados
	}
	f := &l7Feriados{anual: map[[2]int]bool{}, anoAA: map[[3]int]bool{}}
	c.feriados = f
	have := v.l4Cols("SX5")
	if !have["X5_TABELA"] || !have["X5_DESCRI"] {
		return f
	}
	q := "SELECT X5_DESCRI FROM SX5 WHERE RTRIM(X5_TABELA) = ?" + notDel(have)
	qa := []any{"63"}
	if have["X5_FILIAL"] {
		fil, err := v.callNat("XFILIAL", advplrt.NewString("SX5"))
		if err != nil {
			return f
		}
		cnd, a := sqlEqTrim("X5_FILIAL", strings.TrimSpace(advplrt.ToString(fil)))
		q += " AND " + cnd
		qa = append(qa, a...)
	}
	rows, err := v.l4Rows(q, qa...)
	if err != nil {
		return f
	}
	for _, r := range rows {
		ano, mes, dia, ok := l7ParseFeriado(rowGet(r, "X5_DESCRI"))
		switch {
		case !ok:
		case ano == 0:
			f.anual[[2]int{mes, dia}] = true
		default:
			f.anoAA[[3]int{ano, mes, dia}] = true
		}
	}
	return f
}
