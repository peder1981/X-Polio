package vm

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 8, frente A2: comandos do std.ch que viravam texto solto (GO, SKIP,
// SEEK, SELECT, COMMIT...) e SET RELATION / DbSetRelation.

// xbRelacao: uma relação da área pai para a área filha.
type xbRelacao struct {
	filho string        // alias da área filha
	bloco advplrt.Value // {|| expressão } avaliado na área pai
	texto string        // expressão em texto (DbRelation)
}

// relNivelMax: profundidade máxima de relações encadeadas (A->B->C...) e
// proteção contra ciclos (A->B->A).
const relNivelMax = 16

func (v *VM) registerLeva8a2Natives(n map[string]nativeFn) {
	v.registerLeva8a2Seek(n)
	v.registerLeva8a2Relacao(n)
	v.registerLeva8a2Comandos(n)
}

// DbSeek(xChave, [lSoftSeek], [lLast]): busca não bem-sucedida deixa a área
// em EOF, a menos que lSoftSeek (ou SET SOFTSEEK ON) peça o registro seguinte
// ao ponto de inserção. lLast leva ao último registro de chave igual.
func (v *VM) registerLeva8a2Seek(n map[string]nativeFn) {
	indexOn := n["INDEX_ON"]
	n["INDEX_ON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := indexOn(args)
		if err == nil {
			x := v.xbSets()
			x.mu.Lock()
			if x.chaveIdx == nil {
				x.chaveIdx = map[string]string{}
			}
			x.chaveIdx[strings.ToUpper(v.currentAlias)] = advplrt.ToString(getArg(args, 0))
			x.mu.Unlock()
		}
		return r, err
	}
	base := n["DBSEEK"]
	// seek: DbSeek(xChave, [lSoftSeek], [lLast]). eofNoMiss: busca sem
	// sucesso e sem softseek deixa a área em EOF, no comando SEEK e na
	// função DbSeek (como o Protheus), com ou sem índice conhecido.
	seek := func(args []advplrt.Value, eofNoMiss bool) (advplrt.Value, error) {
		var chave []advplrt.Value
		if len(args) > 0 {
			chave = args[:1]
		}
		r, err := base(chave)
		if err != nil || v.dbEngine == nil {
			return r, err
		}
		achou := advplrt.ToBool(r)
		explicito := advplrt.ToBool(getArg(args, 1))
		soft := explicito
		if advplrt.IsNil(getArg(args, 1)) && eofNoMiss {
			if s, e := v.l6stSet([]advplrt.Value{advplrt.NewNumber(9)}); e == nil {
				soft = advplrt.ToBool(s)
			}
		}
		switch {
		case !achou && soft:
			if err := v.seekSoft(advplrt.ToString(getArg(args, 0)), explicito); err != nil {
				return advplrt.False, err
			}
		case !achou && eofNoMiss:
			v.relEOF()
		case achou && advplrt.ToBool(getArg(args, 2)):
			if err := v.seekUltimo(advplrt.ToString(getArg(args, 0))); err != nil {
				return advplrt.False, err
			}
		}
		return r, nil
	}
	n["SEEK_RECORD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := seek(args, true)
		if err == nil && v.dbEngine != nil && !v.relSemRelacoes() {
			err = v.relPropaga()
		}
		return r, err
	}
	n["DBSEEK"] = n["SEEK_RECORD"]
}

// chaveBloco devolve o bloco {|| chave} da ordem corrente (expressão do
// INDEX ON / OrdCreate); erro se a ordem não tem expressão conhecida.
func (v *VM) chaveBloco(uso string) (advplrt.Value, error) {
	expr, err := v.callNat("INDEXKEY")
	if err != nil {
		return nil, err
	}
	texto := strings.TrimSpace(advplrt.ToString(expr))
	if texto == "" {
		x := v.xbSets()
		x.mu.Lock()
		texto = x.chaveIdx[strings.ToUpper(v.currentAlias)]
		x.mu.Unlock()
	}
	if texto == "" { // índice de FWTemporaryTable / IndRegua
		if e, ok := v.dbEngine.(interface{ OrderKeyParts() []string }); ok {
			texto = strings.Join(e.OrderKeyParts(), "+")
		}
	}
	if texto == "" {
		return nil, advplrt.NewError("DbSeek com " + uso + " exige índice com expressão de chave (INDEX ON / OrdCreate)")
	}
	return v.evalMacroString("{|| " + texto + " }")
}

// seekUltimo avança do primeiro registro encontrado até o último cuja chave
// de índice ainda começa pela chave buscada.
func (v *VM) seekUltimo(chave string) error {
	blk, err := v.chaveBloco("lLast")
	if err != nil {
		return err
	}
	for {
		if err := v.dbEngine.Skip(1); err != nil {
			return err
		}
		if v.dbEngine.EOF() {
			return v.dbEngine.Skip(-1)
		}
		k, err := v.callBlockSync(blk)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(advplrt.ToString(k), chave) {
			return v.dbEngine.Skip(-1)
		}
	}
}

// seekSoft posiciona no primeiro registro cuja chave é maior ou igual à
// buscada (os registros já vêm na ordem do índice); EOF se não há.
func (v *VM) seekSoft(chave string, explicito bool) error {
	blk, err := v.chaveBloco("lSoftSeek")
	if err != nil {
		if explicito {
			return err
		}
		v.relEOF()
		return nil
	}
	if err := v.dbEngine.GoTop(); err != nil {
		return err
	}
	for !v.dbEngine.EOF() {
		k, err := v.callBlockSync(blk)
		if err != nil {
			return err
		}
		if advplrt.ToString(k) >= chave {
			return nil
		}
		if err := v.dbEngine.Skip(1); err != nil {
			return err
		}
	}
	return nil
}

// relEOF deixa a área corrente em EOF.
func (v *VM) relEOF() {
	if v.dbEngine == nil {
		return
	}
	_ = v.dbEngine.GoBottom()
	_ = v.dbEngine.Skip(1)
}

func (v *VM) relDe(alias string) []xbRelacao {
	x := v.xbSets()
	x.mu.Lock()
	defer x.mu.Unlock()
	return append([]xbRelacao(nil), x.rel[strings.ToUpper(alias)]...)
}

func (v *VM) relSemRelacoes() bool {
	x := v.xbSets()
	x.mu.Lock()
	defer x.mu.Unlock()
	return len(x.rel) == 0
}

// relPropaga posiciona as áreas filhas da área corrente: seek pela expressão
// da relação (ou GoTo, se numérica). Pai em EOF, ou chave não encontrada,
// deixa o filho em EOF. Filhos com relações próprias propagam em cascata.
func (v *VM) relPropaga() error {
	if v.dbEngine == nil || v.currentAlias == "" {
		return nil
	}
	rels := v.relDe(v.currentAlias)
	if len(rels) == 0 {
		return nil
	}
	x := v.xbSets()
	x.mu.Lock()
	if x.relNivel >= relNivelMax {
		x.mu.Unlock()
		return nil
	}
	x.relNivel++
	x.mu.Unlock()
	defer func() {
		x.mu.Lock()
		x.relNivel--
		x.mu.Unlock()
	}()
	pai, paiEOF := v.currentAlias, v.dbEngine.EOF()
	for _, r := range rels {
		var chave advplrt.Value = advplrt.Nil
		if !paiEOF {
			c, err := v.callBlockSync(r.bloco)
			if err != nil {
				return err
			}
			chave = c
		}
		if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(r.filho)); err != nil {
			return err
		}
		err := v.relPosiciona(chave)
		if _, e2 := v.callNat("DBSELECTAREA", advplrt.NewString(pai)); err == nil {
			err = e2
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// relPosiciona move a área corrente (o filho) conforme o valor da relação.
func (v *VM) relPosiciona(chave advplrt.Value) error {
	if advplrt.IsNil(chave) {
		v.relEOF()
		return v.relPropaga()
	}
	if num, ok := chave.(*advplrt.NumberValue); ok {
		if num.Val < 1 || int(num.Val) > v.dbEngine.RecCount() {
			v.relEOF()
			return v.relPropaga()
		}
		_, err := v.callNat("DBGOTO", num)
		return err
	}
	_, err := v.callNat("SEEK_RECORD", chave)
	return err
}

func (v *VM) relAdiciona(filho string, bloco advplrt.Value, texto string) error {
	pai := strings.ToUpper(v.currentAlias)
	if pai == "" {
		return advplrt.NewError("SET RELATION: não há área de trabalho em uso")
	}
	filho = strings.ToUpper(strings.TrimSpace(filho))
	if filho == "" || filho == pai {
		return advplrt.NewError("SET RELATION: área filha inválida: " + filho)
	}
	if !isBlock(bloco) {
		return advplrt.NewError("SET RELATION: a expressão da relação precisa ser um bloco de código")
	}
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(filho)); err != nil {
		return err
	}
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(pai)); err != nil {
		return err
	}
	x := v.xbSets()
	x.mu.Lock()
	if x.rel == nil {
		x.rel = map[string][]xbRelacao{}
	}
	x.rel[pai] = append(x.rel[pai], xbRelacao{filho: filho, bloco: bloco, texto: texto})
	x.mu.Unlock()
	return nil
}

func (v *VM) relLimpa(alias string) {
	x := v.xbSets()
	x.mu.Lock()
	defer x.mu.Unlock()
	delete(x.rel, strings.ToUpper(alias))
	if len(x.rel) == 0 {
		x.rel = nil
	}
}

// relFechou: a área foi fechada — some a relação dela e as que a tinham
// como filha.
func (v *VM) relFechou(alias string) {
	alias = strings.ToUpper(alias)
	x := v.xbSets()
	x.mu.Lock()
	defer x.mu.Unlock()
	delete(x.rel, alias)
	for pai, lista := range x.rel {
		var resto []xbRelacao
		for _, r := range lista {
			if r.filho != alias {
				resto = append(resto, r)
			}
		}
		if len(resto) == 0 {
			delete(x.rel, pai)
		} else {
			x.rel[pai] = resto
		}
	}
	if len(x.rel) == 0 {
		x.rel = nil
	}
}

func (v *VM) registerLeva8a2Relacao(n map[string]nativeFn) {
	// Todo movimento da área pai reposiciona os filhos.
	for _, nm := range []string{"DBSKIP", "DBGOTOP", "DBGOBOTTOM", "DBGOTO", "DBSEEK"} {
		base := n[nm]
		n[nm] = func(args []advplrt.Value) (advplrt.Value, error) {
			r, err := base(args)
			if err != nil || v.relSemRelacoes() {
				return r, err
			}
			return r, v.relPropaga()
		}
	}
	fechaArea := n["DBCLOSEAREA"]
	n["DBCLOSEAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := v.currentAlias
		r, err := fechaArea(args)
		if err == nil && alias != "" {
			v.relFechou(alias)
		}
		return r, err
	}
	fechaTudo := n["DBCLOSEALL"]
	n["DBCLOSEALL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := fechaTudo(args)
		x := v.xbSets()
		x.mu.Lock()
		x.rel = nil
		x.mu.Unlock()
		return r, err
	}

	// DbSetRelation(cAlias|nArea, bExpr, [cExpr]): relação da área corrente
	// (pai) com a área filha. Posiciona o filho na hora (não medido: o
	// Protheus pode deixar para o primeiro movimento do pai).
	n["DBSETRELATION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		filho := ""
		if num, ok := getArg(args, 0).(*advplrt.NumberValue); ok {
			filho = v.l6stAliasDe(int(num.Val))
		} else {
			filho = advplrt.ToString(getArg(args, 0))
		}
		if err := v.relAdiciona(filho, getArg(args, 1), advplrt.ToString(getArg(args, 2))); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, v.relPropaga()
	}
	// DbClearRelation(): desfaz as relações da área corrente.
	n["DBCLEARRELATION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.relLimpa(v.currentAlias)
		return advplrt.Nil, nil
	}
	// DbRelation([n]): expressão (texto) da n-ésima relação; "" se não há.
	n["DBRELATION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		i, rels := relIndice(args), v.relDe(v.currentAlias)
		if i < 1 || i > len(rels) {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(rels[i-1].texto), nil
	}
	// DbRSelect([n]): alias da área filha da n-ésima relação; "" se não há.
	n["DBRSELECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		i, rels := relIndice(args), v.relDe(v.currentAlias)
		if i < 1 || i > len(rels) {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(rels[i-1].filho), nil
	}
	// SET RELATION [ADDITIVE] TO expr INTO alias [, ...]: sem ADDITIVE as
	// relações anteriores caem; sem itens, só limpa.
	n["SET_RELATION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !advplrt.ToBool(getArg(args, 0)) {
			v.relLimpa(v.currentAlias)
		}
		itens := arr(getArg(args, 1))
		for _, it := range itens {
			c := arr(it)
			if len(c) < 3 {
				continue
			}
			if err := v.relAdiciona(advplrt.ToString(c[2]), c[0], advplrt.ToString(c[1])); err != nil {
				return advplrt.Nil, err
			}
		}
		if len(itens) == 0 {
			return advplrt.Nil, nil
		}
		return advplrt.Nil, v.relPropaga()
	}
}

func relIndice(args []advplrt.Value) int {
	if len(args) == 0 || advplrt.IsNil(args[0]) {
		return 1
	}
	return int(advplrt.ToFloat(args[0]))
}

// saidaTexto escreve na saída do programa; comLinha acrescenta o fim de linha.
func (v *VM) saidaTexto(txt string, comLinha bool) {
	if v.a3 != nil { // SET ALTERNATE/PRINTER/EXTRA e SET CONSOLE (leva 8 A3)
		t := txt
		if comLinha {
			t += "\n"
		}
		if !v.a3.escreve(t) {
			return
		}
	}
	fmt.Fprint(stdoutW, txt)
	if v.outWriter != nil {
		fmt.Fprint(v.outWriter, txt)
	}
	v.output.WriteString(txt)
	if comLinha {
		fmt.Fprintln(stdoutW)
		if v.outWriter != nil {
			fmt.Fprintln(v.outWriter)
		}
		v.output.WriteString("\n")
	}
}

func (v *VM) registerLeva8a2Comandos(n map[string]nativeFn) {
	// Comandos de terminal de caracteres e impressora (CLS, EJECT, CLEAR
	// SCREEN/GETS/TYPEAHEAD, KEYBOARD, CLOSE FORMAT/PROCEDURE): o AppServer não
	// tem terminal nem impressora de caracteres (SET PRINTER/DEVICE também não
	// têm efeito aqui), e o resto do ambiente (áreas, memória) não é tocado.
	n["CMD_SEM_EFEITO"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// Comandos do Clipper que o X-Polio não executa: falham com o nome, em
	// vez de passar em silêncio.
	n["CMD_NAO_SUPORTADO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, advplrt.NewError("comando " + advplrt.ToString(getArg(args, 0)) + " não é suportado pelo X-Polio")
	}

	// REINDEX / OrdListRebuild(): os índices desta VM são ordenações
	// recalculadas a cada leitura/movimento; não há arquivo de índice a refazer.
	n["ORDLISTREBUILD"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// CLEAR MEMORY: solta as memvars; CLEAR ALL: fecha as áreas e solta as memvars.
	n["CLEAR_MEMORY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("RELEASE_VARS", advplrt.NewString("ALL"), advplrt.NewArray(nil), advplrt.Nil, advplrt.Nil)
	}
	n["CLEAR_ALL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := v.callNat("DBCLOSEALL"); err != nil {
			return advplrt.Nil, err
		}
		return v.callNat("CLEAR_MEMORY")
	}

	// ? e ??: ? começa em linha nova; ?? continua a linha corrente.
	n["QOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.saidaTexto("\n"+buildOutputString(args), false)
		return advplrt.Nil, nil
	}
	n["QQOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.saidaTexto(buildOutputString(args), false)
		return advplrt.Nil, nil
	}

	// INPUT [msg] TO var: lê uma linha e a avalia como expressão.
	n["INPUT_VAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		linha, err := v.callNat("CONIN", args...)
		if err != nil {
			return advplrt.Nil, err
		}
		return v.evalMacroString(advplrt.ToString(linha))
	}

	// TYPE <arquivo>: mostra o conteúdo do arquivo na saída.
	n["TYPE_FILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b, err := os.ReadFile(advplrt.ToString(getArg(args, 0)))
		if err != nil {
			return advplrt.Nil, advplrt.NewError("TYPE: " + err.Error())
		}
		v.saidaTexto(string(b), false)
		return advplrt.Nil, nil
	}

	// SAVE TO <arq> [ALL LIKE|EXCEPT máscara] / RESTORE FROM <arq> [ADDITIVE]:
	// as memvars vão para um arquivo JSON próprio do X-Polio (não o .MEM
	// binário do Protheus), só com número, texto, lógico e data.
	n["SAVE_MEMORY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mascara := strings.ToUpper(advplrt.ToString(getArg(args, 1)))
		exceto := strings.EqualFold(advplrt.ToString(getArg(args, 2)), "EXCEPT")
		var nomes []string
		for nome := range v.dynEnv {
			casa := mascara == "" || xbCasaMascara(mascara, nome)
			if exceto {
				casa = !casa
			}
			if casa {
				nomes = append(nomes, nome)
			}
		}
		sort.Strings(nomes)
		var saida []memVar
		for _, nome := range nomes {
			if mv, ok := memVarDe(nome, v.dynEnv[nome]); ok {
				saida = append(saida, mv)
			}
		}
		b, err := json.Marshal(saida)
		if err != nil {
			return advplrt.Nil, err
		}
		if err := os.WriteFile(advplrt.ToString(getArg(args, 0)), b, 0o644); err != nil {
			return advplrt.Nil, advplrt.NewError("SAVE: " + err.Error())
		}
		return advplrt.Nil, nil
	}
	n["RESTORE_MEMORY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b, err := os.ReadFile(advplrt.ToString(getArg(args, 0)))
		if err != nil {
			return advplrt.Nil, advplrt.NewError("RESTORE: " + err.Error())
		}
		var lidas []memVar
		if err := json.Unmarshal(b, &lidas); err != nil {
			return advplrt.Nil, advplrt.NewError("RESTORE: arquivo de memória inválido: " + err.Error())
		}
		if !advplrt.ToBool(getArg(args, 1)) {
			// sem ADDITIVE as memvars existentes caem antes
			if _, err := v.callNat("CLEAR_MEMORY"); err != nil {
				return advplrt.Nil, err
			}
		}
		for _, mv := range lidas {
			val, err := mv.valor()
			if err != nil {
				return advplrt.Nil, err
			}
			ant, tinha := v.dynEnv[mv.Nome]
			if v.current != nil {
				v.current.dynRestore = append(v.current.dynRestore, dynBinding{name: mv.Nome, had: tinha, prev: ant})
			}
			v.dynEnv[mv.Nome] = val
		}
		return advplrt.Nil, nil
	}
}

type memVar struct {
	Nome string  `json:"n"`
	Tipo string  `json:"t"`
	Num  float64 `json:"v,omitempty"`
	Txt  string  `json:"s,omitempty"`
	Log  bool    `json:"l,omitempty"`
}

func memVarDe(nome string, val advplrt.Value) (memVar, bool) {
	switch x := val.(type) {
	case *advplrt.NumberValue:
		return memVar{Nome: nome, Tipo: "N", Num: x.Val}, true
	case *advplrt.StringValue:
		return memVar{Nome: nome, Tipo: "C", Txt: x.Val}, true
	case *advplrt.BoolValue:
		return memVar{Nome: nome, Tipo: "L", Log: x.Val}, true
	case *advplrt.DateValue:
		return memVar{Nome: nome, Tipo: "D", Txt: x.Val.Format("2006-01-02")}, true
	}
	return memVar{}, false
}

func (m memVar) valor() (advplrt.Value, error) {
	switch m.Tipo {
	case "N":
		return advplrt.NewNumber(m.Num), nil
	case "C":
		return advplrt.NewString(m.Txt), nil
	case "L":
		return advplrt.NewBool(m.Log), nil
	case "D":
		t, err := time.Parse("2006-01-02", m.Txt)
		if err != nil {
			return nil, advplrt.NewError("RESTORE: data inválida em " + m.Nome)
		}
		return advplrt.NewDate(t), nil
	}
	return nil, advplrt.NewError("RESTORE: tipo desconhecido em " + m.Nome)
}
