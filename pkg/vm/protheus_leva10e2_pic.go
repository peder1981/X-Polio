package vm

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Picture do Transform, regras medidas no AppServer 20.3.2.14 (leva 10, E2).

// l10e2Funcs separa "@E@Z 999" em funções ("EZ") e template ("999").
func l10e2Funcs(mask string) (string, string) {
	if !strings.HasPrefix(mask, "@") {
		return "", mask
	}
	i := strings.IndexByte(mask, ' ')
	if i < 0 {
		return strings.ToUpper(mask[1:]), ""
	}
	return strings.ToUpper(mask[1:i]), mask[i+1:]
}

func l10e2TrocaPontoVirgula(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '.':
			return ','
		case ',':
			return '.'
		}
		return r
	}, s)
}

func l10e2Branco(s string) string { return strings.Repeat(" ", len(s)) }

// l10e2TransNum: Transform de número.
func l10e2TransNum(x float64, mask string) string {
	funcs, tpl := l10e2Funcs(mask)
	x = l10e2Num15(x)
	europeu := strings.Contains(funcs, "E")
	zBranco := strings.Contains(funcs, "Z")
	if tpl == "" {
		s := l10e2CValToChar(x)
		if zBranco && x == 0 {
			return l10e2Branco(s)
		}
		if europeu {
			s = l10e2TrocaPontoVirgula(s)
		}
		return s
	}
	tpl = strings.TrimRight(tpl, " ")
	t := []byte(tpl)
	// zeros no início do template valem como dígito (medido "0999")
	primeiro := strings.IndexAny(tpl, "9#")
	if primeiro < 0 {
		return tpl
	}
	for i := 0; i < primeiro; i++ {
		if t[i] == '0' {
			t[i] = '9'
		}
	}
	dp := -1
	for i, c := range t {
		if c == '.' {
			dp = i
			break
		}
	}
	var intPos, decPos []int
	for i, c := range t {
		if dp >= 0 && i > dp {
			// depois do primeiro ".", tudo menos "," é posição de dígito
			// (medido: "9.999.999" estoura como "*.*******")
			if c == '9' || c == '#' || c == '.' {
				decPos = append(decPos, i)
			}
		} else if c == '9' || c == '#' {
			intPos = append(intPos, i)
		}
	}
	neg := x < 0
	ax := math.Abs(x)
	r := strconv.FormatFloat(ax, 'f', len(decPos), 64)
	ip, fp := r, ""
	if i := strings.IndexByte(r, '.'); i >= 0 {
		ip, fp = r[:i], r[i+1:]
	}
	if l10e2Zero(r) {
		neg = false
	}
	if len(ip) > len(intPos) {
		// vai-um do arredondamento: se a parte inteira sem ele cabe, ficam os
		// dígitos baixos (99999.999 em "99999.99" dá "    0.00")
		fl := strconv.FormatFloat(math.Floor(ax), 'f', 0, 64)
		if len(fl) <= len(intPos) && len(ip) == len(fl)+1 && len(intPos) > 0 {
			ip = strings.TrimLeft(ip[len(ip)-len(intPos):], "0")
			if ip == "" {
				ip = "0"
			}
		}
	}
	d := ip
	semInt := len(intPos) == 0
	if semInt {
		// sem posição inteira só cabe a parte inteira zero e os decimais saem
		// zerados (medido: Transform(0.75, ".99") = ".00")
		if math.Floor(ax) == 0 {
			d, fp = "", strings.Repeat("0", len(decPos))
		} else {
			d = "x"
		}
	}
	abre := strings.Contains(funcs, "(")
	abreCola := strings.Contains(funcs, ")")
	sinal := byte(0)
	if neg {
		sinal = '-'
	}
	estouro := len(d) > len(intPos)
	if !estouro && neg {
		if len(d) == len(intPos) {
			if ip == "0" && !abre && !abreCola {
				d = "" // "-.50": o zero cede o lugar ao sinal
			} else if ip == "0" {
				d = ""
			} else {
				estouro = true
			}
		}
	}
	out := make([]byte, len(t))
	copy(out, t)
	if estouro {
		for _, p := range intPos {
			out[p] = '*'
		}
		for _, p := range decPos {
			out[p] = '*'
		}
	} else {
		k := len(d) - 1
		for j := len(intPos) - 1; j >= 0; j-- {
			if k >= 0 {
				out[intPos[j]] = d[k]
				k--
			} else {
				out[intPos[j]] = ' '
			}
		}
		// sinal: primeira posição livre à esquerda do 1º dígito
		if sinal != 0 {
			lugar := len(intPos) - len(d) - 1
			if abre {
				lugar = 0
			}
			if lugar >= 0 {
				if abre || abreCola {
					out[intPos[lugar]] = '('
				} else {
					out[intPos[lugar]] = '-'
				}
			}
		}
		for j, p := range decPos {
			if j < len(fp) {
				out[p] = fp[j]
			}
		}
		// separadores de milhar: só com dígito à esquerda
		visto := false
		for i := range out {
			switch {
			case t[i] == '9' || t[i] == '#':
				if out[i] >= '0' && out[i] <= '9' {
					visto = true
				}
			case t[i] == ',' && (dp < 0 || i < dp):
				if !visto {
					out[i] = ' '
				}
			}
		}
	}
	res := string(out)
	if neg && !estouro && (abre || abreCola) {
		res += ")"
	}
	if zBranco && l10e2Zero(r) {
		return l10e2Branco(res)
	}
	if europeu {
		res = l10e2TrocaPontoVirgula(res)
	}
	return res
}

