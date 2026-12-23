package vm

import (
	"fmt"
	"sort"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Comandos do std.ch que movem registros entre tabelas e listam registros
// (leva 8, frente A3): SORT, TOTAL, UPDATE, JOIN, COPY STRUCTURE [EXTENDED],
// CREATE [FROM], LIST e DISPLAY. Cada um é a função que o std.ch do Protheus
// chama (__dbSort, __dbTotal, __dbUpdate, __dbJoin, __dbCopyStruct,
// __dbCopyXStruct, __dbCreate, __dbList), com os mesmos argumentos. A
// semântica segue o Clipper (o std.ch só repassa as cláusulas); o resultado
// no Protheus não foi medido. As tabelas criadas usam DbCreate/DbUseArea do
// motor conectado (SQLite, remoto ou bridge).

func (v *VM) registerLeva8a3Natives(n map[string]nativeFn) {
	v.registerLeva8a3Cmds(n)
	v.registerLeva8a3Saida(n)
	v.registerLeva8a3Xml(n)
}

// a3Escopo: escopo nos argumentos posicionais do std.ch (bFor, bWhile,
// nNext, nRecord, lRest) a partir da posição i.
func a3Escopo(args []advplrt.Value, i int) xbEscopo {
	var e xbEscopo
	if b := getArg(args, i); isBlock(b) {
		e.forB = b
	}
	if b := getArg(args, i+1); isBlock(b) {
		e.whileB = b
	}
	e.next = int(advplrt.ToFloat(getArg(args, i+2)))
	e.rec = int(advplrt.ToFloat(getArg(args, i+3)))
	e.rest = advplrt.ToBool(getArg(args, i+4))
	return e
}

// a3Compara: -1, 0 ou 1 entre dois valores do mesmo tipo (texto byte a
// byte, como a ordem do índice; lógico .F. antes de .T.).
func a3Compara(a, b advplrt.Value, semCaixa bool) int {
	switch x := a.(type) {
	case *advplrt.NumberValue:
		y := advplrt.ToFloat(b)
		switch {
		case x.Val < y:
			return -1
		case x.Val > y:
			return 1
		}
		return 0
	case *advplrt.DateValue:
		if y, ok := b.(*advplrt.DateValue); ok {
			return x.Val.Compare(y.Val)
		}
	case *advplrt.BoolValue:
		y := advplrt.ToBool(b)
		switch {
		case x.Val == y:
			return 0
		case !x.Val:
			return -1
		}
		return 1
	}
	sa, sb := advplrt.ToString(a), advplrt.ToString(b)
	if semCaixa {
		sa, sb = strings.ToUpper(sa), strings.ToUpper(sb)
	}
	return strings.Compare(sa, sb)
}

// a3Linha: valores de um registro, na ordem da estrutura.
type a3Linha []advplrt.Value

func (v *VM) a3LeLinha(campos []xbCampo) (a3Linha, error) {
	l := make(a3Linha, len(campos))
	for i, c := range campos {
		val, err := v.xbValorCampo(c.nome)
		if err != nil {
			return nil, err
		}
		l[i] = val
	}
	return l, nil
}

func a3Stru(campos []xbCampo) advplrt.Value {
	stru := make([]advplrt.Value, len(campos))
	for i, c := range campos {
		stru[i] = advplrt.NewArray([]advplrt.Value{advplrt.NewString(c.nome), advplrt.NewString(c.tipo),
			advplrt.NewNumber(float64(c.tam)), advplrt.NewNumber(float64(c.dec))})
	}
	return advplrt.NewArray(stru)
}

// a3CriaTabela cria a tabela (nome do arquivo sem caminho nem extensão) com
// a estrutura e devolve o nome.
func (v *VM) a3CriaTabela(cmd string, arq advplrt.Value, campos []xbCampo, rdd string) (string, error) {
	if advplrt.IsNil(arq) || strings.TrimSpace(advplrt.ToString(arq)) == "" {
		return "", advplrt.NewError(cmd + ": falta o arquivo de destino (TO)")
	}
	if len(campos) == 0 {
		return "", advplrt.NewError(cmd + ": a estrutura de destino não tem campos")
	}
	if rdd == "" {
		rdd = "TOPCONN"
	}
	nome := xbNomeTabela(advplrt.ToString(arq))
	if _, err := v.callNat("DBCREATE", advplrt.NewString(nome), a3Stru(campos), advplrt.NewString(rdd)); err != nil {
		return "", err
	}
	return nome, nil
}

// a3Grava abre a tabela nova numa área temporária, inclui as linhas e
// fecha, voltando à área de origem.
func (v *VM) a3Grava(cmd, tabela string, campos []xbCampo, linhas []a3Linha) error {
	origem := v.currentAlias
	tmp := "__A3DST"
	if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(tabela),
		advplrt.NewString(tmp), advplrt.False, advplrt.False); err != nil {
		return advplrt.NewError(cmd + ": não abriu a tabela " + tabela + ": " + err.Error())
	}
	var err error
	for _, l := range linhas {
		l := l
		if err = v.xbAnexa(tmp, func() error {
			for i, c := range campos {
				if e := v.dbEngine.FieldPut(c.nome, l[i]); e != nil {
					return e
				}
			}
			return nil
		}); err != nil {
			break
		}
	}
	if _, e2 := v.callNat("DBSELECTAREA", advplrt.NewString(tmp)); e2 == nil {
		_, _ = v.callNat("DBCLOSEAREA")
	}
	if origem != "" {
		if _, e2 := v.callNat("DBSELECTAREA", advplrt.NewString(origem)); err == nil {
			err = e2
		}
	}
	return err
}

