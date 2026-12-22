package vm

// Leva 5 — grupo datas: MesExtenso, MesAno, FirstDay, LastDate, DaySum/Sub,
// MonthSum/Sub, YearSum/Sub, DateDiffDay/Month/Year, Extenso, Modulo11 e
// utilitários (MsDate, AlwaysTrue/False, Transf, Replic).
// LASTDAY e FIRSTDATE já existem em protheus_leva3c_native.go e não são tocados.

import (
	"fmt"
	"math"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

var l5Meses = []string{"Janeiro", "Fevereiro", "Marco", "Abril", "Maio", "Junho",
	"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"} // ponytail: grafia "Marco" não confirmada na TDN (consulta indisponível); a medição só cobre Fevereiro.

// l5AddMonths soma meses ajustando o dia ao último do mês de destino.
func l5AddMonths(t time.Time, n int) time.Time {
	total := t.Year()*12 + int(t.Month()) - 1 + n
	y, m := total/12, time.Month(total%12+1)
	last := lastOfMonth(time.Date(y, m, 1, 0, 0, 0, 0, t.Location())).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return time.Date(y, m, day, 0, 0, 0, 0, t.Location())
}

// l5DayNum é o número de dias desde a época, ignorando horário e fuso.
func l5DayNum(t time.Time) int64 {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// l5Ordena devolve as duas datas em ordem crescente.
func l5Ordena(a, b time.Time) (time.Time, time.Time) {
	if l5DayNum(b) < l5DayNum(a) {
		return b, a
	}
	return a, b
}

// l5Extenso converte inteiro não negativo em palavras (sem moeda).
func l5Extenso(n int64) string {
	if n == 0 {
		return "ZERO"
	}
	unid := []string{"", "UM", "DOIS", "TRES", "QUATRO", "CINCO", "SEIS", "SETE", "OITO", "NOVE"}
	dez := []string{"DEZ", "ONZE", "DOZE", "TREZE", "QUATORZE", "QUINZE", "DEZESSEIS", "DEZESSETE", "DEZOITO", "DEZENOVE"}
	dezenas := []string{"", "", "VINTE", "TRINTA", "QUARENTA", "CINQUENTA", "SESSENTA", "SETENTA", "OITENTA", "NOVENTA"}
	cent := []string{"", "CENTO", "DUZENTOS", "TREZENTOS", "QUATROCENTOS", "QUINHENTOS", "SEISCENTOS", "SETECENTOS", "OITOCENTOS", "NOVECENTOS"}

	// centena converte 1..999 em partes separadas por " E ".
	centena := func(g int64) string {
		if g == 100 {
			return "CEM"
		}
		var p []string
		if c := g / 100; c > 0 {
			p = append(p, cent[c])
		}
		switch r := g % 100; {
		case r >= 10 && r < 20:
			p = append(p, dez[r-10])
		case r >= 20:
			p = append(p, dezenas[r/10])
			if r%10 > 0 {
				p = append(p, unid[r%10])
			}
		case r > 0:
			p = append(p, unid[r])
		}
		return strings.Join(p, " E ")
	}

	// grupos de 3 dígitos: 1=MIL, 2=MILHAO, 3=BILHAO, 4=TRILHAO.
	sing := []string{"", "MIL", "MILHAO", "BILHAO", "TRILHAO"}
	plur := []string{"", "MIL", "MILHOES", "BILHOES", "TRILHOES"}
	var b strings.Builder
	first := true
	for i := 4; i >= 0; i-- {
		div := int64(math.Pow(1000, float64(i)))
		g := (n / div) % 1000
		if g == 0 {
			continue
		}
		if !first {
			// " E " antes de um trecho até 100; ", " antes do resto maior.
			if n%(div*1000) <= 100 {
				b.WriteString(" E ")
			} else {
				b.WriteString(", ")
			}
		}
		first = false
		b.WriteString(centena(g))
		if i > 0 {
			b.WriteString(" ")
			if g == 1 && i >= 2 {
				b.WriteString(sing[i])
			} else {
				b.WriteString(plur[i])
			}
		}
	}
	return b.String()
}

func (v *VM) registerLeva5Datas(n map[string]nativeFn) {
	str := advplrt.NewString

	n["MESEXTENSO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := 0
		if t, ok := dateArg(args, 0); ok {
			m = int(t.Month())
		} else if x, ok := getArg(args, 0).(*advplrt.NumberValue); ok {
			m = int(x.Val)
		}
		if m < 1 || m > 12 {
			return str(" "), nil
		}
		return str(l5Meses[m-1]), nil
	}
	n["MESANO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return str(" "), nil
		}
		return str(t.Format("200601")), nil
	}
	n["FIRSTDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())), nil
	}
	n["LASTDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(lastOfMonth(t)), nil
	}
	n["DAYSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(t.AddDate(0, 0, int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["DAYSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(t.AddDate(0, 0, -int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["MONTHSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["MONTHSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, -int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["YEARSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, 12*int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["YEARSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, -12*int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	// DateDiff*: valor absoluto, independente da ordem das datas.
	n["DATEDIFFDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		d := l5DayNum(b) - l5DayNum(a)
		if d < 0 {
			d = -d
		}
		return advplrt.NewNumber(float64(d)), nil
	}
	// ponytail: não medido no Protheus — meses/anos completos entre as datas
	// (contagem pelo dia do mês/ano, sem fração); só o caso 20260101..20260215 foi medido.
	n["DATEDIFFMONTH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		a, b = l5Ordena(a, b)
		m := (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
		if b.Day() < a.Day() {
			m--
		}
		return advplrt.NewNumber(float64(m)), nil
	}
	// ponytail: não medido no Protheus — mesma regra de DateDiffMonth, em anos.
	n["DATEDIFFYEAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		a, b = l5Ordena(a, b)
		y := b.Year() - a.Year()
		if b.Month() < a.Month() || (b.Month() == a.Month() && b.Day() < a.Day()) {
			y--
		}
		return advplrt.NewNumber(float64(y)), nil
	}
	n["EXTENSO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// ponytail: não medido no Protheus — valor negativo ("MENOS") e
		// quantidade fracionada (lQuantidade) truncados na parte inteira.
		x := advplrt.ToFloat(getArg(args, 0))
		neg := x < 0
		total := int64(math.Round(math.Abs(x) * 100))
		inteiro, cents := total/100, total%100
		soQtd := advplrt.ToBool(getArg(args, 1))
		moeda := 1
		if len(args) > 2 {
			moeda = int(advplrt.ToFloat(args[2]))
		}
		var s string
		if soQtd {
			s = l5Extenso(inteiro)
		} else {
			// ponytail: não medido no Protheus — moedas além de 1 (REAL) e 2 (DOLAR) usam REAL.
			nomeInt, nomeIntPl, nomeCent := "REAL", "REAIS", "CENTAVO"
			if moeda == 2 {
				nomeInt, nomeIntPl = "DOLAR", "DOLARES"
			}
			plural := func(q int64, sing, pl string) string {
				if q == 1 {
					return sing
				}
				return pl
			}
			var parts []string
			if inteiro > 0 || cents == 0 {
				p := l5Extenso(inteiro) + " " + plural(inteiro, nomeInt, nomeIntPl)
				if moeda != 2 && inteiro == 1 {
					p = "UM REAL"
				}
				if inteiro > 0 && inteiro%1000000 == 0 {
					p = l5Extenso(inteiro) + " DE " + plural(inteiro, nomeInt, nomeIntPl)
				}
				parts = append(parts, p)
			}
			if cents > 0 {
				parts = append(parts, l5Extenso(cents)+" "+plural(cents, nomeCent, nomeCent+"S"))
			}
			s = strings.Join(parts, " E ")
		}
		if neg {
			s = "MENOS " + s
		}
		return str(" " + s), nil
	}
	n["MODULO11"] = func(args []advplrt.Value) (advplrt.Value, error) {
		num := advplrt.ToString(getArg(args, 0))
		soma, peso := 0, 2
		for i := len(num) - 1; i >= 0; i-- {
			c := num[i]
			if c < '0' || c > '9' {
				continue // ponytail: não medido no Protheus — caracteres não numéricos são ignorados.
			}
			soma += int(c-'0') * peso
			peso++
			if peso > 9 {
				peso = 2
			}
		}
		// ponytail: resto 0 ou 1 vira "0" (regra 10/11 -> 0 do Modulo 11); os 3 valores medidos batem.
		resto := soma % 11
		if resto <= 1 {
			return str("0"), nil
		}
		return str(fmt.Sprintf("%d", 11-resto)), nil
	}
	n["MSDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("DATE")
	}
	n["ALWAYSTRUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(true), nil
	}
	n["ALWAYSFALSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(false), nil
	}
	n["TRANSF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("TRANSFORM", args...)
	}
	n["REPLIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("REPLICATE", args...)
	}
}
