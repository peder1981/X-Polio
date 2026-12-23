package vm

import (
	"fmt"
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 8, frente A: comandos xBase/AdvPL de banco, arquivo, variável e
// ambiente que o parser converte em chamadas (REPLACE_FIELDS, COUNT_RECORDS,
// SET_FILTER...). Os nomes e a forma dos argumentos estão em
// pkg/parser/comandos_banco.go (parser.NomesComandosBanco / NomesSetBanco).

// xbEstado: estado dos comandos de banco da VM (LOCATE/CONTINUE, escopos).
type xbEstado struct {
	mu      sync.Mutex
	locate  map[string]*xbLocate
	escopos map[string]advplrt.Value
	// rel: relações SET RELATION por área pai (alias em maiúsculas), leva 8 A2.
	rel      map[string][]xbRelacao
	relNivel int
	// chaveIdx: texto da chave do último INDEX ON de cada área (DbSeek LAST).
	chaveIdx map[string]string
}

// xbLocate: o LOCATE vigente da área, para o CONTINUE.
type xbLocate struct {
	esc        xbEscopo
	examinados int // registros já examinados (limite de NEXT)
}

// xbEscopo: cláusulas de escopo recebidas do parser
// ({bFor, bWhile, nNext, nRecord, lRest, lAll}).
type xbEscopo struct {
	forB, whileB advplrt.Value
	next, rec    int
	rest, all    bool
}

func xbLeEscopo(x advplrt.Value) xbEscopo {
	e := arr(x)
	var r xbEscopo
	if len(e) < 6 {
		return r
	}
	if isBlock(e[0]) {
		r.forB = e[0]
	}
	if isBlock(e[1]) {
		r.whileB = e[1]
	}
	r.next, r.rec = int(advplrt.ToFloat(e[2])), int(advplrt.ToFloat(e[3]))
	r.rest, r.all = advplrt.ToBool(e[4]), advplrt.ToBool(e[5])
	return r
}

// vazio: nenhuma cláusula de escopo (nem FOR/WHILE).
func (e xbEscopo) vazio() bool {
	return e.forB == nil && e.whileB == nil && e.next == 0 && e.rec == 0 && !e.rest && !e.all
}

func (v *VM) xbSets() *xbEstado {
	s := v.dbGenStateFor()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.xb.locate == nil {
		s.xb.locate = map[string]*xbLocate{}
		s.xb.escopos = map[string]advplrt.Value{}
	}
	return &s.xb
}

// xbCond avalia um bloco FOR/WHILE; ausente vale .T.
func (v *VM) xbCond(b advplrt.Value) (bool, error) {
	if b == nil || !isBlock(b) {
		return true, nil
	}
	r, err := v.callBlockSync(b)
	return advplrt.ToBool(r), err
}

// xbDeletadoOculto: SET DELETED ON (padrão do Protheus) esconde dos comandos
// de varredura os registros marcados para exclusão.
func (v *VM) xbDeletadoOculto() bool {
	r, err := v.l6stSet([]advplrt.Value{advplrt.NewNumber(11)})
	if err != nil {
		return true
	}
	return advplrt.ToBool(r)
}

// xbPercorre aplica fn aos registros do escopo, na área corrente, com as
// regras do Clipper: RECORD n = só o registro n; sem cláusula alguma vale o
// registro corrente (padraoAtual: REPLACE, DELETE, RECALL) ou ALL (COUNT,
// SUM, AVERAGE, LOCATE); FOR sozinho percorre ALL; WHILE e REST partem do
// registro corrente; NEXT n toma n registros a partir dele. A navegação usa
// DbSkip/DbGoTop, que respeitam o filtro (SET FILTER).
func (v *VM) xbPercorre(e xbEscopo, padraoAtual bool, fn func() error) error {
	if v.dbEngine == nil || v.currentAlias == "" {
		return advplrt.NewError("comando de banco: não há área de trabalho em uso")
	}
	oculta := v.xbDeletadoOculto()
	passa := func() (bool, error) {
		if oculta {
			d, _ := v.nativeDeleted()
			if advplrt.ToBool(d) {
				return false, nil
			}
		}
		return v.xbCond(e.forB)
	}
	if e.rec > 0 {
		if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(e.rec))); err != nil {
			return err
		}
		if v.dbEngine.RecNo() != e.rec {
			if v.dbEngine.RecNo() == 0 && v.dbEngine.EOF() {
				return nil // registro inexistente: fim de arquivo, nada a fazer
			}
			return advplrt.NewError(fmt.Sprintf("RECORD %d: este motor não posiciona no registro (DbGoTo)", e.rec))
		}
		if ok, err := passa(); err != nil || !ok {
			return err
		}
		return fn()
	}
	if e.vazio() && padraoAtual {
		if v.dbEngine.EOF() {
			return nil
		}
		return fn()
	}
	if e.all || (!e.rest && e.next == 0 && e.whileB == nil) {
		if _, err := v.callNat("DBGOTOP"); err != nil {
			return err
		}
	}
	for i := 0; !v.dbEngine.EOF() && (e.next == 0 || i < e.next); i++ {
		if ok, err := v.xbCond(e.whileB); err != nil || !ok {
			return err
		}
		ok, err := passa()
		if err != nil {
			return err
		}
		if ok {
			if err := fn(); err != nil {
				return err
			}
		}
		if _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); err != nil {
			return err
		}
	}
	return nil
}