func a3Indice(campos []xbCampo, nome string) int {
	nome = strings.ToUpper(strings.TrimSpace(nome))
	if _, f, ok := strings.Cut(nome, "->"); ok {
		nome = strings.TrimSpace(f)
	}
	for i, c := range campos {
		if c.nome == nome {
			return i
		}
	}
	return -1
}

// a3Na executa fn com a área do alias selecionada (DbSelectArea, que as
// funções de estrutura e navegação enxergam) e volta à área anterior.
func (v *VM) a3Na(alias string, fn func() error) error {
	prev := v.currentAlias
	if alias == "" || strings.EqualFold(alias, prev) {
		return fn()
	}
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return err
	}
	err := fn()
	if prev != "" {
		if _, e2 := v.callNat("DBSELECTAREA", advplrt.NewString(prev)); err == nil {
			err = e2
		}
	}
	return err
}

func (v *VM) a3AreaEmUso(cmd string) error {
	if v.dbEngine == nil || v.currentAlias == "" {
		return advplrt.NewError(cmd + ": não há área de trabalho em uso")
	}
	return nil
}

func (v *VM) registerLeva8a3Cmds(n map[string]nativeFn) {
	// __dbSort(cArq, aCampos, bFor, bWhile, nNext, nRec, lRest): grava em
	// cArq os registros do escopo (padrão ALL) ordenados pelos campos. Cada
	// item é "CAMPO [/A|/D|/C]": /D decrescente, /C sem diferenciar
	// maiúsculas. A ordenação é estável (empate mantém a ordem lida).
	n["__DBSORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("SORT"); err != nil {
			return advplrt.Nil, err
		}
		campos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		type chave struct {
			pos            int
			desc, semCaixa bool
		}
		var chaves []chave
		for _, it := range arr(getArg(args, 1)) {
			txt := strings.ToUpper(advplrt.ToString(it))
			nome, op, _ := strings.Cut(txt, "/")
			pos := a3Indice(campos, nome)
			if pos < 0 {
				return advplrt.Nil, advplrt.NewError("SORT: o campo " + strings.TrimSpace(nome) + " não existe na área " + v.currentAlias)
			}
			op = strings.TrimSpace(op)
			if strings.Trim(op, "ADC") != "" {
				return advplrt.Nil, advplrt.NewError("SORT: opção /" + op + " inválida (use /A, /D ou /C)")
			}
			chaves = append(chaves, chave{pos, strings.Contains(op, "D"), strings.Contains(op, "C")})
		}
		if len(chaves) == 0 {
			return advplrt.Nil, advplrt.NewError("SORT: falta a cláusula ON com os campos")
		}
		var linhas []a3Linha
		if err := v.xbPercorre(a3Escopo(args, 2), false, func() error {
			l, err := v.a3LeLinha(campos)
			linhas = append(linhas, l)
			return err
		}); err != nil {
			return advplrt.Nil, err
		}
		sort.SliceStable(linhas, func(i, j int) bool {
			for _, k := range chaves {
				c := a3Compara(linhas[i][k.pos], linhas[j][k.pos], k.semCaixa)
				if k.desc {
					c = -c
				}
				if c != 0 {
					return c < 0
				}
			}
			return false
		})
		tabela, err := v.a3CriaTabela("SORT", getArg(args, 0), campos, "")
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, v.a3Grava("SORT", tabela, campos, linhas)
	}

	// __dbTotal(cArq, bChave, aCampos, bFor, bWhile, nNext, nRec, lRest):
	// um registro em cArq por grupo de registros CONSECUTIVOS com a mesma
	// chave (a área deve estar na ordem da chave). O registro gravado é o
	// primeiro do grupo que passa no FOR, com os campos numéricos de aCampos
	// somados sobre os que passam; grupo sem nenhum que passe não grava.
	n["__DBTOTAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("TOTAL"); err != nil {
			return advplrt.Nil, err
		}
		bChave := getArg(args, 1)
		if !isBlock(bChave) {
			return advplrt.Nil, advplrt.NewError("TOTAL: falta a cláusula ON com a chave")
		}
		campos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		var soma []int
		for _, it := range arr(getArg(args, 2)) {
			pos := a3Indice(campos, advplrt.ToString(it))
			if pos < 0 {
				return advplrt.Nil, advplrt.NewError("TOTAL: o campo " + advplrt.ToString(it) + " não existe na área " + v.currentAlias)
			}
			if campos[pos].tipo != "N" {
				return advplrt.Nil, advplrt.NewError("TOTAL: o campo " + campos[pos].nome + " não é numérico")
			}
			soma = append(soma, pos)
		}
		esc := a3Escopo(args, 3)
		forB := esc.forB
		esc.forB = nil // o FOR é avaliado aqui: registro fora do FOR não quebra o grupo
		var linhas []a3Linha
		var atual a3Linha
		var chaveAtual advplrt.Value
		temGrupo := false
		fecha := func() {
			if atual != nil {
				linhas = append(linhas, atual)
			}
			atual = nil
		}
		if err := v.xbPercorre(esc, false, func() error {
			k, err := v.callBlockSync(bChave)
			if err != nil {
				return err
			}
			if !temGrupo || a3Compara(k, chaveAtual, false) != 0 || k.Type() != chaveAtual.Type() {
				fecha()
				chaveAtual, temGrupo = k, true
			}
			ok, err := v.xbCond(forB)
			if err != nil || !ok {
				return err
			}
			l, err := v.a3LeLinha(campos)
			if err != nil {
				return err
			}
			if atual == nil {
				atual = l
				return nil
			}
			for _, p := range soma {
				atual[p] = advplrt.NewNumber(advplrt.ToFloat(atual[p]) + advplrt.ToFloat(l[p]))
			}
			return nil
		}); err != nil {
			return advplrt.Nil, err
		}
		fecha()
		tabela, err := v.a3CriaTabela("TOTAL", getArg(args, 0), campos, "")
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, v.a3Grava("TOTAL", tabela, campos, linhas)
	}

	// __dbUpdate(cAlias, bChave, lRandom, bGrava): para cada registro da
	// área cAlias (do topo ao fim), localiza na área corrente o registro de
	// mesma chave e executa bGrava nele. Sem RANDOM, as duas áreas estão na
	// ordem da chave e a corrente avança junto; com RANDOM, DbSeek da chave.
	n["__DBUPDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("UPDATE"); err != nil {
			return advplrt.Nil, err
		}
		origem := xbNomeArea(getArg(args, 0))
		bChave, random, bGrava := getArg(args, 1), advplrt.ToBool(getArg(args, 2)), getArg(args, 3)
		if origem == "" || !isBlock(bChave) {
			return advplrt.Nil, advplrt.NewError("UPDATE: faltam FROM e ON")
		}
		alvo := v.currentAlias
		chaveDe := func() (advplrt.Value, error) { return v.callBlockSync(bChave) }
		if !random {
			if _, err := v.callNat("DBGOTOP"); err != nil {
				return advplrt.Nil, err
			}
		}
		if err := v.a3Na(origem, func() error { _, err := v.callNat("DBGOTOP"); return err }); err != nil {
			return advplrt.Nil, err
		}
		for {
			var fim bool
			var k advplrt.Value
			if err := v.a3Na(origem, func() (err error) {
				if fim = v.dbEngine.EOF(); !fim {
					k, err = chaveDe()
				}
				return err
			}); err != nil {
				return advplrt.Nil, err
			}
			if fim {
				break
			}
			achou := false
			if random {
				r, err := v.callNat("DBSEEK", k)
				if err != nil {
					return advplrt.Nil, err
				}
				achou = advplrt.ToBool(r)
			} else {
				for !v.dbEngine.EOF() {
					ka, err := chaveDe()
					if err != nil {
						return advplrt.Nil, err
					}
					if a3Compara(ka, k, false) >= 0 {
						achou = a3Compara(ka, k, false) == 0
						break
					}
					if _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); err != nil {
						return advplrt.Nil, err
					}
				}
			}
			if achou && isBlock(bGrava) {
				if _, err := v.callBlockSync(bGrava); err != nil {
					return advplrt.Nil, err
				}
			}
			if err := v.a3Na(origem, func() error { _, err := v.callNat("DBSKIP", advplrt.NewNumber(1)); return err }); err != nil {
				return advplrt.Nil, err
			}
		}
		_, err := v.callNat("DBSELECTAREA", advplrt.NewString(alvo))
		return advplrt.Nil, err
	}

	// __dbJoin(cAlias, cArq, aCampos, bFor): grava em cArq um registro para
	// cada par (registro da área corrente, registro de cAlias) que satisfaz
	// bFor, avaliado com a área corrente selecionada. Sem aCampos, os campos
	// da área corrente mais os de cAlias que ela não tem; campo qualificado
	// (`B->NOME`) vem da área indicada, o resto da corrente ou, se não
	// existir nela, de cAlias.
	n["__DBJOIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("JOIN"); err != nil {
			return advplrt.Nil, err
		}
		mestre := v.currentAlias
		detalhe := xbNomeArea(getArg(args, 0))
		if detalhe == "" {
			return advplrt.Nil, advplrt.NewError("JOIN: falta WITH com a área")
		}
		cm, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		var cd []xbCampo
		if err := v.a3Na(detalhe, func() (err error) { cd, err = v.xbEstrutura(); return err }); err != nil {
			return advplrt.Nil, err
		}
		type origemCampo struct {
			deDetalhe bool
			c         xbCampo
		}
		var saida []origemCampo
		lista := arr(getArg(args, 2))
		if len(lista) == 0 {
			for _, c := range cm {
				saida = append(saida, origemCampo{false, c})
			}
			for _, c := range cd {
				if a3Indice(cm, c.nome) < 0 {
					saida = append(saida, origemCampo{true, c})
				}
			}
		}
		for _, it := range lista {
			txt := strings.ToUpper(strings.TrimSpace(advplrt.ToString(it)))
			a, f, qualif := strings.Cut(txt, "->")
			nome := txt
			if qualif {
				nome = strings.TrimSpace(f)
			}
			pm, pd := a3Indice(cm, nome), a3Indice(cd, nome)
			switch {
			case qualif && strings.EqualFold(strings.TrimSpace(a), detalhe) && pd >= 0:
				saida = append(saida, origemCampo{true, cd[pd]})
			case (!qualif || strings.EqualFold(strings.TrimSpace(a), mestre)) && pm >= 0:
				saida = append(saida, origemCampo{false, cm[pm]})
			case !qualif && pd >= 0:
				saida = append(saida, origemCampo{true, cd[pd]})
			default:
				return advplrt.Nil, advplrt.NewError("JOIN: o campo " + txt + " não existe em " + mestre + " nem em " + detalhe)
			}
		}
		campos := make([]xbCampo, len(saida))
		for i, s := range saida {
			campos[i] = s.c
		}
		bFor := getArg(args, 3)
		var linhas []a3Linha
		if err := v.xbPercorre(xbEscopo{all: true}, false, func() error {
			lm, err := v.a3LeLinha(cm)
			if err != nil {
				return err
			}
			var pares []a3Linha
			var recs []int
			err = v.a3Na(detalhe, func() error {
				return v.xbPercorre(xbEscopo{all: true}, false, func() error {
					ld, err := v.a3LeLinha(cd)
					pares = append(pares, ld)
					recs = append(recs, v.dbEngine.RecNo())
					return err
				})
			})
			if err != nil {
				return err
			}
			// o detalhe é reposicionado em cada par para o FOR enxergá-lo
			for i, ld := range pares {
				if err := v.a3Na(detalhe, func() error {
					_, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(recs[i])))
					return err
				}); err != nil {
					return err
				}
				ok, err := v.xbCond(bFor)
				if err != nil {
					return err
				}
				if !ok {
					continue
				}
				l := make(a3Linha, len(saida))
				for j, s := range saida {
					if s.deDetalhe {
						l[j] = ld[a3Indice(cd, s.c.nome)]
					} else {
						l[j] = lm[a3Indice(cm, s.c.nome)]
					}
				}
				linhas = append(linhas, l)
			}
			return nil
		}); err != nil {
			return advplrt.Nil, err
		}
		tabela, err := v.a3CriaTabela("JOIN", getArg(args, 1), campos, "")
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, v.a3Grava("JOIN", tabela, campos, linhas)
	}

	// __dbCopyStruct(cArq, aCampos): tabela vazia com a estrutura da área
	// corrente (só os campos pedidos, se houver lista).
	n["__DBCOPYSTRUCT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("COPY STRUCTURE"); err != nil {
			return advplrt.Nil, err
		}
		todos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		lista := arr(getArg(args, 1))
		campos := xbSelecionaCampos(todos, lista)
		for _, it := range lista {
			if a3Indice(todos, advplrt.ToString(it)) < 0 {
				return advplrt.Nil, advplrt.NewError("COPY STRUCTURE: o campo " + advplrt.ToString(it) + " não existe na área " + v.currentAlias)
			}
		}
		_, err = v.a3CriaTabela("COPY STRUCTURE", getArg(args, 0), campos, "")
		return advplrt.Nil, err
	}

	// __dbCopyXStruct(cArq): tabela de estrutura estendida, um registro por
	// campo da área corrente (FIELD_NAME, FIELD_TYPE, FIELD_LEN, FIELD_DEC).
	n["__DBCOPYXSTRUCT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("COPY STRUCTURE EXTENDED"); err != nil {
			return advplrt.Nil, err
		}
		campos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		tabela, err := v.a3CriaTabela("COPY STRUCTURE EXTENDED", getArg(args, 0), a3StruEstendida, "")
		if err != nil {
			return advplrt.Nil, err
		}
		linhas := make([]a3Linha, len(campos))
		for i, c := range campos {
			linhas[i] = a3Linha{advplrt.NewString(c.nome), advplrt.NewString(c.tipo),
				advplrt.NewNumber(float64(c.tam)), advplrt.NewNumber(float64(c.dec))}
		}
		return advplrt.Nil, v.a3Grava("COPY STRUCTURE EXTENDED", tabela, a3StruEstendida, linhas)
	}

	// __dbCreate(cArq, cDe, cRdd, lNew, cAlias): sem cDe, cria cArq como
	// tabela de estrutura estendida vazia; com cDe, cria cArq com a estrutura
	// descrita nos registros de cDe. Nos dois casos abre cArq (área nova com
	// lNew, senão na área corrente) com o alias pedido.
	n["__DBCREATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil {
			return advplrt.Nil, advplrt.NewError("CREATE: não há banco conectado")
		}
		rdd := "TOPCONN"
		if r := getArg(args, 2); !advplrt.IsNil(r) && strings.TrimSpace(advplrt.ToString(r)) != "" {
			rdd = strings.TrimSpace(advplrt.ToString(r))
		}
		campos := a3StruEstendida
		if de := getArg(args, 1); !advplrt.IsNil(de) && strings.TrimSpace(advplrt.ToString(de)) != "" {
			var err error
			if campos, err = v.a3LeEstendida(xbNomeTabela(advplrt.ToString(de))); err != nil {
				return advplrt.Nil, err
			}
		}
		tabela, err := v.a3CriaTabela("CREATE", getArg(args, 0), campos, rdd)
		if err != nil {
			return advplrt.Nil, err
		}
		alias := advplrt.Value(advplrt.NewString(tabela))
		if a := getArg(args, 4); !advplrt.IsNil(a) && strings.TrimSpace(advplrt.ToString(a)) != "" {
			alias = advplrt.NewString(strings.ToUpper(strings.TrimSpace(advplrt.ToString(a))))
		}
		novo := advplrt.ToBool(getArg(args, 3))
		if !novo && v.currentAlias != "" {
			if _, err := v.callNat("DBCLOSEAREA"); err != nil {
				return advplrt.Nil, err
			}
		}
		_, err = v.callNat("DBUSEAREA", advplrt.NewBool(novo), advplrt.NewString(rdd), advplrt.NewString(tabela), alias,
			advplrt.False, advplrt.False)
		return advplrt.Nil, err
	}

	// __dbList(lOff, aBlocos, lAll, bFor, bWhile, nNext, nRec, lRest,
	// lToPrint, cToFile): uma linha por registro com o número do registro
	// (Str(RecNo(), 7), omitido com OFF), "*" se excluído, e o valor de cada
	// expressão seguido de espaço; sem expressões, todos os campos. LIST
	// (lAll) percorre todos; DISPLAY só o registro corrente, salvo escopo. A
	// saída vai para a saída padrão (QOut), para a impressora (TO PRINTER, o
	// arquivo do SET PRINTER TO) e para o arquivo TO FILE. Formato do
	// Clipper/Harbour; o do Protheus não foi medido.
	n["__DBLIST"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.a3AreaEmUso("LIST"); err != nil {
			return advplrt.Nil, err
		}
		off := advplrt.ToBool(getArg(args, 0))
		blocos := arr(getArg(args, 1))
		if len(blocos) == 0 {
			campos, err := v.xbEstrutura()
			if err != nil {
				return advplrt.Nil, err
			}
			for _, c := range campos {
				b, err := v.callNat("FIELDBLOCK", advplrt.NewString(c.nome))
				if err != nil {
					return advplrt.Nil, err
				}
				blocos = append(blocos, b)
			}
		}
		esc := a3Escopo(args, 3)
		esc.all = advplrt.ToBool(getArg(args, 2)) && esc.whileB == nil && !esc.rest && esc.next == 0
		var restaura func()
		if advplrt.ToBool(getArg(args, 8)) {
			restaura = v.saida().liga(&v.saida().impressoraLigada)
		}
		if arq := getArg(args, 9); !advplrt.IsNil(arq) && strings.TrimSpace(advplrt.ToString(arq)) != "" {
			fim, err := v.saida().abreExtra(advplrt.ToString(arq))
			if err != nil {
				return advplrt.Nil, err
			}
			defer fim()
		}
		if restaura != nil {
			defer restaura()
		}
		err := v.xbPercorre(esc, true, func() error {
			marca := " "
			if d, _ := v.nativeDeleted(); advplrt.ToBool(d) {
				marca = "*"
			}
			if off {
				v.saidaTexto("\n"+marca, false)
			} else {
				v.saidaTexto("\n"+fmt.Sprintf("%7d", v.dbEngine.RecNo())+" "+marca, false)
			}
			for _, b := range blocos {
				val, err := v.callBlockSync(b)
				if err != nil {
					return err
				}
				v.saidaTexto(buildOutputString([]advplrt.Value{val, advplrt.NewString("")}), false)
			}
			return nil
		})
		return advplrt.Nil, err
	}

	// READ: ativa os GETs pendentes (@ ... GET fora de um diálogo), como a
	// ReadModal do Clipper; depois a lista de GETs fica vazia. Sem GETs, não
	// faz nada.
	n["READ_GETS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		dlg := v.saida().readPendente
		v.saida().readPendente = nil
		if dlg == nil || len(dlg.controls) == 0 {
			return advplrt.Nil, nil
		}
		return advplrt.Nil, v.runDialog(dlg)
	}
}

