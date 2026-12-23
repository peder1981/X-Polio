package vm

import (
	"fmt"
	"strings"
)

// Cache por VM do dicionário que xFilial/FWxFilial/FWSizeFilial consultam
// (modos do SX2 por alias, leiaute do SM0, tamanho da filial no SX3). Sem
// ele cada xFilial faz várias consultas, e dentro de um laço pela bridge
// do DBAccess cada uma é uma ida e volta de rede.
//
// Vale enquanto empresa/filial correntes (cEmpAnt/cFilAnt, RpcSetEnv) e o
// motor SQL forem os mesmos; é descartado em RpcSetEnv, em TCSqlExec e ao
// gravar (MsUnlock) numa área do SX2/SM0/SX3.

type l6ModoEnt struct {
	modos         [3]string
	achou, existe bool
}

type l6LayEnt struct {
	lay string
	n   [3]int
}

type l6Cache struct {
	stamp    string
	modos    map[string]l6ModoEnt
	layout   map[string]l6LayEnt
	tamFil   int
	feriados *l7Feriados // SX5 tabela 63 (DataValida); nil = ainda não lido
}

func (v *VM) l6Cache() *l6Cache {
	eng, _ := v.tcSQLEngine()
	stamp := fmt.Sprintf("%s|%s|%s|%p", v.dynStr("CEMPANT"), v.dynStr("CFILANT"), v.filialAtiva, eng)
	if v.l6cache == nil || v.l6cache.stamp != stamp {
		v.l6cache = &l6Cache{stamp: stamp, modos: map[string]l6ModoEnt{}, layout: map[string]l6LayEnt{}}
	}
	return v.l6cache
}

func (v *VM) l6CacheLimpa() { v.l6cache = nil }

// l6CacheLimpaArea descarta o cache se a área corrente é uma tabela do dicionário.
func (v *VM) l6CacheLimpaArea() {
	if v.l6cache == nil {
		return
	}
	switch strings.ToUpper(strings.TrimSpace(v.physAlias(v.currentAlias))) {
	case "SX2", "SX3", "SM0", "SYS_COMPANY", "SX5":
		v.l6cache = nil
	}
}
