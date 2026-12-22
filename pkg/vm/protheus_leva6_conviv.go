package vm

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — convivência com o Protheus: LockByName e a numeração do
// GetSXENum pelo License Server, o mesmo lugar onde o AppServer guarda essas
// travas e números na configuração padrão (LegacyLockByName=1 e
// LegacyAutoNum=1). Liga com ADVPP_LICENSE_SERVER=host:porta (o mesmo
// [LicenseClient] do appserver.ini) e o environment em PROTHEUS_ENVIRONMENT
// (GetEnvServer), que entra no nome da trava e na chave da numeração. Sem
// ADVPP_LICENSE_SERVER fica o comportamento anterior (trava no processo e
// tabela XPOLIO_SXE). Protocolo em pkg/db/license_client.go.
//
// Com LegacyLockByName=0/LegacyAutoNum=0 o AppServer usa o DBAccess
// (InternalF 51/52 e Config CREATENUM=...); o bridge já expõe esses comandos
// (wacmd internalf/config), mas o X-Polio ainda não os usa: neste build do
// Protheus essa configuração derruba o RpcSetEnv em job.

const l6LSMarca = "\x00LS|" // prefixo das reservas do License Server em v.sx8

var l6LS = struct {
	sync.Mutex
	addr string
	cli  *db.LicenseClient
	dono map[string]*VM // nome travado -> VM que travou (para soltar no fim)
}{dono: map[string]*VM{}}

func l6LicenseAddr() string { return strings.TrimSpace(os.Getenv("ADVPP_LICENSE_SERVER")) }

// l6LicenseCall roda fn com a sessão do processo (uma só, como o AppServer
// tem uma conexão com o License Server); refaz a sessão uma vez se caiu.
func l6LicenseCall(fn func(*db.LicenseClient) error) error {
	addr := l6LicenseAddr()
	l6LS.Lock()
	defer l6LS.Unlock()
	for tent := 0; ; tent++ {
		if l6LS.cli == nil || l6LS.addr != addr {
			if l6LS.cli != nil {
				l6LS.cli.Close()
			}
			c, err := db.DialLicenseServer(addr, 0, 10*time.Second)
			if err != nil {
				l6LS.cli = nil
				return err
			}
			l6LS.cli, l6LS.addr = c, addr
		}
		err := fn(l6LS.cli)
		if err == nil || tent > 0 {
			return err
		}
		l6LS.cli.Close() // sessão perdida: reabre e tenta de novo
		l6LS.cli = nil
	}
}

// l6LockName monta o nome como o LockByName do Protheus (medido no tráfego
// com o License Server): [empresa [filial] M0_NOME [M0_FILIAL]] +
// GetEnvServer() + cNome com espaço trocado por "_". lEmpresa padrão .T.,
// lFilial padrão .F.; lFilial .T. leva a empresa mesmo com lEmpresa .F..
func (v *VM) l6LockName(args []advplrt.Value) string {
	flag := func(i int, def bool) bool {
		x := getArg(args, i)
		if advplrt.IsNil(x) {
			return def
		}
		return advplrt.ToBool(x)
	}
	lEmp, lFil := flag(1, true), flag(2, false)
	nome := strings.ReplaceAll(getArgString(args, 0, ""), " ", "_")
	pre := ""
	if lEmp || lFil {
		emp, fil := v.dynStr("CEMPANT"), v.dynStr("CFILANT")
		m0nome, m0fil := "", ""
		if r, err := v.l5Sm0Row(emp, fil); err == nil && r != nil {
			m0nome, m0fil = strings.TrimSpace(rowGet(r, "M0_NOME")), strings.TrimSpace(rowGet(r, "M0_FILIAL"))
		}
		if lFil {
			pre = emp + fil + m0nome + m0fil
		} else {
			pre = emp + m0nome
		}
	}
	return pre + v.l6Env() + nome
}

func (v *VM) l6Env() string {
	r, err := v.callNat("GETENVSERVER")
	if err != nil {
		return ""
	}
	return advplrt.ToString(r)
}

