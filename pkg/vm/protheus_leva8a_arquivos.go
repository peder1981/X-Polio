package vm

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Comandos de banco que movem dados entre áreas e arquivos (leva 8, frente A):
// INDEX ON, COPY TO, APPEND FROM, COPY TO MEMORY.

// xbCampo: campo da estrutura da área ({nome, tipo, tamanho, decimais}).
type xbCampo struct {
	nome, tipo string
	tam, dec   int
}

var xbCamposSistema = map[string]bool{"D_E_L_E_T_": true, "R_E_C_N_O_": true, "R_E_C_D_E_L_": true}

// xbEstrutura devolve os campos de usuário da área corrente (sem as colunas
// de controle do Protheus), na ordem da estrutura.
func (v *VM) xbEstrutura() ([]xbCampo, error) {
	r, err := v.callNat("DBSTRUCT")
	if err != nil {
		return nil, err
	}
	var out []xbCampo
	for _, it := range arr(r) {
		f := arr(it)
		if len(f) < 4 {
			continue
		}
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(f[0])))
		if xbCamposSistema[nome] {
			continue
		}
		out = append(out, xbCampo{nome, strings.ToUpper(advplrt.ToString(f[1])), int(advplrt.ToFloat(f[2])), int(advplrt.ToFloat(f[3]))})
	}
	return out, nil
}

// xbSelecionaCampos aplica a lista FIELDS (vazia = todos).
func xbSelecionaCampos(todos []xbCampo, lista []advplrt.Value) []xbCampo {
	if len(lista) == 0 {
		return todos
	}
	var out []xbCampo
	for _, l := range lista {
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(l)))
		for _, c := range todos {
			if c.nome == nome {
				out = append(out, c)
			}
		}
	}
	return out
}

// brancoNoEof: no EOF (registro fantasma) o Protheus devolve o branco do
// tipo do campo — C com espaços no tamanho, N 0, D vazia, L .F. — e não
// Nil (medido). Só consulta a estrutura quando o motor não tem o valor.
func (v *VM) brancoNoEof(campo string, val advplrt.Value) advplrt.Value {
	if !advplrt.IsNil(val) || v.dbEngine == nil || !v.dbEngine.EOF() {
		return val
	}
	est, err := v.xbEstrutura()
	if err != nil {
		return val
	}
	campo = strings.ToUpper(strings.TrimSpace(campo))
	for _, c := range est {
		if c.nome != campo {
			continue
		}
		// o tipo declarado (TCSetField, campos D/L da tabela temporária)
		// vence o da coluna física
		if ft, ok := v.fieldTypes[strings.ToUpper(strings.TrimSpace(v.currentAlias))][campo]; ok {
			c.tipo = ft.cType
		}
		return xbBranco(c)
	}
	return val
}

// xbValorCampo lê o campo da área corrente como o programa o enxerga.
func (v *VM) xbValorCampo(nome string) (advplrt.Value, error) {
	val, err := v.dbEngine.FieldGet(nome)
	if err != nil {
		return advplrt.Nil, err
	}
	return v.tcField("", nome, val)
}

// xbBranco: valor em branco do tipo do campo (COPY TO MEMORY ... BLANK).
func xbBranco(c xbCampo) advplrt.Value {
	switch c.tipo {
	case "N":
		return advplrt.NewNumber(0)
	case "L":
		return advplrt.False
	case "D":
		return advplrt.NewDate(time.Time{})
	}
	return advplrt.NewString(strings.Repeat(" ", max(c.tam, 0)))
}

// xbTextoCampo: o valor como o COPY TO SDF/DELIMITED o grava (largura fixa
// no SDF). Datas em AAAAMMDD, lógico T/F. Formato dos campos delimitados
// (número sem espaços à esquerda, texto sem brancos à direita): não medido.
func xbTextoCampo(c xbCampo, val advplrt.Value, sdf bool, delim string) string {
	var t string
	switch c.tipo {
	case "N":
		if sdf {
			return fmt.Sprintf("%*.*f", c.tam, c.dec, advplrt.ToFloat(val))
		}
		return strings.TrimSpace(fmt.Sprintf("%.*f", c.dec, advplrt.ToFloat(val)))
	case "D":
		t = "        "
		if d, ok := val.(*advplrt.DateValue); ok && !d.Val.IsZero() {
			t = d.Val.Format("20060102")
		} else if s, ok := val.(*advplrt.StringValue); ok && len(strings.TrimSpace(s.Val)) >= 8 {
			t = strings.ReplaceAll(strings.TrimSpace(s.Val), "-", "")[:8]
		}
		if !sdf {
			return strings.TrimRight(t, " ")
		}
		return t
	case "L":
		if advplrt.ToBool(val) {
			return "T"
		}
		return "F"
	}
	t = advplrt.ToString(val)
	if sdf {
		r := []rune(t)
		if len(r) > c.tam {
			r = r[:c.tam]
		}
		return string(r) + strings.Repeat(" ", max(c.tam-len(r), 0))
	}
	return delim + strings.TrimRight(t, " ") + delim
}

