package vm

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// Injeção por barra invertida no MySQL, contra um servidor real (tests/db/up.sh;
// só roda com ADVPP_TEST_MYSQL_PASSWORD e ADVPP_TEST_MVC=1: base dedicada, cria
// e apaga ZBI). O texto escapa só a aspa simples ("dobra"); numa conexão em que
// "\" é escape, o valor  zz\' OR 1=1 --  fecharia o literal e devolveria todas
// as linhas.
const progInjecaoMySQL = `
User Function T()
    Local cEvil := "zz\' OR 1=1 -- "
    Local oS := FWExecStatement():New("SELECT COUNT(*) AS N FROM ZBI WHERE ZBI_NOME = ?")
    Local oI := FWExecStatement():New("INSERT INTO ZBI (ZBI_NOME) VALUES (?)")
    oS:SetString(1, cEvil)
    ConOut("injecao=" + cValToChar(TCSqlQuery(oS:GetFixQuery())[1]:N))
    oI:SetString(1, cEvil)
    TCSqlExec(oI:GetFixQuery())
    ConOut("ida e volta=" + cValToChar(TCSqlQuery(oS:GetFixQuery())[1]:N))
    ConOut("gravado=" + AllTrim(TCSqlQuery("SELECT ZBI_NOME FROM ZBI WHERE ZBI_NOME LIKE 'zz%'")[1]:ZBI_NOME))
    ConOut("exp=" + cValToChar(TCSqlQuery("SELECT COUNT(*) AS N FROM ZBI WHERE ZBI_NOME = " + ValToSQL(cEvil))[1]:N))
Return
`

func TestMySQLInjecaoBarra(t *testing.T) {
	for _, modo := range []string{"NO_BACKSLASH_ESCAPES (padrão do X-Polio)", "barra escapa"} {
		modo := modo
		t.Run(modo, func(t *testing.T) {
			var d dadosDB
			for _, x := range dadosDBs() {
				if x.name == "mysql" {
					d = x
				}
			}
			if d.cfg.Password == "" || os.Getenv("ADVPP_TEST_MVC") != "1" {
				t.Skip("mysql: defina ADVPP_TEST_MYSQL_PASSWORD e ADVPP_TEST_MVC=1 (base dedicada: cria e apaga ZBI)")
			}
			eng, err := db.NewRemoteSQLEngineFrom(d.driver, d.cfg)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { eng.Close() })
			if _, err := eng.QueryRows("SELECT COUNT(*) AS N FROM ZBI"); err == nil {
				t.Skip("mysql: a tabela ZBI já existe nesta base — use uma base dedicada a testes")
			}
			if err := eng.Exec("CREATE TABLE ZBI (ZBI_NOME VARCHAR(30), R_E_C_N_O_ INT NOT NULL PRIMARY KEY AUTO_INCREMENT)"); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = eng.Exec("DROP TABLE ZBI") })
			for _, n := range []string{"a", "b"} {
				if err := eng.Exec("INSERT INTO ZBI (ZBI_NOME) VALUES ('" + n + "')"); err != nil {
					t.Fatal(err)
				}
			}
			if strings.HasPrefix(modo, "barra") {
				// servidor/conexão sem NO_BACKSLASH_ESCAPES (como um DBAccess padrão)
				if err := eng.Exec("SET SESSION sql_mode = 'STRICT_TRANS_TABLES'"); err != nil {
					t.Fatal(err)
				}
			}
			if got, want := eng.BackslashEscapes(), strings.HasPrefix(modo, "barra"); got != want {
				t.Fatalf("BackslashEscapes() = %v, quer %v", got, want)
			}
			v := NewVM(compilarPrg(t, progInjecaoMySQL), false)
			v.SetDBEngine(eng)
			var out bytes.Buffer
			v.SetOutputWriter(&out)
			if _, err := v.Run(); err != nil {
				t.Fatalf("erro: %v\n%s", err, out.String())
			}
			want := "injecao=0\nida e volta=1\ngravado=zz\\' OR 1=1 --\nexp=1"
			if got := strings.TrimSpace(out.String()); got != want {
				t.Fatalf("saída:\n%s\nquer:\n%s", got, want)
			}
		})
	}
}
