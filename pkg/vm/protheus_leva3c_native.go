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
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 3c: parâmetros SX6, processamento com régua, CriaVar e utilitários.

// sx6Get lê o parâmetro: a linha da filial da sessão vence a compartilhada.
// ok=false: parâmetro (ou o SX6) não existe.
func (v *VM) sx6Get(par string) (advplrt.Value, bool, error) {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil, false, nil
	}
	have := tableCols(eng, "SX6")
	if !have["X6_VAR"] || !have["X6_CONTEUD"] {
		return nil, false, nil
	}
	sel, where := "X6_CONTEUD", "RTRIM(X6_VAR) = ?"
	if have["X6_TIPO"] {
		sel += ", X6_TIPO"
	}
	if have["X6_FIL"] {
		sel += ", X6_FIL"
	}
	if have["D_E_L_E_T_"] {
		where += " AND D_E_L_E_T_ = ' '"
	}
	rows, err := eng.QueryRows("SELECT "+sel+" FROM SX6 WHERE "+where, strings.ToUpper(strings.TrimSpace(par)))
	if err != nil {
		return nil, false, fmt.Errorf("SX6 %s: %w", par, err)
	}
	var row map[string]string
	for _, r := range rows {
		fil := strings.TrimSpace(rowGet(r, "X6_FIL"))
		if fil == strings.TrimSpace(v.filialAtiva) && fil != "" {
			row = r
			break
		}
		if fil == "" && row == nil {
			row = r
		}
	}
	if row == nil {
		return nil, false, nil
	}
	cont := rowGet(row, "X6_CONTEUD")
	switch strings.ToUpper(strings.TrimSpace(rowGet(row, "X6_TIPO"))) {
	case "N":
		n, err := parseNum(cont)
		if err != nil {
			return nil, false, fmt.Errorf("SX6 %s: conteúdo numérico inválido %q", par, cont)
		}
		return advplrt.NewNumber(n), true, nil
	case "L":
		c := strings.ToUpper(strings.TrimSpace(cont))
		return advplrt.NewBool(c == ".T." || c == "T" || c == "S"), true, nil
	case "D":
		c := strings.TrimSpace(cont)
		if t, err := time.Parse("20060102", c); err == nil {
			return advplrt.NewDate(t), true, nil
		}
		d, err := parseDate(c)
		if err != nil {
			return nil, false, fmt.Errorf("SX6 %s: data inválida %q", par, cont)
		}
		return d, true, nil
	}
	return advplrt.NewString(strings.TrimRight(cont, " ")), true, nil
}

func (v *VM) sx6Put(par string, x advplrt.Value) (bool, error) {
	if _, ok, err := v.sx6Get(par); err != nil || !ok {
		return false, err
	}
	eng, _ := v.tcSQLEngine()
	cont := valueText(x)
	if d, ok := x.(*advplrt.DateValue); ok && !d.Val.IsZero() {
		cont = d.Val.Format("20060102")
	} else if b, ok := x.(*advplrt.BoolValue); ok {
		cont = ".F."
		if advplrt.ToBool(b) {
			cont = ".T."
		}
	}
	where := "RTRIM(X6_VAR) = ?"
	args := []any{cont, strings.ToUpper(strings.TrimSpace(par))}
	if tableCols(eng, "SX6")["X6_FIL"] {
		// grava na linha que o GetMV lê: a da filial, se existir
		// No Oracle RTRIM(' ') e o bind '' são NULL: compara pela filial
		// com '*' no lugar da compartilhada (NULLIF/COALESCE valem nos 4 bancos).
		filCmp := "COALESCE(NULLIF(RTRIM(X6_FIL), ''), '*') = ?"
		fil := strings.TrimSpace(v.filialAtiva)
		if fil == "" {
			fil = "*"
		}
		rows, err := eng.QueryRows("SELECT X6_VAR FROM SX6 WHERE RTRIM(X6_VAR) = ? AND "+filCmp, args[1], fil)
		if err != nil {
			return false, err
		}
		if len(rows) == 0 {
			fil = "*"
		}
		where += " AND " + filCmp
		args = append(args, fil)
	}
	if err := eng.Exec("UPDATE SX6 SET X6_CONTEUD = ? WHERE "+where, args...); err != nil {
		return false, fmt.Errorf("PutMV %s: %w", par, err)
	}
	return true, nil
}

// msProc é o estado do MsNewProcess.
type msProc struct{ action advplrt.Value }