// xbValorTexto converte o texto lido de SDF/DELIMITED para o tipo do campo.
func (v *VM) xbValorTexto(c xbCampo, s string) (advplrt.Value, error) {
	switch c.tipo {
	case "N":
		f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return advplrt.NewNumber(f), nil
	case "D":
		return v.sqlToTrbVal(strings.TrimSpace(s), "D")
	case "L":
		return v.sqlToTrbVal(s, "L")
	}
	return advplrt.NewString(s), nil
}

// xbDivideDelimitado separa uma linha DELIMITED: campos por vírgula, texto
// entre o delimitador (aspas por padrão).
func xbDivideDelimitado(linha, delim string) []string {
	var out []string
	var cur strings.Builder
	emTexto := false
	d := delim
	if d == "" {
		d = `"`
	}
	for i := 0; i < len(linha); i++ {
		ch := string(linha[i])
		switch {
		case ch == d:
			emTexto = !emTexto
		case ch == "," && !emTexto:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteString(ch)
		}
	}
	return append(out, cur.String())
}

// xbAnexa inclui um registro na área do alias e trava para gravação; fn
// preenche e o MsUnlock persiste.
func (v *VM) xbAnexa(alias string, fn func() error) error {
	return v.withArea(alias, func() error {
		if err := v.dbEngine.Append(); err != nil {
			return err
		}
		locked := false
		if l, ok := v.dbEngine.(interface{ IsRecLocked() bool }); ok {
			locked = l.IsRecLocked()
		}
		if !locked {
			if err := v.dbEngine.RecLock(); err != nil {
				return err
			}
		}
		err := fn()
		if _, e2 := v.callNat("MSUNLOCK"); err == nil {
			err = e2
		}
		// grava a inclusão (sem isso o buffer segue "em inclusão" e a
		// reabertura da tabela devolve o buffer, não o banco)
		if _, e2 := v.callNat("DBCOMMIT"); err == nil {
			err = e2
		}
		return err
	})
}

func xbNomeTabela(arq string) string {
	b := filepath.Base(strings.ReplaceAll(arq, "\\", "/"))
	return strings.ToUpper(strings.TrimSuffix(b, filepath.Ext(b)))
}

