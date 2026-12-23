package vm

import (
	"fmt"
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

	// TCConType(cTipo): define o tipo de conexão com o DBAccess (APPC, TCPIP ou
	// NPIPE, sem distinguir caixa); devolve NIL. Tipo inválido e argumento
	// não-texto dão erro, com a mensagem do Protheus.
	n["TCCONTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected C->N, function TCConType")
		}
		switch strings.ToUpper(strings.TrimSpace(a.Val)) {
		case "APPC", "TCPIP", "NPIPE":
			return advplrt.Nil, nil
		}
		return advplrt.Nil, advplrt.NewError("Undefined type '" + a.Val + "' - DB connection (ConType) - Valid Values: APPC, TCPIP and NPIPE. Verify \\BIN\\appserver.ini")
	}

	// JobInfo(): lista os jobs do AppServer. O X-Polio não tem pool de jobs
	// do servidor (o Protheus devolve um vetor por job, ignorando os
	// argumentos): devolve o vetor vazio.
	n["JOBINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewArray(nil), nil
	}

	// Classificar(...): medido devolvendo NIL para vetor, vazio e sem argumento.
	n["CLASSIFICAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, nil
	}

	// __TimeSub(cHora1, cHora2) -> "HH:MM" de cHora1 - cHora2. Segundos são
	// ignorados; minutos de um dígito valem dezenas ("1:5" = 1:50); texto sem
	// número vale 0; o sinal vai nas horas (com 0 hora o sinal se perde).
	n["__TIMESUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := l6HoraMin(advplrt.ToString(getArg(args, 0)))
		b := l6HoraMin(advplrt.ToString(getArg(args, 1)))
		d := a - b
		sinal := 1
		if d < 0 {
			sinal, d = -1, -d
		}
		return advplrt.NewString(fmt.Sprintf("%02d:%02d", sinal*(d/60), d%60)), nil
	}

	// __DbZap(): apaga todos os registros da área corrente.
	n["__DBZAP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.l6Truncate("", "ZAP")
	}
	// __DbPack(): remove fisicamente os registros marcados como excluídos.
	n["__DBPACK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.l6Truncate("D_E_L_E_T_ = '*'", "PACK")
	}
}

// l6Truncate apaga linhas da tabela física da área corrente (todas, ou as
// que satisfazem filtro) com SQL portável. Exige a área aberta em modo
// exclusivo (DbUseArea com lShared .F.): sem isso, pela bridge do DBAccess
// apagaria a tabela real do ERP em uso. A mensagem segue o RDD xBase; o
// erro com área compartilhada não foi medido no Protheus (apagaria dados).
func (v *VM) l6Truncate(filtro, op string) error {
	if v.currentAlias == "" {
		return advplrt.NewError("não há área de trabalho em uso")
	}
	s := v.dbGenStateFor()
	s.mu.Lock()
	excl := s.excl[strings.ToUpper(v.currentAlias)]
	s.mu.Unlock()
	if !excl {
		return advplrt.NewError(op + " requires exclusive use")
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		return advplrt.NewError("não há banco de dados conectado")
	}
	tab := v.physAlias(v.currentAlias)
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
	// os registros já carregados na área ficaram para trás: recarrega, para
	// RecCount()/Eof() refletirem o ZAP/PACK sem precisar de novo DbSelectArea
	if v.dbEngine != nil {
		return v.dbEngine.SelectArea(tab)
	}
	return nil
}

// l6Digitos devolve o número formado pelos dígitos iniciais de s (0 sem eles).
func l6Digitos(s string) int {
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// l6HoraMin converte "HH:MM[:SS]" em minutos.
func l6HoraMin(s string) int {
	p := strings.Split(strings.TrimSpace(s), ":")
	h := l6Digitos(p[0])
	m := 0
	if len(p) > 1 {
		mm := p[1]
		if len(mm) > 2 {
			mm = mm[:2]
		}
		if len(mm) == 1 {
			mm += "0"
		}
		m = l6Digitos(mm)
	}
	return h*60 + m
}