// a3StruEstendida: estrutura da tabela de estrutura estendida do Clipper.
var a3StruEstendida = []xbCampo{{"FIELD_NAME", "C", 10, 0}, {"FIELD_TYPE", "C", 1, 0}, {"FIELD_LEN", "N", 3, 0}, {"FIELD_DEC", "N", 3, 0}}

// a3LeEstendida lê a estrutura descrita numa tabela de estrutura estendida.
func (v *VM) a3LeEstendida(tabela string) ([]xbCampo, error) {
	origem := v.currentAlias
	tmp := "__A3EXT"
	if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(tabela),
		advplrt.NewString(tmp), advplrt.True, advplrt.True); err != nil {
		return nil, advplrt.NewError("CREATE FROM: não abriu " + tabela + ": " + err.Error())
	}
	var campos []xbCampo
	err := v.xbPercorre(xbEscopo{all: true}, false, func() error {
		var l []advplrt.Value
		for _, c := range a3StruEstendida {
			val, err := v.xbValorCampo(c.nome)
			if err != nil {
				return advplrt.NewError("CREATE FROM: " + tabela + " não é estrutura estendida: " + err.Error())
			}
			l = append(l, val)
		}
		c := xbCampo{strings.ToUpper(strings.TrimSpace(advplrt.ToString(l[0]))), strings.ToUpper(strings.TrimSpace(advplrt.ToString(l[1]))),
			int(advplrt.ToFloat(l[2])), int(advplrt.ToFloat(l[3]))}
		if c.tipo == "C" && c.dec > 0 { // texto longo do Clipper: tamanho = LEN + DEC*256
			c.tam += c.dec * 256
			c.dec = 0
		}
		campos = append(campos, c)
		return nil
	})
	_, _ = v.callNat("DBCLOSEAREA")
	if origem != "" {
		_, _ = v.callNat("DBSELECTAREA", advplrt.NewString(origem))
	}
	return campos, err
}