func (v *VM) callMsNewProcessMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	p, ok := obj.Native.(*msProc)
	if !ok {
		return fmt.Errorf("MsNewProcess: objeto sem estado interno")
	}
	switch method {
	case "NEW":
		p.action = getArg(args, 0)
		v.push(obj)
	case "ACTIVATE":
		if isBlock(p.action) {
			if _, err := v.callBlockSync(p.action, advplrt.False); err != nil {
				return err
			}
		}
		v.push(advplrt.Nil)
	default: // SetRegua1/2, IncRegua1/2: régua sem efeito fora da tela
		return v.semEfeito(obj, method, msNewProcSemEfeito)
	}
	return nil
}

func ftReadLine(f *os.File, pos int64) (string, int64) {
	buf := make([]byte, 0, 256)
	chunk := make([]byte, 4096)
	for {
		n, err := f.ReadAt(chunk, pos+int64(len(buf)))
		if i := strings.IndexByte(string(chunk[:n]), '\n'); i >= 0 {
			buf = append(buf, chunk[:i]...)
			return strings.TrimSuffix(string(buf), "\r"), pos + int64(len(buf)) + 1
		}
		buf = append(buf, chunk[:n]...)
		if err != nil || n == 0 {
			return strings.TrimSuffix(string(buf), "\r"), pos + int64(len(buf))
		}
	}
}

func lastOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location())
}

func dateArg(args []advplrt.Value, i int) (time.Time, bool) {
	if d, ok := getArg(args, i).(*advplrt.DateValue); ok && !d.Val.IsZero() {
		return d.Val, true
	}
	return time.Time{}, false
}