// xbEscreve executa fn (que grava no registro corrente da área do alias; ""
// é a área corrente) com o registro travado. Se o programa já travou o
// registro (RecLock), a gravação fica no buffer até o MsUnlock, como no
// Protheus; senão a trava e a liberação são implícitas, e a gravação persiste.
func (v *VM) xbEscreve(alias string, fn func() error) error {
	if v.dbEngine == nil {
		return nil
	}
	return v.withArea(alias, func() error {
		if v.dbEngine.EOF() {
			return nil // fim de arquivo: não há registro a gravar
		}
		travado := false
		if l, ok := v.dbEngine.(interface{ IsRecLocked() bool }); ok {
			travado = l.IsRecLocked()
		}
		if !travado {
			if err := v.dbEngine.RecLock(); err != nil {
				// sem como travar (ou já travado por quem não informa): grava no buffer
				return fn()
			}
		}
		err := fn()
		if !travado {
			if _, e2 := v.callNat("MSUNLOCK"); err == nil {
				err = e2
			}
		}
		return err
	})
}

// xbSeta chama os setters ({|x| var := x}) com os valores, em ordem.
func (v *VM) xbSeta(setters []advplrt.Value, vals ...advplrt.Value) error {
	for i, s := range setters {
		if i >= len(vals) || !isBlock(s) {
			break
		}
		if _, err := v.callBlockSync(s, vals[i]); err != nil {
			return err
		}
	}
	return nil
}

// xbNomeArea: alias do argumento (Nil = corrente).
func xbNomeArea(x advplrt.Value) string {
	if advplrt.IsNil(x) {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(advplrt.ToString(x)))
}

// xbTiposParam: tipos do PARAMTYPE (AS Character, Numeric...) em letras do ValType.
var xbTiposParam = map[string]string{
	"CHARACTER": "C", "STRING": "C", "NUMERIC": "N", "NUMBER": "N", "INTEGER": "N", "FLOAT": "N",
	"LOGICAL": "L", "BOOLEAN": "L", "DATE": "D", "ARRAY": "A", "OBJECT": "O", "CLASS": "O",
	"BLOCK": "B", "CODEBLOCK": "B", "JSON": "JO", "JSONOBJECT": "JO",
}

