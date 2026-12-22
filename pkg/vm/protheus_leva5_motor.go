package vm

import (
	"fmt"
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 5 — grupo motor: mutex nomeado, MultLock, memo no SYP e GetSX8Num.

// Trava nomeada em memória do processo: no Protheus o LockByName também vale
// só dentro do AppServer. A de quem terminou sem UnLockByName sai no fim da
// execução (CloseOwnedConnections).
var nameLocks = struct {
	sync.Mutex
	dono map[string]any
}{dono: map[string]any{}}

func tryNameLock(chave string, dono any) bool {
	nameLocks.Lock()
	defer nameLocks.Unlock()
	if d, ok := nameLocks.dono[chave]; ok && d != dono {
		return false
	}
	nameLocks.dono[chave] = dono
	return true
}

func releaseNameLock(chave string, dono any) {
	nameLocks.Lock()
	defer nameLocks.Unlock()
	if nameLocks.dono[chave] == dono {
		delete(nameLocks.dono, chave)
	}
}

func releaseNameLocksOf(dono any) {
	if v, ok := dono.(*VM); ok {
		l6ReleaseNameLocks(v) // travas no License Server (leva 6, convivência)
	}
	nameLocks.Lock()
	defer nameLocks.Unlock()
	for k, d := range nameLocks.dono {
		if d == dono {
			delete(nameLocks.dono, k)
		}
	}
}

// nameLockKey: os mesmos padrões do LockByName medido no Protheus (nome
// enviado ao License Server, ver l6LockName): lEmpresa .T., lFilial .F.,
// caixa do nome preservada e espaço trocado por "_"; lFilial .T. leva a
// empresa junto mesmo com lEmpresa .F..
func (v *VM) nameLockKey(args []advplrt.Value) string {
	flag := func(i int, def bool) bool {
		x := getArg(args, i)
		if advplrt.IsNil(x) {
			return def
		}
		return advplrt.ToBool(x)
	}
	lEmp, lFil := flag(1, true), flag(2, false)
	k := strings.ReplaceAll(getArgString(args, 0, ""), " ", "_")
	if lFil {
		k = v.dynStr("CEMPANT") + "|" + v.dynStr("CFILANT") + "|" + k
	} else if lEmp {
		k = v.dynStr("CEMPANT") + "|" + k
	}
	return k
}

// sypTexto: no SYP a quebra de linha fica gravada como o texto "\13\10".
// ponytail: convenção do Protheus não medida (a base de teste não tem SYP).
const sypQuebra = `\13\10`

// sypOnde: chave na filial corrente do SYP (como o dbSeek(xFilial("SYP")+cChave)).
func (v *VM) sypOnde(chave string) (string, []any, error) {
	fil, err := v.callNat("XFILIAL", advplrt.NewString("SYP"))
	if err != nil {
		return "", nil, catchable(err)
	}
	cf, af := sqlEqTrim("YP_FILIAL", advplrt.ToString(fil))
	ck, ak := sqlEqTrim("YP_CHAVE", chave)
	return cf + " AND " + ck + " AND D_E_L_E_T_ = ' '", append(af, ak...), nil
}

func (v *VM) sypRows(eng SQLEngine, fis, chave string) ([]map[string]string, error) {
	onde, a, err := v.sypOnde(chave)
	if err != nil {
		return nil, err
	}
	return l4Query(eng, "SELECT YP_SEQ, YP_TEXTO FROM "+fis+" WHERE "+onde+" ORDER BY YP_SEQ", a...)
}

func (v *VM) sypDelete(eng SQLEngine, fis, chave string) error {
	onde, a, err := v.sypOnde(chave)
	if err != nil {
		return err
	}
	set := "D_E_L_E_T_ = '*'"
	if v.l4Cols(fis)["R_E_C_D_E_L_"] {
		set += ", R_E_C_D_E_L_ = R_E_C_N_O_"
	}
	return l4Exec(eng, "UPDATE "+fis+" SET "+set+" WHERE "+onde, a...)
}

// msmmLer devolve o memo inteiro, ou a linha nLin quebrada em nTam colunas.
func (v *VM) msmmLer(eng SQLEngine, fis, chave string, nTam, nLin int) (string, error) {
	if strings.TrimSpace(chave) == "" {
		return "", nil
	}
	rows, err := v.sypRows(eng, fis, chave)
	if err != nil {
		return "", l4Err("MSMM: %v", err)
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(strings.TrimRight(rowGet(r, "YP_TEXTO"), " "))
	}
	txt := strings.ReplaceAll(b.String(), sypQuebra, "\r\n")
	if nLin <= 0 || nTam <= 0 {
		return txt, nil
	}
	r, err := v.callNat("MEMOLINE", advplrt.NewString(txt), advplrt.NewNumber(float64(nTam)), advplrt.NewNumber(float64(nLin)))
	if err != nil {
		return "", catchable(err)
	}
	return advplrt.ToString(r), nil
}

// msmmGravar grava o texto em pedaços de nTam e devolve a chave (nova quando
// vazia, pelo GetSXENum do YP_CHAVE).
func (v *VM) msmmGravar(eng SQLEngine, fis, chave, txt string, nTam int, campo string) (string, error) {
	if strings.TrimSpace(chave) == "" {
		c, err := v.getSXENum("SYP", "YP_CHAVE")
		if err != nil {
			return "", catchable(err)
		}
		if err := v.endSX8(true); err != nil {
			return "", catchable(err)
		}
		chave = c
	}
	if err := v.sypDelete(eng, fis, chave); err != nil {
		return "", l4Err("MSMM: %v", err)
	}
	if nTam <= 0 || nTam > 80 {
		nTam = 80 // YP_TEXTO
	}
	fil, err := v.callNat("XFILIAL", advplrt.NewString("SYP"))
	if err != nil {
		return "", catchable(err)
	}
	pedacos := []rune(strings.ReplaceAll(txt, "\r\n", sypQuebra))
	for seq := 1; len(pedacos) > 0; seq++ {
		n := nTam
		if n > len(pedacos) {
			n = len(pedacos)
		}
		// o YP_TEXTO é CHAR e a leitura apara a direita: o pedaço não pode
		// terminar em espaço, então o corte recua até antes dos espaços (que
		// começam o pedaço seguinte). ponytail: uma sequência de espaços
		// maior que nTam perde os que caem no fim do pedaço.
		for n < len(pedacos) && n > 1 && pedacos[n-1] == ' ' {
			n--
		}
		rec, err := mvcNextRecno(eng, fis)
		if err != nil {
			return "", l4Err("MSMM: %v", err)
		}
		texto := string(pedacos[:n])
		pedacos = pedacos[n:]
		if strings.TrimSpace(texto) == "" {
			texto = " " // Oracle: '' vira NULL
		}
		if err := l4Exec(eng, "INSERT INTO "+fis+" (YP_FILIAL, YP_CHAVE, YP_SEQ, YP_TEXTO, YP_CAMPO, D_E_L_E_T_, R_E_C_N_O_) VALUES (?, ?, ?, ?, ?, ' ', ?)",
			advplrt.ToString(fil), chave, fmt.Sprintf("%03d", seq), texto, padR(campo, 10), rec); err != nil {
			return "", l4Err("MSMM: %v", err)
		}
	}
	return chave, nil
}

func (v *VM) registerLeva5Motor(n map[string]nativeFn) {
	// LockByName(cNome, [lEmpresa], [lFilial], [lMayIUseDisk])
	n["LOCKBYNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(tryNameLock(v.nameLockKey(args), v)), nil
	}
	n["UNLOCKBYNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		releaseNameLock(v.nameLockKey(args), v)
		return advplrt.Nil, nil
	}

	// MultLock(cAlias, aChaves, nOrdem): .T. se todas as chaves existem e o
	// registro foi travado. ponytail: a trava do X-Polio é por área (uma só
	// por alias), então travar o último registro achado cobre os demais.
	n["MULTLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.TrimSpace(getArgString(args, 0, ""))
		chaves, _ := getArg(args, 1).(*advplrt.ArrayValue)
		ordem := int(advplrt.ToFloat(getArg(args, 2)))
		if v.dbEngine == nil || alias == "" || chaves == nil {
			return advplrt.False, nil
		}
		ok := true
		err := v.inArea(alias, ordem, func() error {
			for _, c := range chaves.Elements {
				achou, err := v.seekArea(advplrt.ToString(c))
				if err != nil {
					return catchable(err)
				}
				if !achou {
					ok = false
					return nil
				}
			}
			if t, isTry := v.dbEngine.(interface{ TryRecLock() (bool, error) }); isTry {
				var err error
				ok, err = t.TryRecLock()
				return catchable(err)
			}
			ok = v.dbEngine.RecLock() == nil
			return nil
		})
		return advplrt.NewBool(ok), err
	}

	// MSMM(cChave, nTam, nLin, cTexto, nOpc, nTamSize, lWrap, cAlias, cCpoChave)
	// nOpc 1 grava (e põe a chave em cAlias->cCpoChave), 2 apaga, outro lê.
	n["MSMM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		eng, ok := v.tcSQLEngine()
		if !ok {
			if int(advplrt.ToFloat(getArg(args, 4))) == 1 {
				return advplrt.Nil, l4Err("MSMM: sem banco de dados para gravar o memo")
			}
			return advplrt.NewString(""), nil
		}
		fis, err := v.mvcPhys("SYP")
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		chave := getArgString(args, 0, "")
		nTam := int(advplrt.ToFloat(getArg(args, 1)))
		switch int(advplrt.ToFloat(getArg(args, 4))) {
		case 1:
			nova, err := v.msmmGravar(eng, fis, chave, getArgString(args, 3, ""), nTam, getArgString(args, 8, ""))
			if err != nil {
				return advplrt.Nil, err
			}
			alias, campo := strings.TrimSpace(getArgString(args, 7, "")), strings.TrimSpace(getArgString(args, 8, ""))
			if alias != "" && campo != "" && v.dbEngine != nil {
				err = v.withArea(alias, func() error {
					if err := v.dbEngine.RecLock(); err != nil {
						return catchable(err)
					}
					if err := v.dbEngine.FieldPut(campo, advplrt.NewString(nova)); err != nil {
						_ = v.dbEngine.MsUnlock()
						return catchable(err)
					}
					return catchable(v.dbEngine.MsUnlock())
				})
			}
			return advplrt.NewString(nova), err
		case 2:
			if strings.TrimSpace(chave) != "" {
				if err := v.sypDelete(eng, fis, chave); err != nil {
					return advplrt.Nil, l4Err("MSMM: %v", err)
				}
			}
			return advplrt.Nil, nil
		}
		txt, err := v.msmmLer(eng, fis, chave, nTam, int(advplrt.ToFloat(getArg(args, 2))))
		return advplrt.NewString(txt), err
	}

	// GetSX8Num(cAlias, cCampo, ...): o mesmo controle do GetSXENum.
	n["GETSX8NUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := v.getSXENum(getArgString(args, 0, ""), getArgString(args, 1, ""))
		return advplrt.NewString(r), catchable(err)
	}
}