func (v *VM) registerLeva3cNatives(n map[string]nativeFn) {
	str := advplrt.NewString

	// --- parâmetros (SX6) ---
	// GetMV(cPar, [lConsulta], [xDefault]): lConsulta devolve se existe.
	n["GETMV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		par := getArgString(args, 0, "")
		x, ok, err := v.sx6Get(par)
		if err != nil {
			return advplrt.Nil, err
		}
		if advplrt.ToBool(getArg(args, 1)) {
			return advplrt.NewBool(ok), nil
		}
		if ok {
			return x, nil
		}
		if d := getArg(args, 2); !advplrt.IsNil(d) {
			return d, nil
		}
		return advplrt.Nil, advplrt.NewError("GetMV: parâmetro " + strings.TrimSpace(par) + " não encontrado no SX6")
	}
	// SuperGetMV(cPar, lHelp, xDefault, cFilial) / GetNewPar(cPar, xDefault, cFilial)
	param := func(def int) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			x, ok, err := v.sx6Get(getArgString(args, 0, ""))
			if err != nil || !ok {
				return getArg(args, def), err
			}
			return x, nil
		}
	}
	n["SUPERGETMV"] = param(2)
	n["GETNEWPAR"] = param(1)
	n["PUTMV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ok, err := v.sx6Put(getArgString(args, 0, ""), getArg(args, 1))
		return advplrt.NewBool(ok), err
	}
	// FWCodFil: a filial aberta (cFilAnt, do RpcSetEnv/PREPARE ENVIRONMENT);
	// sem ela, a filial ativa da forma própria do X-Polio.
	n["FWCODFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if f, ok := v.dynEnv["CFILANT"]; ok && advplrt.ToString(f) != "" {
			return str(advplrt.ToString(f)), nil
		}
		return str(v.filialAtiva), nil
	}

	// --- processamento com régua: o bloco roda; a régua só existe na tela ---
	runAction := func(args []advplrt.Value) (advplrt.Value, error) {
		if isBlock(getArg(args, 0)) {
			if _, err := v.callBlockSync(getArg(args, 0), advplrt.False); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}
	n["PROCESSA"] = runAction
	n["RPTSTATUS"] = runAction
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	for _, f := range []string{"INCPROC", "INCREGUA", "SETREGUA"} {
		n[f] = nada
	}
	n["MSNEWPROCESS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		obj := advplrt.NewObject("MsNewProcess", nil)
		obj.Native = &msProc{action: getArg(args, 0)}
		return obj, nil
	}

	// --- dicionário ---
	// CriaVar(cCampo, [lIniPad=.T.]) -> valor vazio do campo (SX3), ou o
	// inicializador padrão X3_RELACAO.
	n["CRIAVAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		campo := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		tipo := v.sx3Value(campo, "X3_TIPO")
		if tipo == "" {
			return advplrt.Nil, advplrt.NewError("CriaVar: campo " + campo + " não encontrado no SX3")
		}
		tam, _ := strconv.Atoi(strings.TrimSpace(v.sx3Value(campo, "X3_TAMANHO")))
		var x advplrt.Value
		switch strings.TrimSpace(tipo) {
		case "N":
			x = advplrt.NewNumber(0)
		case "D":
			x = advplrt.NewDate(time.Time{})
		case "L":
			x = advplrt.False
		default:
			x = str(strings.Repeat(" ", tam))
		}
		if a := getArg(args, 1); advplrt.IsNil(a) || advplrt.ToBool(a) {
			if rel := strings.TrimSpace(v.sx3Value(campo, "X3_RELACAO")); rel != "" {
				b, err := v.evalMacroString("{|| " + rel + " }")
				if err != nil {
					return advplrt.Nil, fmt.Errorf("CriaVar %s: X3_RELACAO %q: %w", campo, rel, err)
				}
				r, err := v.callBlockSync(b)
				if err != nil {
					return advplrt.Nil, err
				}
				if s, ok := r.(*advplrt.StringValue); ok && tam > 0 {
					t := []rune(advplrt.ToString(s))
					if len(t) < tam {
						return str(string(t) + strings.Repeat(" ", tam-len(t))), nil
					}
					return str(string(t[:tam])), nil
				}
				x = r
			}
		}
		return x, nil
	}

	// --- usuário e ambiente ---
	n["FWISADMIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		u := getArgString(args, 0, "")
		if strings.TrimSpace(u) == "" {
			r, _ := n["RETCODUSR"](nil)
			u = advplrt.ToString(r)
		}
		return advplrt.NewBool(strings.TrimSpace(u) == "000000"), nil
	}
	n["USRFULLNAME"] = func(args []advplrt.Value) (advplrt.Value, error) { return n["USRRETNAME"](args) }
	n["USRRETMAIL"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(""), nil }
	n["THREADID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(float64(os.Getpid())), nil
	}
	// ponytail: extensão do índice do RDD; o X-Polio não cria arquivo de
	// índice, o valor só compõe nomes para FErase.
	n["ORDBAGEXT"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(".cdx"), nil }

	// --- texto, cor e data ---
	n["RGB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, g, b := advplrt.ToFloat(getArg(args, 0)), advplrt.ToFloat(getArg(args, 1)), advplrt.ToFloat(getArg(args, 2))
		return advplrt.NewNumber(r + g*256 + b*65536), nil
	}
	n["CAPITAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		rs := []rune(strings.ToLower(getArgString(args, 0, "")))
		for i := range rs {
			if i == 0 || !unicode.IsLetter(rs[i-1]) {
				rs[i] = unicode.ToUpper(rs[i])
			}
		}
		return str(string(rs)), nil
	}
	n["FWNOACCENT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var b strings.Builder
		for _, r := range norm.NFD.String(getArgString(args, 0, "")) {
			if !unicode.Is(unicode.Mn, r) {
				b.WriteRune(r)
			}
		}
		return str(b.String()), nil
	}
	// MemoLine(cTexto, [nTam=79], [nLinha=1]) -> linha nLinha do texto
	// quebrado em nTam colunas (por palavra), completada com espaços.
	n["MEMOLINE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		tam, lin := 79, 1
		if x := getArg(args, 1); !advplrt.IsNil(x) {
			tam = int(advplrt.ToFloat(x))
		}
		if x := getArg(args, 2); !advplrt.IsNil(x) {
			lin = int(advplrt.ToFloat(x))
		}
		linhas := memoWrap(getArgString(args, 0, ""), tam)
		l := ""
		if lin >= 1 && lin <= len(linhas) {
			l = linhas[lin-1]
		}
		if r := []rune(l); len(r) < tam {
			l += strings.Repeat(" ", tam-len(r))
		}
		return str(l), nil
	}
	n["LASTDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(lastOfMonth(t)), nil
	}
	n["FIRSTDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())), nil
	}
	// DataValida(dData, [lProxima=.T.]) -> dia útil: pula fim de semana e os
	// feriados da tabela 63 do SX5 (sem SX5 disponível, só fim de semana).
	n["DATAVALIDA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return getArg(args, 0), nil
		}
		passo := 1
		if x := getArg(args, 1); !advplrt.IsNil(x) && !advplrt.ToBool(x) {
			passo = -1
		}
		fer := v.l7FeriadosSX5()
		for i := 0; i < 3660 && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || fer.eFeriado(t)); i++ {
			t = t.AddDate(0, 0, passo)
		}
		return advplrt.NewDate(t), nil
	}

	// SplitPath(cCaminho, @cDrive, @cDir, @cNome, @cExt), com \ ou /.
	n["SPLITPATH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := getArgString(args, 0, "")
		drive := ""
		if len(p) >= 2 && p[1] == ':' {
			drive, p = p[:2], p[2:]
		}
		dir, nome := "", p
		if i := strings.LastIndexAny(p, `\/`); i >= 0 {
			dir, nome = p[:i+1], p[i+1:]
		}
		ext := ""
		if i := strings.LastIndex(nome, "."); i > 0 {
			nome, ext = nome[:i], nome[i:]
		}
		for i, x := range []string{drive, dir, nome, ext} {
			v.gravaRefArg(i+1, str(x))
		}
		return advplrt.Nil, nil
	}

	// --- arquivo texto (FT_F*) ---
	n["FT_FREADLN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ftMu.Lock()
		defer ftMu.Unlock()
		if ftCurrent == nil {
			return str(""), nil
		}
		l, _ := ftReadLine(ftCurrent.file, ftCurrent.pos)
		return str(l), nil
	}
	n["FT_FSKIP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ftMu.Lock()
		defer ftMu.Unlock()
		if ftCurrent == nil {
			return advplrt.Nil, nil
		}
		qtd := 1
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			qtd = int(advplrt.ToFloat(x))
		}
		for i := 0; i < qtd; i++ {
			_, ftCurrent.pos = ftReadLine(ftCurrent.file, ftCurrent.pos)
		}
		return advplrt.Nil, nil
	}
	n["FT_FGOTOP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ftMu.Lock()
		if ftCurrent != nil {
			ftCurrent.pos = 0
		}
		ftMu.Unlock()
		return advplrt.Nil, nil
	}
	n["FT_FLASTREC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ftMu.Lock()
		defer ftMu.Unlock()
		if ftCurrent == nil {
			return advplrt.NewNumber(0), nil
		}
		b, err := io.ReadAll(io.NewSectionReader(ftCurrent.file, 0, 1<<62))
		if err != nil {
			return advplrt.Nil, err
		}
		c := strings.Count(string(b), "\n")
		if len(b) > 0 && b[len(b)-1] != '\n' {
			c++
		}
		return advplrt.NewNumber(float64(c)), nil
	}

	// VarInfo(cNome, xValor, [nMargem], [lHtml], [lEcho=.T.]) -> descrição
	// da variável. ponytail: formato aproximado do Protheus (uso é depuração).
	n["VARINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var b strings.Builder
		varInfo(&b, getArgString(args, 0, ""), getArg(args, 1), int(advplrt.ToFloat(getArg(args, 2))))
		if e := getArg(args, 4); advplrt.IsNil(e) || advplrt.ToBool(e) {
			if _, err := n["CONOUT"]([]advplrt.Value{str(strings.TrimRight(b.String(), "\n"))}); err != nil {
				return advplrt.Nil, err
			}
		}
		return str(b.String()), nil
	}
}

func memoWrap(txt string, tam int) []string {
	var out []string
	for _, par := range strings.Split(strings.ReplaceAll(txt, "\r\n", "\n"), "\n") {
		linha := ""
		for _, w := range strings.Fields(par) {
			switch {
			case linha == "":
				linha = w
			case len([]rune(linha))+1+len([]rune(w)) <= tam:
				linha += " " + w
			default:
				out = append(out, linha)
				linha = w
			}
			for tam > 0 && len([]rune(linha)) > tam {
				r := []rune(linha)
				out = append(out, string(r[:tam]))
				linha = string(r[tam:])
			}
		}
		out = append(out, linha)
	}
	return out
}

func varInfo(b *strings.Builder, nome string, x advplrt.Value, margem int) {
	pad := strings.Repeat(" ", margem)
	if a, ok := x.(*advplrt.ArrayValue); ok {
		fmt.Fprintf(b, "%s-> %s (A) [%d]\n", pad, nome, len(a.Elements))
		for i, e := range a.Elements {
			varInfo(b, fmt.Sprintf("%s[%d]", nome, i+1), e, margem+5)
		}
		return
	}
	fmt.Fprintf(b, "%s-> %s (%s) [%s]\n", pad, nome, x.Type(), valueText(x))
}