func (v *VM) registerLeva8aNatives(n map[string]nativeFn) {
	str := advplrt.NewString

	// REPLACE campo WITH valor [, ...] [escopo]. Item: {alias, "CAMPO",
	// {|| valor}, setter}. Sem escopo, só o registro corrente; com FOR, ALL.
	// O valor é calculado na área corrente; a gravação trava o registro.
	n["REPLACE_FIELDS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		itens := arr(getArg(args, 0))
		esc := xbLeEscopo(getArg(args, 1))
		err := v.xbPercorre(esc, true, func() error {
			for _, it := range itens {
				e := arr(it)
				if len(e) < 4 {
					continue
				}
				val, err := v.callBlockSync(e[2])
				if err != nil {
					return err
				}
				if isBlock(e[3]) { // alvo que não é campo (M->x, variável)
					if _, err := v.callBlockSync(e[3], val); err != nil {
						return err
					}
					continue
				}
				alias, campo := xbNomeArea(e[0]), strings.ToUpper(strings.TrimSpace(advplrt.ToString(e[1])))
				err = v.xbEscreve(alias, func() error {
					if v.dbEngine.FieldPos(campo) == 0 {
						return advplrt.NewError(fmt.Sprintf("REPLACE: o campo %s não existe na área %s", campo, v.currentAlias))
					}
					return v.dbEngine.FieldPut(campo, val)
				})
				if err != nil {
					return err
				}
			}
			return nil
		})
		return advplrt.Nil, err
	}

	// COUNT [TO var] [escopo]: sem cláusula percorre todos os registros.
	n["COUNT_RECORDS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cont := 0.0
		err := v.xbPercorre(xbLeEscopo(getArg(args, 0)), false, func() error { cont++; return nil })
		if err != nil {
			return advplrt.Nil, err
		}
		total := advplrt.NewNumber(cont)
		return total, v.xbSeta(arr(getArg(args, 1)), total)
	}

	// SUM e AVERAGE expr[, ...] TO var[, ...] [escopo].
	agrega := func(media bool) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			exprs := arr(getArg(args, 1))
			somas := make([]float64, len(exprs))
			cont := 0
			err := v.xbPercorre(xbLeEscopo(getArg(args, 0)), false, func() error {
				cont++
				for i, b := range exprs {
					r, err := v.callBlockSync(b)
					if err != nil {
						return err
					}
					somas[i] += advplrt.ToFloat(r)
				}
				return nil
			})
			if err != nil {
				return advplrt.Nil, err
			}
			vals := make([]advplrt.Value, len(somas))
			for i, s := range somas {
				if media {
					if cont > 0 {
						s /= float64(cont)
					} else {
						s = 0
					}
				}
				vals[i] = advplrt.NewNumber(s)
			}
			if err := v.xbSeta(arr(getArg(args, 2)), vals...); err != nil {
				return advplrt.Nil, err
			}
			if len(vals) > 0 {
				return vals[0], nil
			}
			return advplrt.Nil, nil
		}
	}
	n["SUM_RECORDS"] = agrega(false)
	n["AVERAGE_RECORDS"] = agrega(true)

	// DELETE e RECALL [escopo]: marcam/desmarcam o registro (DbDelete/DbRecall)
	// com o registro travado. Sem escopo, só o registro corrente. Com SET
	// DELETED ON o RECALL em lote não enxerga os excluídos (como no Clipper:
	// use SET DELETED OFF antes).
	marca := func(nativa string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			err := v.xbPercorre(xbLeEscopo(getArg(args, 0)), true, func() error {
				return v.xbEscreve("", func() error { _, err := v.callNat(nativa); return err })
			})
			return advplrt.Nil, err
		}
	}
	n["DELETE_RECORD"] = marca("DBDELETE")
	n["RECALL_RECORD"] = marca("DBRECALL")

	// LOCATE [FOR c] [WHILE c] [escopo]: posiciona no 1º registro que atende;
	// Found() reflete o resultado e o CONTINUE retoma dali. Sem atender, a
	// área vai ao fim de arquivo.
	busca := func(l *xbLocate, salta bool) error {
		esc := l.esc
		if !salta && (esc.all || (!esc.rest && esc.next == 0 && esc.whileB == nil)) {
			if _, err := v.callNat("DBGOTOP"); err != nil {
				return err
			}
		}
		if salta && !v.dbEngine.EOF() {
			if _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); err != nil {
				return err
			}
		}
		oculta := v.xbDeletadoOculto()
		achou := false
		for !v.dbEngine.EOF() && (esc.next == 0 || l.examinados < esc.next) {
			l.examinados++
			if ok, err := v.xbCond(esc.whileB); err != nil || !ok {
				if err != nil {
					return err
				}
				break
			}
			ok, err := v.xbCond(esc.forB)
			if err != nil {
				return err
			}
			if ok && oculta {
				d, _ := v.nativeDeleted()
				ok = !advplrt.ToBool(d)
			}
			if ok {
				achou = true
				break
			}
			if _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); err != nil {
				return err
			}
		}
		if !achou && !v.dbEngine.EOF() {
			if _, err := v.callNat("DBGOBOTTOM"); err != nil {
				return err
			}
			if _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); err != nil {
				return err
			}
		}
		v.dbGenSetFound(achou)
		return nil
	}
	n["LOCATE_RECORD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil || v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("LOCATE: não há área de trabalho em uso")
		}
		l := &xbLocate{esc: xbLeEscopo(getArg(args, 0))}
		x := v.xbSets()
		x.mu.Lock()
		x.locate[v.dbGenAlias()] = l
		x.mu.Unlock()
		return advplrt.Nil, busca(l, false)
	}
	n["CONTINUE_RECORD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil || v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("CONTINUE: não há área de trabalho em uso")
		}
		x := v.xbSets()
		x.mu.Lock()
		l := x.locate[v.dbGenAlias()]
		x.mu.Unlock()
		if l == nil {
			return advplrt.Nil, advplrt.NewError("CONTINUE sem LOCATE ativo na área " + v.currentAlias)
		}
		return advplrt.Nil, busca(l, true)
	}

	// SET FILTER TO [cond]: sem condição limpa o filtro.
	n["SET_FILTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 || advplrt.IsNil(args[0]) {
			return v.callNat("DBCLEARFILTER")
		}
		return v.callNat("DBSETFILTER", args[0], getArg(args, 1))
	}

	// SET DELETED ON|OFF (e as abreviaturas DELE/DELETE) → Set(_SET_DELETED).
	setDeleted := func(args []advplrt.Value) (advplrt.Value, error) {
		_, err := v.l6stSet([]advplrt.Value{advplrt.NewNumber(11), getArg(args, 0)})
		return advplrt.Nil, err
	}
	for _, nome := range []string{"SET_DELETED", "SET_DELETE", "SET_DELE"} {
		n[nome] = setDeleted
	}

	// SET INDEX TO a, b → DbSetIndex de cada um; SET ORDER TO n|"tag" → DbSetOrder.
	n["SET_INDEX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for _, a := range args {
			if _, err := v.callNat("DBSETINDEX", a); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}
	n["SET_ORDER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("DBSETORDER", getArg(args, 0))
	}

	// SET DEFAULT/PATH/EXCLUSIVE/UNIQUE e as opções de console do Clipper:
	// guardadas, sem efeito no servidor (não há console, diretório de
	// trabalho nem modo de abertura global).
	semEfeito := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	for _, nome := range []string{"SET_DEFAULT", "SET_PATH", "SET_EXCLUSIVE", "SET_UNIQUE", "SET_PRINT",
		"SET_CONSOLE", "SET_ALTERNATE", "SET_EXTRA", "SET_BELL", "SET_CONFIRM", "SET_ESCAPE",
		"SET_INTENSITY", "SET_SCOREBOARD", "SET_WRAP", "SET_TYPEAHEAD", "SET_MARGIN", "SET_FUNCTION",
		"SET_CANCEL", "SET_AUTOPEN", "SET_AUTORDER", "SET_AUTOSHARE"} {
		if _, existe := n[nome]; !existe {
			n[nome] = semEfeito
		}
	}
	for nome, num := range map[string]float64{"SET_EXACT": 1, "SET_FIXED": 2, "SET_DECIMALS": 3, "SET_EPOCH": 5, "SET_SOFTSEEK": 9} {
		if _, existe := n[nome]; existe {
			continue
		}
		num := num
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			_, err := v.l6stSet([]advplrt.Value{advplrt.NewNumber(num), getArg(args, 0)})
			return advplrt.Nil, err
		}
	}
	for _, nome := range []string{"SET_CENTURY", "SET_DATE", "SET_DEVICE", "SET_PRINTER"} {
		if _, existe := n[nome]; !existe {
			n[nome] = semEfeito
		}
	}

	// STORE valor TO v1, v2: cada setter recebe o valor.
	n["STORE_VARS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		val := getArg(args, 0)
		for _, s := range arr(getArg(args, 1)) {
			if _, err := v.callBlockSync(s, val); err != nil {
				return advplrt.Nil, err
			}
		}
		return val, nil
	}
	// STORE HEADER/COLS do PLSMGER.CH: tolerado, sem efeito.
	n["STORE_MACRO"] = semEfeito
	// CREATE SCOPE: guarda o escopo nomeado; nenhuma função o consome ainda.
	n["CREATE_SCOPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := v.xbSets()
		x.mu.Lock()
		defer x.mu.Unlock()
		x.escopos[strings.ToUpper(advplrt.ToString(getArg(args, 0)))] = getArg(args, 1)
		return advplrt.Nil, nil
	}

	// RELEASE: OBJECT zera as variáveis (via setter); VARS tira as memvars
	// pelo nome; ALL [LIKE|EXCEPT máscara] solta as Private declaradas na
	// função corrente.
	n["RELEASE_VARS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		modo := strings.ToUpper(advplrt.ToString(getArg(args, 0)))
		itens := arr(getArg(args, 1))
		switch modo {
		case "OBJECT":
			for _, s := range itens {
				if _, err := v.callBlockSync(s, advplrt.Nil); err != nil {
					return advplrt.Nil, err
				}
			}
		case "VARS":
			for _, it := range itens {
				delete(v.dynEnv, strings.ToUpper(strings.TrimSpace(advplrt.ToString(it))))
			}
		default:
			if v.current == nil {
				break
			}
			mascara := strings.ToUpper(advplrt.ToString(getArg(args, 2)))
			exceto := strings.EqualFold(advplrt.ToString(getArg(args, 3)), "EXCEPT")
			for _, b := range v.current.dynRestore {
				casa := mascara == "" || xbCasaMascara(mascara, b.name)
				if exceto {
					casa = !casa
				}
				if casa {
					delete(v.dynEnv, b.name)
				}
			}
		}
		return advplrt.Nil, nil
	}

	// Private/Public &(nome) := valor: memvar com nome só conhecido em execução.
	n["DECLARE_MACRO_VAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(getArg(args, 1))))
		if nome == "" {
			return advplrt.Nil, nil
		}
		val := getArg(args, 2)
		if strings.EqualFold(advplrt.ToString(getArg(args, 0)), "public") {
			if _, tem := v.dynEnv[nome]; !tem {
				v.dynEnv[nome] = advplrt.False
			}
			if !advplrt.IsNil(val) {
				v.dynEnv[nome] = val
			}
			return advplrt.Nil, nil
		}
		ant, tinha := v.dynEnv[nome]
		if v.current != nil {
			v.current.dynRestore = append(v.current.dynRestore, dynBinding{name: nome, had: tinha, prev: ant})
		}
		v.dynEnv[nome] = val
		return advplrt.Nil, nil
	}

	// ParamType n Var x As Tipo[,Tipo] [Optional] [Default v]: Nil recebe o
	// padrão (ou passa, se opcional); valor de outro tipo é erro de execução.
	// Texto do erro: não medido no Protheus.
	n["PARAM_TYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		val, opcional, padrao := getArg(args, 2), advplrt.ToBool(getArg(args, 4)), getArg(args, 5)
		if advplrt.IsNil(val) {
			if !advplrt.IsNil(padrao) && isBlock(getArg(args, 6)) {
				_, err := v.callBlockSync(args[6], padrao)
				return advplrt.Nil, err
			}
			if opcional {
				return advplrt.Nil, nil
			}
		}
		tipos := strings.TrimSpace(advplrt.ToString(getArg(args, 3)))
		if tipos == "" {
			return advplrt.Nil, nil
		}
		vt, err := v.callNat("VALTYPE", val)
		if err != nil {
			return advplrt.Nil, err
		}
		tipo := advplrt.ToString(vt)
		for _, t := range strings.Split(tipos, ",") {
			letras, conhecido := xbTiposParam[strings.ToUpper(strings.TrimSpace(t))]
			if !conhecido || strings.Contains(letras, tipo) {
				return advplrt.Nil, nil
			}
		}
		return advplrt.Nil, advplrt.NewError(fmt.Sprintf("PARAMTYPE: parâmetro %s (%s) com tipo %s, esperado %s",
			advplrt.ToString(getArg(args, 0)), advplrt.ToString(getArg(args, 1)), tipo, tipos))
	}

	// RESET ENVIRONMENT: contraparte do PREPARE ENVIRONMENT.
	n["RESET_ENVIRONMENT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("RPCCLEARENV")
	}

	// COPY FILE a TO b / DELETE FILE|ERASE f / RENAME a TO b: erro de
	// sistema de arquivos fica em FError() e o programa segue.
	n["COPY_FILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("__COPYFILE", getArg(args, 0), getArg(args, 1))
	}
	n["DELETE_FILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("FERASE", getArg(args, 0))
	}
	n["RENAME_FILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("FRENAME", getArg(args, 0), getArg(args, 1))
	}

	// USE [arquivo] [VIA rdd] [ALIAS a] [NEW] [SHARED|EXCLUSIVE] [READONLY]
	// [INDEX i, ...]: DbUseArea; sem arquivo fecha a área corrente.
	n["USE_AREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if advplrt.IsNil(getArg(args, 0)) {
			if v.currentAlias == "" {
				return advplrt.Nil, nil
			}
			return v.callNat("DBCLOSEAREA")
		}
		via := ""
		if !advplrt.IsNil(getArg(args, 2)) {
			via = advplrt.ToString(args[2])
		}
		alias := advplrt.ToString(getArg(args, 0))
		if !advplrt.IsNil(getArg(args, 1)) {
			alias = advplrt.ToString(args[1])
		}
		if _, err := v.callNat("DBUSEAREA", getArg(args, 3), str(via), getArg(args, 0), str(alias),
			getArg(args, 4), getArg(args, 5)); err != nil {
			return advplrt.Nil, err
		}
		for _, i := range arr(getArg(args, 6)) {
			if _, err := v.callNat("DBSETINDEX", i); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}

	v.registerLeva8aArquivos(n)
}

// xbCasaMascara: máscara do Clipper com * e ? (sem diferenciar maiúsculas).
func xbCasaMascara(mascara, nome string) bool {
	var casa func(m, s string) bool
	casa = func(m, s string) bool {
		for len(m) > 0 {
			switch m[0] {
			case '*':
				for i := 0; i <= len(s); i++ {
					if casa(m[1:], s[i:]) {
						return true
					}
				}
				return false
			case '?':
				if s == "" {
					return false
				}
			default:
				if s == "" || m[0] != s[0] {
					return false
				}
			}
			m, s = m[1:], s[1:]
		}
		return s == ""
	}
	return casa(strings.ToUpper(mascara), strings.ToUpper(nome))
}
