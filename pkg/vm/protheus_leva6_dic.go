package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo dic: dicionário (SX1..SX9, SIX, SXG), parâmetros MV,
// perguntas, help e gatilhos. Valores de referência medidos no Protheus real.

// l6CalcTab: largura em pixels de n caracteres (CalcFieldSize), medida de 0 a
// 59; acima disso a regra é 3,4 px por caractere (60 -> 204, 255 -> 867).
var l6CalcTab = [60]int{0, 4, 8, 12, 16, 19, 22, 26, 30, 34, 36, 39, 43, 46, 50, 52, 56, 59, 63, 66,
	72, 75, 79, 82, 86, 90, 93, 97, 100, 104, 108, 111, 115, 118, 122, 119, 122, 125, 129, 132,
	136, 139, 142, 146, 149, 153, 156, 159, 163, 166, 170, 173, 176, 180, 183, 187, 190, 193, 197, 200}

func l6Width(n int) int {
	if n <= 0 {
		return 0
	}
	if n < len(l6CalcTab) {
		return l6CalcTab[n]
	}
	return n * 34 / 10
}

// l6Arg devolve o argumento sem a referência (@var).
func l6Arg(args []advplrt.Value, i int) advplrt.Value {
	return advplrt.Deref(getArg(args, i))
}

func l6IsStr(x advplrt.Value) bool {
	_, ok := x.(*advplrt.StringValue)
	return ok
}

func l6IsNum(x advplrt.Value) bool {
	_, ok := x.(*advplrt.NumberValue)
	return ok
}

func l6Bool(b bool) advplrt.Value { return advplrt.NewBool(b) }

// l6X3Row lê uma coluna do SX3 pelo nome exato do campo (sem maiúscula
// automática: o Protheus distingue). ok=false: campo ou coluna inexistente.
func (v *VM) l6X3Row(campo string, cols ...string) (map[string]string, bool) {
	have := v.l4Cols("SX3")
	if !have["X3_CAMPO"] || strings.TrimRight(campo, " ") == "" {
		return nil, false
	}
	var sel []string
	for _, c := range cols {
		if have[c] {
			sel = append(sel, c)
		}
	}
	if len(sel) == 0 {
		return nil, false
	}
	rows, err := v.l4Rows("SELECT "+strings.Join(sel, ", ")+" FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have), strings.TrimRight(campo, " "))
	if err != nil || len(rows) == 0 {
		return nil, false
	}
	return rows[0], true
}

// l6ObrigReserv: o campo é obrigatório quando a 7ª posição do X3_RESERV está
// marcada; sem a coluna, vale o X3_OBRIGAT preenchido.
func l6Obrigat(r map[string]string) bool {
	if res := rowGet(r, "X3_RESERV"); res != "" {
		return len(res) >= 7 && res[6] != ' '
	}
	return strings.TrimSpace(rowGet(r, "X3_OBRIGAT")) != ""
}

// l6UsoMarcado repete a regra do X3Uso: o campo é usado se o último grupo do
// X3_USADO tem alguma posição marcada.
func l6UsoMarcado(u string) bool {
	if len(u) >= 120 {
		return strings.TrimSpace(u[113:120]) != ""
	}
	return strings.TrimSpace(u) != ""
}

type l6BoxItem struct{ raw, key, desc string }

func (v *VM) l6RetSx3Box(args []advplrt.Value) (advplrt.Value, error) {
	cbox := l6Arg(args, 0)
	tam := l6Arg(args, 3)
	if !l6IsStr(cbox) || !l6IsNum(tam) || strings.TrimSpace(advplrt.ToString(cbox)) == "" {
		return advplrt.Nil, l4Err("RetSX3Box: X3_CBOX e tamanho da chave são obrigatórios")
	}
	nTam := int(advplrt.ToFloat(tam))
	var items []l6BoxItem
	maxRaw, maxDesc := 0, 0
	for _, p := range strings.Split(advplrt.ToString(cbox), ";") {
		if strings.TrimSpace(p) == "" {
			continue
		}
		it := l6BoxItem{raw: strings.TrimRight(p, " ")}
		if i := strings.Index(p, "="); i >= 0 {
			it.key, it.desc = strings.TrimSpace(p[:i]), strings.TrimSpace(p[i+1:])
		} else {
			it.desc = strings.TrimSpace(p)
		}
		if len(it.raw) > maxRaw {
			maxRaw = len(it.raw)
		}
		if len(it.desc) > maxDesc {
			maxDesc = len(it.desc)
		}
		items = append(items, it)
	}
	fit := func(s string, n int) string {
		if n <= 0 {
			return ""
		}
		if len(s) > n {
			return s[:n]
		}
		return s + strings.Repeat(" ", n-len(s))
	}
	out := make([]advplrt.Value, 0, len(items)+1)
	for _, it := range items {
		out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(it.raw),
			advplrt.NewString(fit(it.key, nTam)), advplrt.NewString(fit(it.desc, maxDesc))}))
	}
	out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(strings.Repeat(" ", maxRaw)),
		advplrt.NewString(strings.Repeat(" ", max(nTam, 0))), advplrt.NewString(strings.Repeat(" ", maxDesc))}))
	v.gravaRefArg(1, advplrt.NewNumber(float64(len(out))))
	v.gravaRefArg(2, advplrt.NewNumber(float64(maxRaw)))
	return advplrt.NewArray(out), nil
}

