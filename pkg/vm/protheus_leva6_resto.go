package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerLeva6Resto: funções nativas do AppServer que faltavam.
func (v *VM) registerLeva6Resto(n map[string]nativeFn) {
	// InTransaction(): .T. dentro de Begin Transaction (mesmo estado de InTransact).
	n["INTRANSACTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(len(v.trans) > 0 && !v.tranDisarmed), nil
	}

	// HttpLeaveSession(): sai da sessão HTTP; medido: devolve .T. (sem sessão
	// persistida o X-Polio não tem o que liberar).
	n["HTTPLEAVESESSION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.True, nil
	}

	// FT_FRecno(): número da linha corrente do arquivo texto aberto por
	// FT_FUse (1 no início; 0 sem arquivo).
	n["FT_FRECNO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ftMu.Lock()
		defer ftMu.Unlock()
		if ftCurrent == nil {
			return advplrt.NewNumber(0), nil
		}
		buf := make([]byte, ftCurrent.pos)
		if len(buf) > 0 {
			if _, err := ftCurrent.file.ReadAt(buf, 0); err != nil && int64(len(buf)) > 0 {
				// posição além do fim: conta o que existe
				_ = err
			}
		}
		return advplrt.NewNumber(float64(strings.Count(string(buf), "\n") + 1)), nil
	}

	// MemVarBlock(cNome): bloco get/set da variável de memória (M->cNome).
	n["MEMVARBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(getArg(args, 0))))
		if nome == "" || !identRe.MatchString(nome) {
			return advplrt.Nil, nil
		}
		return v.evalMacroString("{|x| IIf(PCount() == 0, M->" + nome + ", M->" + nome + " := x)}")
	}

	// __DbZap(): apaga todos os registros da área corrente.
	n["__DBZAP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.l6Truncate("")
	}
	// __DbPack(): remove fisicamente os registros marcados como excluídos.
	n["__DBPACK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.l6Truncate("D_E_L_E_T_ = '*'")
	}
}

// l6Truncate apaga linhas da tabela física da área corrente (todas, ou as
// que satisfazem filtro) com SQL portável.
func (v *VM) l6Truncate(filtro string) error {
	if v.currentAlias == "" {
		return advplrt.NewError("não há área de trabalho em uso")
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		return advplrt.NewError("não há banco de dados conectado")
	}
	tab := v.dbGenPhysTable()
	if !identRe.MatchString(tab) {
		return advplrt.NewError("tabela inválida: " + tab)
	}
	q := "DELETE FROM " + tab
	if filtro != "" {
		q += " WHERE " + filtro
	}
	if err := eng.Exec(q); err != nil {
		return catchable(err)
	}
	return nil
}
