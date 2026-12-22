package db

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestDbapiLockCoexistencia: duas conexões DBAccess (o X-Polio e outro
// cliente, como um AppServer) disputam o mesmo registro. A trava é a do
// DBAccess (tTOPClient::Lock), a mesma do Protheus: a segunda conexão não
// pode travar, e TryRecLock responde sem esperar. Tabela XPLCK990 criada e
// apagada pelo próprio teste.
func TestDbapiLockCoexistencia(t *testing.T) {
	if os.Getenv("ADVPP_DBAPI_IT") != "1" {
		t.Skip("defina ADVPP_DBAPI_IT=1 com bridge+dbaccess no ar")
	}
	cfg := ConnConfig{Host: "127.0.0.1", Port: 7890, Service: "POSTGRES/protheus"}
	a, err := NewDbapiEngineFrom(cfg)
	if err != nil {
		t.Fatalf("conexão A: %v", err)
	}
	defer a.Close()
	b, err := NewDbapiEngineFrom(cfg)
	if err != nil {
		t.Fatalf("conexão B: %v", err)
	}
	defer b.Close()

	limpa := func() {
		a.Exec("DROP TABLE XPLCK990")
		a.Exec("DELETE FROM TOP_FIELD WHERE FIELD_TABLE = ?", "XPLCK990")
	}
	limpa()
	defer func() { // fecha as workareas antes do DROP
		a.closeRemoteWA()
		b.closeRemoteWA()
		limpa()
		if rows, _ := a.QueryRows("SELECT COUNT(*) AS N FROM TOP_FIELD WHERE FIELD_TABLE = 'XPLCK990'"); len(rows) == 1 && rows[0]["N"] != "0" {
			t.Errorf("TOP_FIELD de XPLCK990 ficou no banco")
		}
	}()
	for _, ddl := range []string{
		"CREATE TABLE XPLCK990 AS SELECT * FROM SX5990 WHERE R_E_C_N_O_ <= 2",
		"CREATE UNIQUE INDEX XPLCK990_RECNO ON XPLCK990 (R_E_C_N_O_)",
		"INSERT INTO TOP_FIELD SELECT 'XPLCK990', FIELD_NAME, FIELD_TYPE, FIELD_PREC, FIELD_DEC FROM TOP_FIELD WHERE FIELD_TABLE = 'SX5990'",
	} {
		if err := a.Exec(ddl); err != nil {
			t.Fatalf("fixture %q: %v", ddl, err)
		}
	}
	for _, e := range []*DbapiSQLEngine{a, b} {
		if err := e.SelectArea("XPLCK990"); err != nil {
			t.Fatalf("SelectArea: %v", err)
		}
		if e.waRemote == 0 {
			t.Fatal("esperada workarea remota (trava do DBAccess)")
		}
		if err := e.GoTop(); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.RecLock(); err != nil {
		t.Fatalf("A RecLock: %v", err)
	}
	ini := time.Now()
	ok, err := b.TryRecLock()
	if err != nil || ok {
		t.Fatalf("B travou o registro travado por A: ok=%v err=%v", ok, err)
	}
	if d := time.Since(ini); d > 3*time.Second {
		t.Fatalf("TryRecLock esperou %v", d)
	}
	if err := a.MsUnlock(); err != nil {
		t.Fatalf("A MsUnlock: %v", err)
	}
	ok, err = b.TryRecLock()
	if err != nil || !ok {
		t.Fatalf("B depois da liberação: ok=%v err=%v", ok, err)
	}
	if err := b.MsUnlock(); err != nil {
		t.Fatal(err)
	}
}

// TestDbapiLockProtheus: convivência com um AppServer Protheus de verdade.
// Roda junto da sonda U_XPPROB7, que trava a primeira linha de XPLCK990
// por 20 s, solta, e 15 s depois tenta DBRLock de novo. O teste se
// sincroniza pelo log da sonda (ADVPP_PROTHEUS_LOG). Precisa da tabela
// XPLCK990 já criada; o roteiro de quem roda cria e apaga.
//
// Estado medido em 21/12/2026: FALHA de propósito. O Protheus respeita a
// trava do X-Polio (DBRLock devolve .F.), mas o X-Polio não enxerga a do
// AppServer. Os dois chamam o mesmo tTOPClient::Lock (operação 0x13); não é
// SoftLock (0x77 não é exclusiva) nem a grafia do ambiente
// (ADVPP_PROTHEUS_SVC=POSTGRES/PROTHEUS dá o mesmo). Hipótese a provar: o
// AppServer guarda a trava num servidor de travas próprio
// (TC_EmbeddedLockServer / tLockClient) e só consulta o DBAccess.
func TestDbapiLockProtheus(t *testing.T) {
	svc := os.Getenv("ADVPP_PROTHEUS_SVC")
	if svc == "" {
		svc = "POSTGRES/protheus"
	}
	logf := os.Getenv("ADVPP_PROTHEUS_LOG")
	if os.Getenv("ADVPP_PROTHEUS_IT") != "1" || logf == "" {
		t.Skip("defina ADVPP_PROTHEUS_IT=1 e ADVPP_PROTHEUS_LOG com a sonda XPPROB7 rodando")
	}
	e, err := NewDbapiEngineFrom(ConnConfig{Host: "127.0.0.1", Port: 7890, Service: svc})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.SelectArea("XPLCK990"); err != nil || e.waRemote == 0 {
		t.Fatalf("SelectArea: %v (wa %d)", err, e.waRemote)
	}
	if err := e.GoTop(); err != nil {
		t.Fatal(err)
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
	if l := linha("XPPROB7 TRAVOU=", 150*time.Second); !strings.Contains(l, "TRAVOU=.T.") {
		t.Fatalf("o Protheus não travou: %s", l)
	}
	if ok, err := e.TryRecLock(); err != nil || ok {
		t.Fatalf("X-Polio travou o registro que o Protheus segura: ok=%v err=%v", ok, err)
	}
	t.Log("trava do Protheus vista pelo X-Polio")
	linha("XPPROB7 SOLTOU", 40*time.Second)
	if ok, err := e.TryRecLock(); err != nil || !ok {
		t.Fatalf("X-Polio não travou depois da liberação: ok=%v err=%v", ok, err)
	}
	if l := linha("XPPROB7 SEGUNDA=", 40*time.Second); !strings.Contains(l, "SEGUNDA=.F.") {
		t.Fatalf("o Protheus travou o registro que o X-Polio segura: %s", l)
	}
	t.Log("DBRLock do Protheus recusado enquanto o X-Polio segura")
	if err := e.MsUnlock(); err != nil {
		t.Fatal(err)
	}
}