// l6CalcField: largura em pixels do campo (CalcFieldSize).
func l6CalcField(tipo string, tam int, pic, titulo string) int {
	var w int
	switch tipo {
	case "C":
		w = l6Width(tam)
	case "N":
		w = l6Width(tam + 1)
	case "D":
		w = l6Width(11)
	default:
		return 16
	}
	if tipo == "C" || tipo == "N" {
		p := pic
		if strings.HasPrefix(p, "@") {
			if i := strings.Index(p, " "); i >= 0 {
				p = p[i+1:]
			} else {
				p = ""
			}
		}
		if p = strings.TrimRight(p, " "); p != "" {
			w = l6Width(len(p))
		}
	}
	if t := l6Width(len(titulo)); t > w {
		w = t
	}
	return w
}

func (v *VM) registerLeva6Dic(n map[string]nativeFn) {
	str := advplrt.NewString
	num := func(f int) advplrt.Value { return advplrt.NewNumber(float64(f)) }

	n["RETSX3BOX"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.l6RetSx3Box(args) }
	n["CALCFIELDSIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		tam := 0
		if l6IsNum(l6Arg(args, 1)) {
			tam = int(advplrt.ToFloat(l6Arg(args, 1)))
		}
		return num(l6CalcField(getArgString(args, 0, ""), tam, getArgString(args, 3, ""), getArgString(args, 4, ""))), nil
	}

	// FWTamSX3(cCampo) -> {tamanho, decimais, tipo}; campo inexistente -> {}.
	n["FWTAMSX3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := l6Arg(args, 0)
		if !l6IsStr(c) {
			return advplrt.Nil, l4Err("FWTamSX3: nome do campo inválido")
		}
		r, ok := v.l6X3Row(strings.ToUpper(advplrt.ToString(c)), "X3_TAMANHO", "X3_DECIMAL", "X3_TIPO")
		if !ok {
			return advplrt.NewArray(nil), nil
		}
		return advplrt.NewArray([]advplrt.Value{num(int(l4Num(rowGet(r, "X3_TAMANHO")))), num(int(l4Num(rowGet(r, "X3_DECIMAL")))),
			str(strings.TrimSpace(rowGet(r, "X3_TIPO")))}), nil
	}

	// TamSXG(cGrupo) -> {tamanho, picture, tamanho mínimo, tamanho máximo}.
	// A busca é aproximada (primeiro grupo >= chave de 3 posições).
	n["TAMSXG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g := l6Arg(args, 0)
		if !l6IsStr(g) {
			return advplrt.Nil, l4Err("TamSXG: grupo inválido")
		}
		have := v.l4Cols("SXG")
		if !have["XG_GRUPO"] {
			return advplrt.Nil, l4Err("TamSXG: tabela SXG não encontrada")
		}
		key := padR(advplrt.ToString(g), 3)
		key += strings.Repeat(" ", 3-len(key))
		rows, err := v.l4Rows("SELECT XG_GRUPO, XG_SIZE, XG_PICTURE, XG_SIZEMIN, XG_SIZEMAX FROM SXG WHERE XG_GRUPO >= ?"+notDel(have)+" ORDER BY XG_GRUPO", key)
		if err != nil {
			return advplrt.Nil, l4Err("TamSXG: %w", err)
		}
		if len(rows) == 0 {
			return advplrt.Nil, l4Err("TamSXG: grupo %s não encontrado", strings.TrimSpace(key))
		}
		r := rows[0]
		return advplrt.NewArray([]advplrt.Value{num(int(l4Num(rowGet(r, "XG_SIZE")))), str(padR(rowGet(r, "XG_PICTURE"), 45) + strings.Repeat(" ", 45-len(padR(rowGet(r, "XG_PICTURE"), 45)))),
			num(int(l4Num(rowGet(r, "XG_SIZEMIN")))), num(int(l4Num(rowGet(r, "XG_SIZEMAX"))))}), nil
	}

	// PrefixoCpo(cAlias): "SA1" -> "A1"; demais ficam como estão. Sem
	// argumento, usa o alias corrente.
	n["PREFIXOCPO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := strings.TrimRight(getArgString(args, 0, ""), " ")
		if len(args) == 0 || advplrt.IsNil(l6Arg(args, 0)) {
			r, err := v.callNat("ALIAS")
			if err != nil {
				return advplrt.Nil, err
			}
			a = strings.TrimSpace(advplrt.ToString(r))
		}
		if len(a) == 3 && a[0] == 'S' {
			a = a[1:]
		}
		return str(a), nil
	}

	// X3Obrigat(cCampo): campo obrigatório no dicionário. Nome com a caixa exata.
	n["X3OBRIGAT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := l6Arg(args, 0)
		if !l6IsStr(c) {
			return advplrt.Nil, l4Err("X3Obrigat: nome do campo inválido")
		}
		r, ok := v.l6X3Row(advplrt.ToString(c), "X3_RESERV", "X3_OBRIGAT")
		return l6Bool(ok && l6Obrigat(r)), nil
	}
	// X3Usado(cCampo): campo usado (X3_USADO); sem argumento, o SX3 corrente.
	n["X3USADO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := l6Arg(args, 0)
		if l6IsStr(c) {
			r, ok := v.l6X3Row(advplrt.ToString(c), "X3_USADO")
			return l6Bool(ok && l6UsoMarcado(rowGet(r, "X3_USADO"))), nil
		}
		if al, err := v.callNat("ALIAS"); err == nil && strings.EqualFold(strings.TrimSpace(advplrt.ToString(al)), "SX3") {
			if x, err := v.evalMacroString("SX3->X3_USADO"); err == nil {
				return l6Bool(l6UsoMarcado(advplrt.ToString(x))), nil
			}
		}
		return advplrt.False, nil
	}
	// SX3Desc({campos}) -> X3_DESCRIC de cada um (25 posições).
	n["SX3DESC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l6Arg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l4Err("SX3Desc: esperado array de campos")
		}
		out := make([]advplrt.Value, len(a.Elements))
		for i, e := range a.Elements {
			d := ""
			if r, ok := v.l6X3Row(advplrt.ToString(e), "X3_DESCRIC"); ok {
				d = rowGet(r, "X3_DESCRIC")
			}
			d = padR(d, 25)
			out[i] = str(d + strings.Repeat(" ", 25-len(d)))
		}
		return advplrt.NewArray(out), nil
	}
	// X3CBox(): X3_CBOX do registro corrente do SX3.
	n["X3CBOX"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.evalMacroString("SX3->X3_CBOX") }
	// X2Nome(): X2_NOME (30 posições) do registro corrente do SX2.
	n["X2NOME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, err := v.evalMacroString("SX2->X2_NOME")
		if err != nil {
			return str(strings.Repeat(" ", 30)), nil
		}
		s := padR(advplrt.ToString(x), 30)
		return str(s + strings.Repeat(" ", 30-len(s))), nil
	}

	// ExisteSX6(cPar): o parâmetro existe no SX6 (caixa livre; espaço à
	// esquerda não casa; vazio acha qualquer um).
	n["EXISTESX6"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := l6Arg(args, 0)
		if !l6IsStr(p) {
			return advplrt.Nil, l4Err("ExisteSX6: nome do parâmetro inválido")
		}
		have := v.l4Cols("SX6")
		if !have["X6_VAR"] {
			return advplrt.False, nil
		}
		nome := strings.ToUpper(strings.TrimRight(advplrt.ToString(p), " "))
		q, a := "SELECT X6_VAR FROM SX6 WHERE 1 = 1"+notDel(have), []any{}
		if nome != "" {
			q += " AND RTRIM(X6_VAR) = ?"
			a = append(a, nome)
		}
		rows, err := v.l4Rows(q, a...)
		if err != nil {
			return advplrt.Nil, l4Err("ExisteSX6: %w", err)
		}
		return l6Bool(len(rows) > 0), nil
	}

	// ExistTrigger(cCampo, [cAlias]): há gatilho no SX7 para o campo.
	n["EXISTTRIGGER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := l6Arg(args, 0)
		if !l6IsStr(c) {
			return advplrt.Nil, l4Err("ExistTrigger: nome do campo inválido")
		}
		have := v.l4Cols("SX7")
		campo := strings.TrimRight(advplrt.ToString(c), " ")
		if !have["X7_CAMPO"] || campo == "" {
			return advplrt.False, nil
		}
		rows, err := v.l4Rows("SELECT X7_CAMPO FROM SX7 WHERE RTRIM(X7_CAMPO) = ?"+notDel(have), campo)
		if err != nil {
			return advplrt.Nil, l4Err("ExistTrigger: %w", err)
		}
		return l6Bool(len(rows) > 0), nil
	}

	n["GETSX8LEN"] = func(args []advplrt.Value) (advplrt.Value, error) { return num(len(v.sx8)), nil }
	n["ROLLBACKSXE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, v.endSX8(false) }

	// EasyGParam(cPar, [lSoExiste], [xPadrao]): valor do parâmetro; inexistente
	// -> .F. (o padrão é ignorado). Com lSoExiste=.T. e sem padrão, só .T.
	n["EASYGPARAM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := l6Arg(args, 0)
		if !l6IsStr(p) {
			return advplrt.False, nil
		}
		x, ok, err := v.sx6Get(advplrt.ToString(p))
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		if !ok {
			return advplrt.False, nil
		}
		if advplrt.ToBool(l6Arg(args, 1)) && advplrt.IsNil(l6Arg(args, 2)) {
			return advplrt.True, nil
		}
		return x, nil
	}

	// CpoRetF3(cCampo, [cPadrao]): consulta padrão do campo (X3_F3, 6
	// posições); sem F3 no dicionário, o padrão informado.
	n["CPORETF3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := l6Arg(args, 0)
		if !l6IsStr(c) {
			return advplrt.Nil, l4Err("CpoRetF3: nome do campo inválido")
		}
		if r, ok := v.l6X3Row(advplrt.ToString(c), "X3_F3"); ok {
			if f := strings.TrimSpace(rowGet(r, "X3_F3")); f != "" {
				return str(f + strings.Repeat(" ", max(0, 6-len(f)))), nil
			}
		}
		return str(strings.TrimRight(getArgString(args, 1, ""), " ")), nil
	}

	// InitPad(cExpr, [cCampo]): avalia o inicializador padrão; vazio ou
	// inválido -> Nil (o X3_RELACAO do campo não entra: medido).
	n["INITPAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		e := l6Arg(args, 0)
		if !l6IsStr(e) {
			return advplrt.Nil, l4Err("InitPad: expressão inválida")
		}
		expr := strings.TrimSpace(advplrt.ToString(e))
		if expr == "" {
			return advplrt.Nil, nil
		}
		x, err := v.evalMacroString(expr)
		if err != nil {
			return advplrt.Nil, nil
		}
		return x, nil
	}

	// ValidMasc(cCodigo, cMascara): o código é prefixo da máscara; máscara
	// vazia aceita tudo. ponytail: regra inferida de 190 combinações medidas.
	n["VALIDMASC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := l6Arg(args, 1)
		if !l6IsStr(m) {
			return advplrt.Nil, l4Err("ValidMasc: máscara inválida")
		}
		mask, cod := strings.TrimRight(advplrt.ToString(m), " "), strings.TrimRight(getArgString(args, 0, ""), " ")
		return l6Bool(mask == "" || strings.HasPrefix(mask, cod)), nil
	}
	v.registerLeva6DicB(n)
	v.registerLeva6DicC(n)
}