// l10e2TransTxt: Transform de texto (@! maiúsculas, @R insere os literais sem
// consumir texto, @Sn corta em n, sem @R o texto entra posição a posição).
func l10e2TransTxt(txt, mask string) string {
	funcs, tpl := l10e2Funcs(mask)
	out := txt
	if tpl != "" {
		out = l10e2PicTexto(txt, tpl, strings.Contains(funcs, "R"))
	}
	if strings.Contains(funcs, "!") {
		out = strings.ToUpper(out)
	}
	if i := strings.IndexByte(funcs, 'S'); i >= 0 {
		j := i + 1
		for j < len(funcs) && funcs[j] >= '0' && funcs[j] <= '9' {
			j++
		}
		if n, err := strconv.Atoi(funcs[i+1 : j]); err == nil && n >= 0 && n < len(out) {
			out = out[:n]
		}
	}
	return out
}

func l10e2PicTexto(txt, tpl string, sequencial bool) string {
	aceita := func(p, c byte) (byte, bool) {
		switch p {
		case '9':
			return c, c >= '0' && c <= '9'
		case '#':
			return c, (c >= '0' && c <= '9') || c == ' ' || c == '+' || c == '-'
		case 'A', 'a':
			return c, unicode.IsLetter(rune(c))
		case 'N', 'n':
			return c, unicode.IsLetter(rune(c)) || (c >= '0' && c <= '9')
		case '!':
			return byte(unicode.ToUpper(rune(c))), true
		case 'X', 'x', 'L', 'l', 'Y', 'y':
			return c, true
		}
		return 0, false
	}
	simbolo := func(p byte) bool { return strings.IndexByte("9#AaNn!XxLlYy", p) >= 0 }
	out := make([]byte, 0, len(tpl))
	j := 0
	for i := 0; i < len(tpl); i++ {
		p := tpl[i]
		if !simbolo(p) {
			out = append(out, p)
			if !sequencial {
				j++
			}
			continue
		}
		if sequencial {
			achou := false
			for j < len(txt) {
				c, ok := aceita(p, txt[j])
				j++
				if ok {
					out = append(out, c)
					achou = true
					break
				}
			}
			if !achou {
				out = append(out, ' ')
			}
			continue
		}
		if j < len(txt) {
			if c, ok := aceita(p, txt[j]); ok {
				out = append(out, c)
			} else {
				out = append(out, ' ')
			}
		} else {
			out = append(out, ' ')
		}
		j++
	}
	return string(out)
}
