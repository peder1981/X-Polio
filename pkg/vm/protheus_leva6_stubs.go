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
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6stModos devolve os modos de compartilhamento (empresa, unidade, filial)
// do alias no SX2 (X2_MODOEMP, X2_MODOUN, X2_MODO). achou=false quando o
// dicionário não existe; existe=false quando o alias não está nele. A chave
// compara exata (medido: xFilial("a11") e xFilial(" A11 ") não acham A11).
func (v *VM) l6stModos(alias string) (modos [3]string, achou, existe bool, err error) {
	have := v.l4Cols("SX2")
	if !have["X2_CHAVE"] || !have["X2_MODO"] {
		return modos, false, false, nil
	}
	if alias == "" || strings.TrimSpace(alias) != alias {
		return modos, true, false, nil
	}
	cols := "X2_CHAVE, X2_MODO"
	for _, c := range []string{"X2_MODOUN", "X2_MODOEMP"} {
		if have[c] {
			cols += ", " + c
		}
	}
	rows, err := v.l4Rows("SELECT "+cols+" FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
	if err != nil {
		return modos, true, false, catchable(err)
	}
	for _, r := range rows {
		if strings.TrimSpace(rowGet(r, "X2_CHAVE")) != alias {
			continue // banco com collation sem caixa (MSSQL/MySQL)
		}
		m := func(c string) string {
			return strings.ToUpper(strings.TrimSpace(rowGet(r, c)))
		}
		modos = [3]string{m("X2_MODOEMP"), m("X2_MODOUN"), m("X2_MODO")}
		// Sem as colunas de empresa/unidade (dicionário antigo) valem o X2_MODO.
		for i := 0; i < 2; i++ {
			if modos[i] == "" {
				modos[i] = modos[2]
			}
		}
		return modos, true, true, nil
	}
	return modos, true, false, nil
}

// l6stFilial monta a filial da tabela: o código (cFil ou cFilAnt) no
// tamanho da filial, com a parte de cada nível (empresa, unidade, filial do
// leiaute do SM0) mantida se o modo do nível é "E" e em branco se "C".
func (v *VM) l6stFilial(fil string, modos [3]string) (string, error) {
	tam := l6uSizeFil(v)
	if tam <= 0 {
		tam = len(fil)
	}
	fil = padR(fil, tam)
	if modos[0] == "E" && modos[1] == "E" && modos[2] == "E" {
		return fil, nil
	}
	if modos[0] != "E" && modos[1] != "E" && modos[2] != "E" {
		return strings.Repeat(" ", tam), nil
	}
	_, n, err := v.l6uLayout(v.dynStr("CEMPANT"))
	if err != nil {
		return "", err
	}
	if n[0]+n[1]+n[2] == 0 {
		n = [3]int{0, 0, tam} // sem leiaute: o código todo é a filial
	}
	b := []byte(fil)
	ini := 0
	for p := 0; p < 3; p++ {
		for i := ini; i < ini+n[p] && i < len(b); i++ {
			if modos[p] != "E" {
				b[i] = ' '
			}
		}
		ini += n[p]
	}
	for i := ini; i < len(b); i++ { // além do leiaute segue o modo da filial
		if modos[2] != "E" {
			b[i] = ' '
		}
	}
	return string(b), nil
}

// l6stAliasArg: o alias do argumento i; ausente, Nil ou vazio vale o alias
// corrente (medido: xFilial() com A11 selecionada = "01").
func (v *VM) l6stAliasArg(args []advplrt.Value, i int) string {
	if s, ok := getArg(args, i).(*advplrt.StringValue); ok && s.Val != "" {
		return s.Val
	}
	return v.currentAlias
}

// l6stFilArg: o código de filial do argumento i; vazio ou não caractere
// vale cFilAnt (medido: xFilial("A11", "") = cFilAnt).
func (v *VM) l6stFilArg(args []advplrt.Value, i int) string {
	if s, ok := getArg(args, i).(*advplrt.StringValue); ok && s.Val != "" {
		return s.Val
	}
	if f := v.dynStr("CFILANT"); f != "" {
		return f
	}
	return strings.TrimSpace(v.filialAtiva)
}

// l6stXFilial: xFilial(cAlias, cFil) e FWxFilial(cAlias, cFil, cModoEmp,
// cModoUn, cModoFil). Com SX2 segue o Protheus (medido); sem dicionário,
// a filial da sessão do X-Polio (RpcSetEnv de 6 posições/X2_FILIAL_COMPART)
// quando houver, senão compartilhada (brancos no tamanho da filial), como
// o Protheus faz para tabela fora do SX2.
func (v *VM) l6stXFilial(args []advplrt.Value, fw bool) (advplrt.Value, error) {
	alias := v.l6stAliasArg(args, 0)
	fil := v.l6stFilArg(args, 1)
	modos, dic, existe, err := v.l6stModos(alias)
	if err != nil {
		return advplrt.Nil, err
	}
	if fw {
		for i := 0; i < 3; i++ {
			if s, ok := getArg(args, 2+i).(*advplrt.StringValue); ok && strings.TrimSpace(s.Val) != "" {
				modos[i] = strings.ToUpper(strings.TrimSpace(s.Val))
				existe = true
			}
		}
		if alias == "" && !existe && dic {
			// medido: FWxFilial("") e FWxFilial() sem área = cFilAnt
			modos, existe = [3]string{"C", "C", "E"}, true
		}
	}
	if !existe {
		if !dic && v.filialAtiva != "" {
			sqlEng, _ := v.dbEngine.(SQLEngine)
			return advplrt.NewString(v.resolveFilial(sqlEng, alias)), nil
		}
		return advplrt.NewString(strings.Repeat(" ", l6uSizeFil(v))), nil
	}
	s, err := v.l6stFilial(fil, modos)
	if err != nil {
		return advplrt.Nil, err
	}
	return advplrt.NewString(s), nil
}

// l6stModeAccess: FWModeAccess(cAlias, nNivel) — o modo ("C"/"E") do nível
// 1 empresa, 2 unidade, 3 filial (padrão). Medido: alias fora do SX2 "C";
// alias "" C/C/E; sem alias nem área "E"; nível fora de 1..3 "".
func (v *VM) l6stModeAccess(args []advplrt.Value) (advplrt.Value, error) {
	nivel := 3
	if x := getArg(args, 1); !advplrt.IsNil(x) {
		nivel = int(advplrt.ToFloat(x))
	}
	if nivel < 1 || nivel > 3 {
		return advplrt.NewString(""), nil
	}
	alias := ""
	switch a := getArg(args, 0).(type) {
	case *advplrt.StringValue:
		alias = a.Val
	default:
		if alias = v.currentAlias; alias == "" {
			return advplrt.NewString("E"), nil
		}
	}
	if alias == "" {
		return advplrt.NewString([3]string{"C", "C", "E"}[nivel-1]), nil
	}
	modos, _, existe, err := v.l6stModos(alias)
	if err != nil {
		return advplrt.Nil, err
	}
	if !existe || modos[nivel-1] == "" {
		return advplrt.NewString("C"), nil
	}
	return advplrt.NewString(modos[nivel-1]), nil
}
