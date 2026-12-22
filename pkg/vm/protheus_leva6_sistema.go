package vm

import (
	"path"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo sistema.

// l6glbLock é a trava das variáveis globais (GlbLock/GlbUnlock). Uma por
// conjunto de globais (as VMs filhas compartilham o mesmo mutex de globais),
// com dono por VM: o dono pode chamar GlbLock de novo sem travar (medido: .T.).
type l6glbLock struct {
	mu    sync.Mutex
	free  chan struct{} // sinaliza liberação
	owner *VM
}

// l6glbTimeout limita a espera: no Protheus a trava some com a thread dona;
// aqui um job que termine segurando a trava não pode travar os demais.
const l6glbTimeout = 30 * time.Second

var l6glbLocks sync.Map // *sync.Mutex (globais) -> *l6glbLock

func (v *VM) l6glb() *l6glbLock {
	l, _ := l6glbLocks.LoadOrStore(v.globalVarsSingleMu, &l6glbLock{free: make(chan struct{}, 1)})
	return l.(*l6glbLock)
}

func (l *l6glbLock) lock(v *VM) bool {
	deadline := time.After(l6glbTimeout)
	for {
		l.mu.Lock()
		if l.owner == nil || l.owner == v {
			l.owner = v
			l.mu.Unlock()
			return true
		}
		l.mu.Unlock()
		select {
		case <-l.free:
		case <-time.After(50 * time.Millisecond):
		case <-deadline:
			return false
		}
	}
}

func (l *l6glbLock) unlock(v *VM) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner != v {
		return false
	}
	l.owner = nil
	select {
	case l.free <- struct{}{}:
	default:
	}
	return true
}

// l6glbClear apaga das globais (simples e múltiplas) os nomes que casam com o
// padrão (* e ? como curinga, diferencia maiúsculas) e devolve quantas apagou.
func (v *VM) l6glbClear(pat string) int {
	n := 0
	v.globalVarsSingleMu.Lock()
	for k := range v.globalVarsSingle {
		if ok, _ := path.Match(pat, k); ok {
			delete(v.globalVarsSingle, k)
			n++
		}
	}
	v.globalVarsSingleMu.Unlock()
	v.globalVarsMultiMu.Lock()
	for k := range v.globalVarsMulti {
		if ok, _ := path.Match(pat, k); ok {
			delete(v.globalVarsMulti, k)
			n++
		}
	}
	v.globalVarsMultiMu.Unlock()
	return n
}

func (v *VM) registerLeva6Sistema(n map[string]nativeFn) {
	n["GLBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.l6glb().lock(v)), nil
	}
	n["GLBUNLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.l6glb().unlock(v)), nil
	}
	// ClearGlbValue(cNome): apaga a global e devolve quantas apagou; aceita
	// curinga; sem argumento ou de tipo errado é erro de execução.
	n["CLEARGLBVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return nil, advplrt.NewError("ClearGlbValue: esperado caractere")
		}
		return advplrt.NewNumber(float64(v.l6glbClear(advplrt.ToString(s)))), nil
	}

	// Ambiente de servidor: o X-Polio roda sem AppServer, sem Telnet, sem
	// conexão segura, sem plugin e sem Web job.
	for _, nome := range []string{"ISTELNET", "ISSECURE", "ISPLUGIN", "FWGETRUNSCHEDULE"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	}
	n["GETWEBJOB"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString(""), nil }
	n["RPCDISCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// WaitRunSrv(cCmd, lWait, cPath): executa no servidor SEM shell (mesma
	// análise de linha do WaitRun, com aspas e redirecionamentos feitos em Go,
	// logo sem injeção de comando). .T. se o programa foi iniciado, qualquer
	// que seja o código de saída (medido); .F. se não existe. cPath é ignorado
	// no Linux pelo Protheus (medido com diretório inexistente → .T.).
	n["WAITRUNSRV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) < 3 {
			return nil, advplrt.NewError("WaitRunSrv: esperados 3 parâmetros")
		}
		cmd := advplrt.ToString(args[0])
		if !advplrt.ToBool(args[1]) {
			go v.callNat("WAITRUN", advplrt.NewString(cmd))
			return advplrt.True, nil
		}
		r, err := v.callNat("WAITRUN", advplrt.NewString(cmd))
		if err != nil {
			return nil, catchable(err)
		}
		return advplrt.NewBool(advplrt.ToFloat(r) != -1), nil
	}

	// GetSpName(cProg, cEmp): nome da stored procedure = programa + "_" + empresa.
	n["GETSPNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(getArgString(args, 0, "") + "_" + getArgString(args, 1, "")), nil
	}
	// KillApp(): fora de um AppServer com SmartClient não há aplicação a
	// encerrar; no job do Protheus devolve .F. e a execução segue (medido).
	n["KILLAPP"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	// Sem efeito observável fora do AppServer (medido: retorno Nil / vazio).
	for _, nome := range []string{"DELCLASSINTF", "PROCLOGINI", "PROCLOGATU"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	}
	n["FMAKELOG"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString(""), nil }
	// DisarmTransactions(): desarma a transação aberta (se houver) e devolve .T.
	n["DISARMTRANSACTIONS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := v.callNat("DISARMTRANSACTION"); err != nil {
			return nil, catchable(err)
		}
		return advplrt.True, nil
	}
}