func (v *VM) registerLeva8aArquivos(n map[string]nativeFn) {
	// INDEX ON chave [TAG t] [FOR c] TO arq: ordem temporária pela chave
	// (como IndRegua) e, com FOR, filtro da área. UNIQUE e DESCENDING não
	// são suportados pelo índice temporário: dão erro em vez de ordenar errado.
	n["INDEX_ON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil || v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("INDEX ON: não há área de trabalho em uso")
		}
		for _, f := range arr(getArg(args, 6)) {
			if t := advplrt.ToString(f); t == "UNIQUE" || t == "DESCENDING" {
				return advplrt.Nil, advplrt.NewError("INDEX ON ... " + t + " não é suportado pelo índice temporário")
			}
		}
		oe, ok := v.dbEngine.(orderKeyEngine)
		if !ok {
			return advplrt.Nil, advplrt.NewError("INDEX ON: o banco conectado não aceita índice temporário")
		}
		nome := advplrt.ToString(getArg(args, 5))
		if advplrt.IsNil(getArg(args, 5)) || nome == "" {
			nome = advplrt.ToString(getArg(args, 4))
		}
		if advplrt.IsNil(getArg(args, 4)) && advplrt.IsNil(getArg(args, 5)) {
			nome = advplrt.ToString(getArg(args, 0))
		}
		ordem := "R" + strings.ToUpper(strings.TrimSpace(nome))
		oe.SetOrderKey(ordem, keyParts(advplrt.ToString(getArg(args, 0))))
		if isBlock(getArg(args, 3)) {
			if _, err := v.callNat("DBSETFILTER", args[3], getArg(args, 2)); err != nil {
				return advplrt.Nil, err
			}
		}
		oe.SetOrder(ordem)
		return advplrt.Nil, v.dbEngine.GoTop()
	}

	// COPY alias TO MEMORY [nome] [BLANK]: as variáveis de memória M->CAMPO
	// com o registro corrente (ou em branco), como o RegToMemory; com nome,
	// também um array com os valores. Efeito inferido: não medido.
	n["COPY_TO_MEMORY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := xbNomeArea(getArg(args, 0))
		var vals []advplrt.Value
		err := v.withArea(alias, func() error {
			campos, err := v.xbEstrutura()
			if err != nil {
				return err
			}
			branco := advplrt.ToBool(getArg(args, 2))
			for _, c := range campos {
				var val advplrt.Value
				if branco || v.dbEngine.EOF() {
					val = xbBranco(c)
				} else if val, err = v.xbValorCampo(c.nome); err != nil {
					return err
				}
				v.dynEnv[c.nome] = val
				vals = append(vals, val)
			}
			return nil
		})
		if err == nil && !advplrt.IsNil(getArg(args, 1)) {
			v.dynEnv[strings.ToUpper(advplrt.ToString(args[1]))] = advplrt.NewArray(vals)
		}
		return advplrt.Nil, err
	}

	// COPY TO arq [escopo] [FIELDS ...] [SDF | DELIMITED [WITH d]]: SDF e
	// DELIMITED gravam texto; sem formato, o arquivo é uma tabela nova com a
	// estrutura da área (DbCreate).
	n["COPY_TO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil || v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("COPY TO: não há área de trabalho em uso")
		}
		dest := advplrt.ToString(getArg(args, 0))
		op := arr(getArg(args, 2))
		for len(op) < 4 {
			op = append(op, advplrt.Nil)
		}
		todos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		campos := xbSelecionaCampos(todos, arr(op[1]))
		formato := strings.ToUpper(advplrt.ToString(op[2]))
		esc := xbLeEscopo(getArg(args, 1))
		if formato == "SDF" || formato == "DELIMITED" {
			delim := `"`
			if !advplrt.IsNil(op[3]) {
				delim = advplrt.ToString(op[3])
			}
			f, err := os.Create(normPath(dest))
			if err != nil {
				return advplrt.Nil, advplrt.NewError("COPY TO: " + err.Error())
			}
			w := bufio.NewWriter(f)
			err = v.xbPercorre(esc, false, func() error {
				partes := make([]string, len(campos))
				for i, c := range campos {
					val, err := v.xbValorCampo(c.nome)
					if err != nil {
						return err
					}
					partes[i] = xbTextoCampo(c, val, formato == "SDF", delim)
				}
				sep := ","
				if formato == "SDF" {
					sep = ""
				}
				_, err := w.WriteString(strings.Join(partes, sep) + "\r\n")
				return err
			})
			if e2 := w.Flush(); err == nil {
				err = e2
			}
			if e2 := f.Close(); err == nil {
				err = e2
			}
			return advplrt.Nil, err
		}
		// tabela nova com a estrutura da área
		origem := v.currentAlias
		novo := xbNomeTabela(dest)
		stru := make([]advplrt.Value, len(campos))
		for i, c := range campos {
			stru[i] = advplrt.NewArray([]advplrt.Value{advplrt.NewString(c.nome), advplrt.NewString(c.tipo),
				advplrt.NewNumber(float64(c.tam)), advplrt.NewNumber(float64(c.dec))})
		}
		if _, err := v.callNat("DBCREATE", advplrt.NewString(novo), advplrt.NewArray(stru), advplrt.NewString("TOPCONN")); err != nil {
			return advplrt.Nil, err
		}
		tmp := "__CPYDST"
		if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(novo), advplrt.NewString(tmp), advplrt.False, advplrt.False); err != nil {
			return advplrt.Nil, advplrt.NewError("COPY TO: não criou a tabela " + novo + ": " + err.Error())
		}
		v.callNat("DBSELECTAREA", advplrt.NewString(origem))
		err = v.xbPercorre(esc, false, func() error {
			vals := make([]advplrt.Value, len(campos))
			for i, c := range campos {
				val, err := v.xbValorCampo(c.nome)
				if err != nil {
					return err
				}
				vals[i] = val
			}
			return v.xbAnexa(tmp, func() error {
				for i, c := range campos {
					if err := v.dbEngine.FieldPut(c.nome, vals[i]); err != nil {
						return err
					}
				}
				return nil
			})
		})
		v.callNat("DBSELECTAREA", advplrt.NewString(tmp))
		v.callNat("DBCLOSEAREA")
		v.callNat("DBSELECTAREA", advplrt.NewString(origem))
		return advplrt.Nil, err
	}

	// APPEND FROM arq [escopo] [FIELDS ...] [SDF | DELIMITED [WITH d]]:
	// texto lê uma linha por registro; sem formato, a origem é uma tabela
	// (alias aberto ou nome) cujas colunas em comum são copiadas. FOR/WHILE
	// valem sobre os registros da origem; com SDF/DELIMITED não são aceitos.
	n["APPEND_FROM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.dbEngine == nil || v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("APPEND FROM: não há área de trabalho em uso")
		}
		origem := advplrt.ToString(getArg(args, 0))
		op := arr(getArg(args, 2))
		for len(op) < 4 {
			op = append(op, advplrt.Nil)
		}
		esc := xbLeEscopo(getArg(args, 1))
		destino := v.currentAlias
		todos, err := v.xbEstrutura()
		if err != nil {
			return advplrt.Nil, err
		}
		campos := xbSelecionaCampos(todos, arr(op[1]))
		formato := strings.ToUpper(advplrt.ToString(op[2]))
		if formato == "SDF" || formato == "DELIMITED" {
			if esc.forB != nil || esc.whileB != nil || esc.next > 0 || esc.rec > 0 {
				return advplrt.Nil, advplrt.NewError("APPEND FROM " + formato + ": FOR, WHILE, NEXT e RECORD não são suportados")
			}
			delim := `"`
			if !advplrt.IsNil(op[3]) {
				delim = advplrt.ToString(op[3])
			}
			f, err := os.Open(normPath(origem))
			if err != nil {
				return advplrt.Nil, advplrt.NewError("APPEND FROM: " + err.Error())
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<24)
			for sc.Scan() {
				linha := strings.TrimRight(sc.Text(), "\r")
				var partes []string
				if formato == "SDF" {
					r := []rune(linha)
					pos := 0
					for _, c := range campos {
						fim := min(pos+c.tam, len(r))
						if pos > len(r) {
							pos = len(r)
						}
						partes = append(partes, string(r[pos:fim]))
						pos += c.tam
					}
				} else {
					partes = xbDivideDelimitado(linha, delim)
				}
				err := v.xbAnexa(destino, func() error {
					for i, c := range campos {
						if i >= len(partes) {
							break
						}
						val, err := v.xbValorTexto(c, partes[i])
						if err != nil {
							return err
						}
						if err := v.dbEngine.FieldPut(c.nome, val); err != nil {
							return err
						}
					}
					return nil
				})
				if err != nil {
					return advplrt.Nil, err
				}
			}
			return advplrt.Nil, sc.Err()
		}
		// origem é tabela: sem filtro algum, a cópia em bloco do DbApp
		if esc.vazio() && len(campos) == len(todos) {
			if _, err := v.callNat("__DBAPP", advplrt.NewString(origem)); err != nil {
				return advplrt.Nil, err
			}
			// a cópia em bloco é SQL direto: relê a área para ver os novos registros
			_, err := v.callNat("DBSELECTAREA", advplrt.NewString(destino))
			return advplrt.Nil, err
		}
		tmp := "__APPSRC"
		nomeOrig := xbNomeTabela(origem)
		if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(nomeOrig), advplrt.NewString(tmp), advplrt.True, advplrt.True); err != nil {
			return advplrt.Nil, advplrt.NewError("APPEND FROM: não abriu " + nomeOrig + ": " + err.Error())
		}
		var comuns []xbCampo
		var err2 error
		if _, err2 = v.callNat("DBSELECTAREA", advplrt.NewString(tmp)); err2 == nil {
			var oc []xbCampo
			if oc, err2 = v.xbEstrutura(); err2 == nil {
				for _, c := range campos {
					for _, o := range oc {
						if o.nome == c.nome {
							comuns = append(comuns, c)
						}
					}
				}
			}
		}
		if err2 == nil {
			err2 = v.xbPercorre(esc, false, func() error {
				vals := make([]advplrt.Value, len(comuns))
				for i, c := range comuns {
					val, err := v.xbValorCampo(c.nome)
					if err != nil {
						return err
					}
					vals[i] = val
				}
				return v.xbAnexa(destino, func() error {
					for i, c := range comuns {
						if err := v.dbEngine.FieldPut(c.nome, vals[i]); err != nil {
							return err
						}
					}
					return nil
				})
			})
		}
		v.callNat("DBSELECTAREA", advplrt.NewString(tmp))
		v.callNat("DBCLOSEAREA")
		v.callNat("DBSELECTAREA", advplrt.NewString(destino))
		return advplrt.Nil, err2
	}
}