// l6SXEChave: chave da numeração no License Server, como o GETLSNUM monta
// (medido): GetEnvServer() + xFilial(cAlias) + PadR(X2_PATH + X2_ARQUIVO,
// 48) + cAlias. O campo não entra na chave.
func (v *VM) l6SXEChave(alias string) (string, error) {
	have := v.l4Cols("SX2")
	arq := ""
	if have["X2_CHAVE"] && have["X2_ARQUIVO"] {
		cols := "X2_ARQUIVO"
		if have["X2_PATH"] {
			cols = "X2_PATH, X2_ARQUIVO"
		}
		rows, err := v.l4Rows("SELECT "+cols+" FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
		if err != nil {
			return "", catchable(l4Err("GetSXENum: SX2: %v", err))
		}
		if len(rows) > 0 {
			arq = strings.TrimSpace(rowGet(rows[0], "X2_PATH")) + strings.TrimSpace(rowGet(rows[0], "X2_ARQUIVO"))
		}
	}
	xf, err := v.l6XFilial(alias)
	if err != nil {
		return "", err
	}
	return v.l6Env() + xf + padR(arq, 48) + alias, nil
}

// l6XFilial: filial da tabela como o xFilial do Protheus medido (SA1 com
// X2_MODO "C" -> "  ", SC5 com "E" -> "01"). O XFILIAL nativo do X-Polio é
// stub (""), e a chave da numeração precisa bater com a do Protheus.
// ponytail: só X2_MODO; gestão corporativa (X2_MODOUN/X2_MODOEMP, filial
// com mais de um nível) não medida.
func (v *VM) l6XFilial(alias string) (string, error) {
	fil := v.dynStr("CFILANT")
	have := v.l4Cols("SX2")
	if !have["X2_MODO"] || !have["X2_CHAVE"] {
		return fil, nil
	}
	rows, err := v.l4Rows("SELECT X2_MODO FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
	if err != nil {
		return "", catchable(l4Err("xFilial: SX2: %v", err))
	}
	if len(rows) > 0 && strings.TrimSpace(rowGet(rows[0], "X2_MODO")) == "C" {
		return strings.Repeat(" ", len(fil)), nil
	}
	return fil, nil
}

// l6Soma1 soma 1 ao sufixo numérico (BVTST1 -> BVTST2, 000009 -> 000010),
// como o CRIASXE fez no Protheus medido. Estouro do sufixo é erro (a regra
// do Protheus para letras não foi medida).
func l6Soma1(s string) (string, error) {
	b := []byte(s)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < '0' || b[i] > '9' {
			break
		}
		if b[i] < '9' {
			b[i]++
			return string(b), nil
		}
		b[i] = '0'
	}
	return "", fmt.Errorf("GetSXENum: Soma1(%q) não suportado", s)
}

// l6CriaSXE: valor inicial de uma chave nova, como o CRIASXE medido: o maior
// código da filial + 1, ou "0...01" no tamanho do campo (SX3) se não houver.
func (v *VM) l6CriaSXE(alias, campo string) (string, error) {
	tam := int(l4Num(v.sx3Value(campo, "X3_TAMANHO")))
	maior := ""
	if eng, ok := v.tcSQLEngine(); ok && identRe.MatchString(campo) {
		fis, err := v.mvcPhys(alias)
		if err != nil {
			return "", err
		}
		cols := tableCols(eng, fis)
		if len(cols) == 0 {
			fis = "" // tabela ainda não criada: começa do 0...01
		}
		where := []string{}
		var params []any
		pfx := alias
		if strings.HasPrefix(pfx, "S") && len(pfx) == 3 {
			pfx = pfx[1:]
		}
		if fc := pfx + "_FILIAL"; cols[fc] {
			xf, err := v.l6XFilial(alias)
			if err != nil {
				return "", err
			}
			where = append(where, fc+" = ?")
			params = append(params, xf)
		}
		if cols["D_E_L_E_T_"] {
			where = append(where, "D_E_L_E_T_ = ' '")
		}
		q := "SELECT MAX(" + campo + ") AS M FROM " + fis
		if len(where) > 0 {
			q += " WHERE " + strings.Join(where, " AND ")
		}
		var rows []map[string]string
		if fis != "" {
			rows, err = l4Query(eng, q, params...)
		}
		if err != nil {
			return "", fmt.Errorf("GetSXENum: %w", err)
		}
		if len(rows) > 0 {
			maior = strings.TrimRight(rowGet(rows[0], "M"), " ")
		}
	}
	if strings.TrimSpace(maior) == "" {
		if tam <= 0 {
			return "", fmt.Errorf("GetSXENum: tamanho de %s desconhecido (sem SX3 e tabela vazia)", campo)
		}
		return strings.Repeat("0", tam-1) + "1", nil
	}
	if tam > len(maior) {
		maior = padR(maior, tam)
	}
	return l6Soma1(maior)
}

func (v *VM) l6GetSXENum(alias, campo string) (string, error) {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	campo = strings.ToUpper(strings.TrimSpace(campo))
	chave, err := v.l6SXEChave(alias)
	if err != nil {
		return "", err
	}
	var num string
	err = l6LicenseCall(func(c *db.LicenseClient) error {
		n, ok, err := c.GetNum(chave)
		if err != nil || ok {
			num = n
			return err
		}
		ini, err := v.l6CriaSXE(alias, campo)
		if err != nil {
			return err
		}
		if _, err := c.CreateNum(chave, ini); err != nil { // -12: outro criou antes
			return err
		}
		n, ok, err = c.GetNum(chave)
		if err == nil && !ok {
			err = fmt.Errorf("GetSXENum: chave %q não criada no License Server", chave)
		}
		num = n
		return err
	})
	if err != nil {
		return "", catchable(err)
	}
	v.sx8 = append(v.sx8, sx8Res{l6LSMarca + chave, num})
	return num, nil
}

// l6EndSX8: ConfirmSX8/RollBackSX8 da reserva mais recente, se ela veio do
// License Server. false: a reserva é do controle local (ou não há).
func (v *VM) l6EndSX8(confirm bool) (bool, error) {
	n := len(v.sx8)
	if n == 0 || !strings.HasPrefix(v.sx8[n-1].key, l6LSMarca) {
		return false, nil
	}
	r := v.sx8[n-1]
	v.sx8 = v.sx8[:n-1]
	chave := strings.TrimPrefix(r.key, l6LSMarca)
	err := l6LicenseCall(func(c *db.LicenseClient) error {
		var err error
		if confirm {
			_, err = c.ConfirmNum(chave, r.num)
		} else {
			_, err = c.RollBackNum(chave, r.num)
		}
		return err
	})
	return true, catchable(err)
}

// l6ReleaseNameLocks solta no License Server as travas que a execução v
// deixou (no fim da execução, como as travas em memória).
func l6ReleaseNameLocks(v *VM) {
	l6LS.Lock()
	var nomes []string
	for k, d := range l6LS.dono {
		if d == v {
			nomes = append(nomes, k)
			delete(l6LS.dono, k)
		}
	}
	l6LS.Unlock()
	for _, k := range nomes {
		_ = l6LicenseCall(func(c *db.LicenseClient) error { _, err := c.UnlockName(k); return err })
	}
}

func (v *VM) registerLeva6Conviv(n map[string]nativeFn) {
	prev := map[string]nativeFn{}
	for _, k := range []string{"LOCKBYNAME", "UNLOCKBYNAME", "GETSXENUM", "GETSX8NUM", "CONFIRMSX8", "ROLLBACKSX8"} {
		prev[k] = n[k]
	}
	n["LOCKBYNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if l6LicenseAddr() == "" {
			return prev["LOCKBYNAME"](args)
		}
		nome := v.l6LockName(args)
		// a sessão com o License Server é do processo: entre execuções do
		// mesmo processo (jobs) quem decide é a trava em memória
		if !tryNameLock(l6LSMarca+nome, v) {
			return advplrt.False, nil
		}
		var ok bool
		err := l6LicenseCall(func(c *db.LicenseClient) error {
			var err error
			ok, err = c.LockName(nome)
			return err
		})
		if err != nil || !ok {
			releaseNameLock(l6LSMarca+nome, v)
			return advplrt.False, catchable(err)
		}
		l6LS.Lock()
		l6LS.dono[nome] = v
		l6LS.Unlock()
		return advplrt.True, nil
	}
	// UnLockByName devolve .T. mesmo quando o nome não estava travado
	// (medido: o License Server responde 0 e o Protheus devolve .T.).
	n["UNLOCKBYNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if l6LicenseAddr() == "" {
			return prev["UNLOCKBYNAME"](args)
		}
		nome := v.l6LockName(args)
		l6LS.Lock()
		meu := l6LS.dono[nome] == v
		if meu {
			delete(l6LS.dono, nome)
		}
		l6LS.Unlock()
		if !meu { // de outra execução do processo (ou de ninguém): não solta
			return advplrt.True, nil
		}
		releaseNameLock(l6LSMarca+nome, v)
		err := l6LicenseCall(func(c *db.LicenseClient) error { _, err := c.UnlockName(nome); return err })
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		return advplrt.True, nil
	}
	for _, k := range []string{"GETSXENUM", "GETSX8NUM"} {
		k := k
		n[k] = func(args []advplrt.Value) (advplrt.Value, error) {
			if l6LicenseAddr() == "" {
				return prev[k](args)
			}
			r, err := v.l6GetSXENum(getArgString(args, 0, ""), getArgString(args, 1, ""))
			return advplrt.NewString(r), err
		}
	}
	for k, confirm := range map[string]bool{"CONFIRMSX8": true, "ROLLBACKSX8": false} {
		k, confirm := k, confirm
		n[k] = func(args []advplrt.Value) (advplrt.Value, error) {
			if feito, err := v.l6EndSX8(confirm); feito || err != nil {
				return advplrt.Nil, err
			}
			return prev[k](args)
		}
	}
}
