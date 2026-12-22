package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

const l6ConvivSetup = `
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    TCSqlExec("CREATE TABLE SYS_COMPANY (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_NOME TEXT, M0_FILIAL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_COMPANY (M0_CODIGO, M0_CODFIL, M0_NOME, M0_FILIAL) VALUES ('99','01','TESTE','MATRIZ')")
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_PATH TEXT, X2_ARQUIVO TEXT, X2_MODO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_PATH,X2_ARQUIVO,X2_MODO) VALUES ('SA1','\DATA\','SA1990','C'), ('SC5','\DATA\','SC5990','E')")
    TCSqlExec("CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)")
    TCSqlExec("INSERT INTO SX3 VALUES ('SA1','A1_COD','C',6,0), ('SC5','C5_NUM','C',6,0)")
    TCSqlExec("CREATE TABLE SC5 (C5_FILIAL TEXT, C5_NUM TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SC5 (C5_FILIAL, C5_NUM) VALUES ('01','BVTST1'), ('02','ZZZZZ9')")
`

// Com ADVPP_LICENSE_SERVER, LockByName e GetSXENum vão ao License Server
// com o nome e a chave que o Protheus monta (medidos no tráfego real).
func TestLeva6ConvivLicenseServer(t *testing.T) {
	fake, err := db.NewFakeLicenseServer()
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	t.Setenv("ADVPP_LICENSE_SERVER", fake.Addr())
	t.Setenv("PROTHEUS_ENVIRONMENT", "P12")

	// outra sessão (o "Protheus") segura um dos nomes
	outro, err := db.DialLicenseServer(fake.Addr(), 7, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer outro.Close()
	if ok, _ := outro.LockName("9901TESTEMATRIZP12XPLNOMEC"); !ok {
		t.Fatal("outro não travou")
	}
	out := rodaComBanco(t, `
User Function T()`+l6ConvivSetup+`
    ConOut(cValToChar(LockByName("XPLNOMEA", .F., .F.)) + cValToChar(LockByName("XPLNOMEB")) + cValToChar(LockByName("XPLNOMEC", .T., .T.)))
    ConOut(cValToChar(UnLockByName("XPLNOMEA", .F., .F.)) + cValToChar(UnLockByName("XPLNADA", .F., .F.)))
    ConOut(GetSXENum("SA1", "A1_COD") + GetSXENum("SA1", "A1_COD"))
    RollBackSX8()
    ConOut(GetSXENum("SA1", "A1_COD"))
    ConfirmSX8()
    RollBackSX8()
    ConOut(GetSXENum("SC5", "C5_NUM"))
    RollBackSX8()
    LockByName("XPL FICA", .F., .F.)
Return
`)
	if want := ".T..T..F.\n.T..T.\n000001000002\n000002\nBVTST2"; out != want {
		t.Fatalf("saida %q, quer %q", out, want)
	}
	// outra execução do mesmo processo (job) não pega nem solta a trava
	outraVM := &VM{}
	if tryNameLock(l6LSMarca+"99TESTEP12XPLNOMEB", outraVM) {
		t.Fatal("outra execução do processo pegou a trava")
	}
	// o nome com lEmpresa padrão ficou travado na sessão do X-Polio
	if ok, _ := outro.LockName("99TESTEP12XPLNOMEB"); ok {
		t.Fatal("o nome do X-Polio não estava no License Server")
	}
	// fim da execução (CloseOwnedConnections) solta as travas que ficaram
	if ok, _ := outro.LockName("P12XPL_FICA"); ok {
		t.Fatal("trava esquecida já estava solta")
	}
	l6LS.Lock()
	var dono *VM
	for _, d := range l6LS.dono {
		dono = d
	}
	l6LS.Unlock()
	dono.CloseOwnedConnections()
	if ok, _ := outro.LockName("P12XPL_FICA"); !ok {
		t.Fatal("trava esquecida não foi solta no fim da execução")
	}
	// chaves no formato do Protheus: env + xFilial + PadR(path+arquivo, 48) + alias
	if n, ok, _ := outro.GetNum("P12  \\DATA\\SA1990                                    SA1"); !ok || n != "000001" {
		t.Fatalf("SA1: %q %v", n, ok)
	}
	if n, ok, _ := outro.GetNum("P1201\\DATA\\SC5990                                    SC5"); !ok || n != "BVTST2" {
		t.Fatalf("SC5: %q %v", n, ok)
	}
}

// TestLeva6ConvivProtheus: X-Polio e o Protheus real (AppServer do Docker
// rodando a sonda .sondas/XPPROBC.prw, saída em ADVPP_PROTHEUS_LOG) no mesmo
// License Server (ADVPP_LICENSE_SERVER). Dicionário e SM0 do X-Polio são
// cópias das linhas do Docker (SX2 SA1 = \DATA\SA1990, empresa 99/01 TESTE
// MATRIZ), num SQLite local: o que se testa é o License Server.
func TestLeva6ConvivProtheus(t *testing.T) {
	logf := os.Getenv("ADVPP_PROTHEUS_LOG")
	if os.Getenv("ADVPP_PROTHEUS_IT") != "1" || logf == "" || os.Getenv("ADVPP_LICENSE_SERVER") == "" {
		t.Skip("defina ADVPP_PROTHEUS_IT=1, ADVPP_LICENSE_SERVER e ADVPP_PROTHEUS_LOG com a sonda XPPROBC rodando")
	}
	t.Setenv("PROTHEUS_ENVIRONMENT", "P12")
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v.SetDBEngine(eng)
	for _, q := range strings.Split(`CREATE TABLE SYS_COMPANY (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_NOME TEXT, M0_FILIAL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)
INSERT INTO SYS_COMPANY (M0_CODIGO, M0_CODFIL, M0_NOME, M0_FILIAL) VALUES ('99','01','TESTE','MATRIZ')
CREATE TABLE SX2 (X2_CHAVE TEXT, X2_PATH TEXT, X2_ARQUIVO TEXT, X2_MODO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)
INSERT INTO SX2 (X2_CHAVE,X2_PATH,X2_ARQUIVO,X2_MODO) VALUES ('SA1','\DATA\','SA1990','C')
CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)
INSERT INTO SX3 VALUES ('SA1','A1_COD','C',6,0)`, "\n") {
		if err := eng.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	v.dynEnv["CEMPANT"], v.dynEnv["CFILANT"] = advplrt.NewString("99"), advplrt.NewString("01")
	defer v.CloseOwnedConnections()
	s := advplrt.NewString
	call := func(nome string, args ...advplrt.Value) string {
		t.Helper()
		r, err := v.callNat(nome, args...)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		return advplrt.ToString(r)
	}
	lock := func(nome string, args ...advplrt.Value) bool {
		t.Helper()
		r, err := v.callNat("LOCKBYNAME", append([]advplrt.Value{s(nome)}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return advplrt.ToBool(r)
	}
	linha := func(prefixo string, limite time.Duration) string {
		t.Helper()
		fim := time.Now().Add(limite)
		for time.Now().Before(fim) {
			b, _ := os.ReadFile(logf)
			if j := strings.Index(string(b), prefixo); j >= 0 {
				resto := string(b[j:])
				if k := strings.IndexByte(resto, '\n'); k >= 0 {
					return strings.TrimSpace(resto[:k])
				}
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatalf("a sonda não escreveu %q em %v", prefixo, limite)
		return ""
	}
	if !lock("XPLSINAL", advplrt.False, advplrt.False) {
		t.Fatal("XPLSINAL ocupado")
	}
	if l := linha("XPPROBC TRAVOU=", 200*time.Second); l != "XPPROBC TRAVOU=.T." {
		t.Fatalf("o Protheus não travou: %s", l)
	}
	if lock("XPLCONV") {
		t.Fatal("X-Polio travou o nome que o Protheus segura")
	}
	t.Log("LockByName do Protheus visto pelo X-Polio: .F.")
	linha("XPPROBC SOLTOU", 30*time.Second)
	if !lock("XPLCONV") {
		t.Fatal("X-Polio não travou depois da liberação")
	}
	if l := linha("XPPROBC SEGUNDA=", 30*time.Second); l != "XPPROBC SEGUNDA=.F." {
		t.Fatalf("o Protheus travou o nome que o X-Polio segura: %s", l)
	}
	t.Log("LockByName do Protheus recusado enquanto o X-Polio segura")
	call("UNLOCKBYNAME", s("XPLCONV"))

	p1 := strings.TrimPrefix(linha("XPPROBC P1=", 30*time.Second), "XPPROBC P1=")
	x1 := call("GETSXENUM", s("SA1"), s("A1_COD"))
	if x1 == p1 || len(x1) != 6 {
		t.Fatalf("X-Polio recebeu %q com o Protheus segurando %q", x1, p1)
	}
	t.Logf("GetSXENum: Protheus %s, X-Polio %s", p1, x1)
	linha("XPPROBC PRB", 30*time.Second)
	x2 := call("GETSXENUM", s("SA1"), s("A1_COD"))
	call("ROLLBACKSX8")
	call("ROLLBACKSX8")
	if x2 != p1 {
		t.Fatalf("depois do RollBack do Protheus o X-Polio recebeu %q, esperava o devolvido %q", x2, p1)
	}
	t.Logf("RollBack do Protheus devolveu %s, reusado pelo X-Polio", p1)
	call("UNLOCKBYNAME", s("XPLSINAL"), advplrt.False, advplrt.False)
	fim := linha("XPPROBC FIM", 90*time.Second)
	if !strings.Contains(fim, "SINAL=.T.") || (!strings.HasSuffix(fim, "P2="+p1) && !strings.HasSuffix(fim, "P2="+x1)) {
		t.Fatalf("fim da sonda: %s (números devolvidos %s, %s)", fim, p1, x1)
	}
	t.Log(fim)
}

// l6VMConviv: execução com banco (SX3 de SA1) e empresa 99/01, para chamar
// os nativos direto do Go e intercalar com o servidor falso.
func l6VMConviv(t *testing.T, eng DBEngine) *VM {
	t.Helper()
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v.SetDBEngine(eng)
	v.dynEnv["CEMPANT"], v.dynEnv["CFILANT"] = advplrt.NewString("99"), advplrt.NewString("01")
	t.Cleanup(v.CloseOwnedConnections)
	return v
}

func l6EngConviv(t *testing.T) *db.SQLiteEngine {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { eng.Close() })
	for _, q := range []string{
		"CREATE TABLE SX3 (X3_ARQUIVO TEXT, X3_CAMPO TEXT, X3_TIPO TEXT, X3_TAMANHO INTEGER, X3_DECIMAL INTEGER)",
		"INSERT INTO SX3 VALUES ('SA1','A1_COD','C',6,0)",
	} {
		if err := eng.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return eng
}

func l6Nat(t *testing.T, v *VM, nome string, args ...advplrt.Value) (advplrt.Value, error) {
	t.Helper()
	return v.callNat(nome, args...)
}

func l6Limpa() {
	l6LS.Lock()
	if l6LS.cli != nil {
		l6LS.cli.Close()
		l6LS.cli = nil
	}
	l6LS.Unlock()
}

// Sessão com o License Server que cai: o servidor solta as travas dela, então
// as execuções que as seguravam passam a ver a perda (UnLockByName .F. e erro
// capturável na próxima operação) e o nome fica livre para outro AppServer.
func TestLeva6ConvivSessaoPerdida(t *testing.T) {
	fake, err := db.NewFakeLicenseServer()
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	t.Setenv("ADVPP_LICENSE_SERVER", fake.Addr())
	t.Setenv("PROTHEUS_ENVIRONMENT", "P12")
	defer l6Limpa()
	eng := l6EngConviv(t)
	v, w := l6VMConviv(t, eng), l6VMConviv(t, eng)
	s, f := advplrt.NewString, advplrt.False
	if r, err := l6Nat(t, v, "LOCKBYNAME", s("XPLPERDA"), f, f); err != nil || !advplrt.ToBool(r) {
		t.Fatalf("lock: %v %v", r, err)
	}
	fake.DropAll()
	outro, err := db.DialLicenseServer(fake.Addr(), 7, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer outro.Close()
	if ok, _ := outro.LockName("P12XPLPERDA"); !ok {
		t.Fatal("o License Server deveria ter solto a trava da sessão que caiu")
	}
	// w descobre a queda: LockName não é repetido sozinho (erro capturável)
	locks := fake.Count(db.FakeCmdLockName)
	if _, err := l6Nat(t, w, "LOCKBYNAME", s("XPLOUTRO"), f, f); err == nil {
		t.Fatal("LockByName na sessão que caiu deveria dar erro (sem repetir)")
	} else if _, ok := err.(*advplrt.ErrorValue); !ok {
		t.Fatalf("erro não capturável: %T %v", err, err)
	}
	if n := fake.Count(db.FakeCmdLockName); n != locks {
		t.Fatalf("LockName repetido sozinho: %d chamadas a mais", n-locks)
	}
	// v perdeu a trava: UnLockByName .F.
	if r, err := l6Nat(t, v, "UNLOCKBYNAME", s("XPLPERDA"), f, f); err != nil || advplrt.ToBool(r) {
		t.Fatalf("UnLockByName da trava perdida: %v %v", r, err)
	}
	// a próxima operação de v avisa a perda (uma vez)
	_, err = l6Nat(t, v, "LOCKBYNAME", s("XPLNOVA"), f, f)
	if err == nil || !strings.Contains(err.Error(), "sessão perdida, travas liberadas") {
		t.Fatalf("próxima operação de v: %v", err)
	}
	if _, ok := err.(*advplrt.ErrorValue); !ok {
		t.Fatalf("erro não capturável: %T", err)
	}
	if r, err := l6Nat(t, v, "LOCKBYNAME", s("XPLNOVA"), f, f); err != nil || !advplrt.ToBool(r) {
		t.Fatalf("depois do aviso: %v %v", r, err)
	}
	// o nome perdido está com o outro AppServer
	if r, err := l6Nat(t, v, "LOCKBYNAME", s("XPLPERDA"), f, f); err != nil || advplrt.ToBool(r) {
		t.Fatalf("v retravou o nome do outro: %v %v", r, err)
	}
	// w (que não segurava nada) segue normal
	if r, err := l6Nat(t, w, "LOCKBYNAME", s("XPLOUTRO"), f, f); err != nil || !advplrt.ToBool(r) {
		t.Fatalf("w: %v %v", r, err)
	}
}

// GetNum não é idempotente: a queda depois de o servidor reservar o número
// não pode virar uma segunda reserva automática.
func TestLeva6ConvivGetNumSemRepetir(t *testing.T) {
	fake, err := db.NewFakeLicenseServer()
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	t.Setenv("ADVPP_LICENSE_SERVER", fake.Addr())
	t.Setenv("PROTHEUS_ENVIRONMENT", "P12")
	defer l6Limpa()
	v := l6VMConviv(t, l6EngConviv(t))
	s := advplrt.NewString
	if r, err := l6Nat(t, v, "GETSXENUM", s("SA1"), s("A1_COD")); err != nil || advplrt.ToString(r) != "000001" {
		t.Fatalf("primeiro: %v %v", r, err)
	}
	gets := fake.Count(db.FakeCmdGetNum)
	fake.DropOn(db.FakeCmdGetNum)
	if _, err := l6Nat(t, v, "GETSXENUM", s("SA1"), s("A1_COD")); err == nil {
		t.Fatal("GetSXENum com a sessão caindo deveria dar erro")
	} else if _, ok := err.(*advplrt.ErrorValue); !ok {
		t.Fatalf("erro não capturável: %T %v", err, err)
	}
	if n := fake.Count(db.FakeCmdGetNum) - gets; n != 1 {
		t.Fatalf("GetNum executado %d vezes no servidor (repetido sozinho)", n)
	}
}

// O valor inicial da numeração (SELECT MAX no banco) sai fora da trava do
// License Server: outra execução não espera por essa consulta (no MSSQL ela
// pode ficar presa numa transação aberta da própria execução que espera).
func TestLeva6ConvivCriaSXEForaDaTrava(t *testing.T) {
	fake, err := db.NewFakeLicenseServer()
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	t.Setenv("ADVPP_LICENSE_SERVER", fake.Addr())
	t.Setenv("PROTHEUS_ENVIRONMENT", "P12")
	defer l6Limpa()
	eng := l6EngConviv(t)
	v, w := l6VMConviv(t, eng), l6VMConviv(t, eng)
	s, f := advplrt.NewString, advplrt.False
	var bloqueou bool
	feito := make(chan error, 1)
	l6AntesCriaSXE = func() {
		go func() {
			r, err := l6Nat(t, w, "LOCKBYNAME", s("XPLCONC"), f, f)
			if err == nil && !advplrt.ToBool(r) {
				err = fmt.Errorf("lock .F.")
			}
			feito <- err
		}()
		select {
		case err := <-feito:
			if err != nil {
				t.Errorf("w: %v", err)
			}
		case <-time.After(3 * time.Second):
			bloqueou = true // w espera a trava que v segura: não esperar aqui
		}
	}
	defer func() { l6AntesCriaSXE = func() {} }()
	r, err := l6Nat(t, v, "GETSXENUM", s("SA1"), s("A1_COD"))
	if bloqueou {
		<-feito
	}
	if err != nil || advplrt.ToString(r) != "000001" {
		t.Fatalf("GetSXENum: %v %v", r, err)
	}
	if bloqueou {
		t.Fatal("LockByName de outra execução esperou o SELECT MAX do GetSXENum")
	}
}
