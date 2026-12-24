package vm

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

func rodaSemBanco7(t *testing.T, src string) (string, error) {
	t.Helper()
	v := NewVM(compilarPrg(t, src), false)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	_, err := v.Run()
	return strings.TrimSpace(out.String()), err
}

// Soma1 medido no Protheus 7.00.210324P.
func TestLeva7Soma1(t *testing.T) {
	casos := []struct{ arg, want string }{
		{`"09"`, "10"}, {`"0009"`, "0010"}, {`"1"`, "2"}, {`"  9"`, "010"}, {`" 1"`, "02"},
		{`"9"`, "A"}, {`"99"`, "9A"}, {`"999999999"`, "99999999A"},
		{`"A"`, "B"}, {`"A9"`, "AA"}, {`"AZ"`, "B0"}, {`"Z9"`, "ZA"}, {`"A0"`, "A1"},
		{`"1Z"`, "20"}, {`"00A"`, "00B"}, {`"AB"`, "AC"}, {`"a9"`, "aA"},
		{`"Z"`, "000000"}, {`"ZZ"`, "000000"}, {`"ZZZ"`, "000000"}, {`"ZZZZZZZZ"`, "000000"},
		{`"ZZ", 3`, "000"}, {`"Z", 1`, "0"}, {`"Z", 2`, "00"},
		{`"A9", 3`, "AA"}, {`"9", 3`, "A"}, {`"AB", 5`, "AC"}, {`"1", 2`, "2"}, {`"99", 4`, "9A"},
		{`""`, ""},
	}
	for _, c := range casos {
		out, err := rodaSemBanco7(t, "User Function T()\n    ConOut(\"[\" + Soma1("+c.arg+") + \"]\")\nReturn\n")
		if err != nil {
			t.Fatalf("Soma1(%s): %v", c.arg, err)
		}
		if want := "[" + c.want + "]"; out != want {
			t.Errorf("Soma1(%s) = %s, quer %s", c.arg, out, want)
		}
	}
	_, err := rodaSemBanco7(t, "User Function T()\n    Local x := Nil\n    ConOut(Soma1(x))\nReturn\n")
	if err == nil || !strings.Contains(err.Error(), "argument error in function Len() on FWSOMA1") {
		t.Fatalf("Soma1(Nil): erro = %v", err)
	}
}

// DataValida usa os feriados da tabela 63 do SX5 (medido no Protheus).
func TestLeva7DataValidaFeriadosSX5(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cS := ""
    TCSqlExec("CREATE TABLE SX5 (X5_FILIAL CHAR(2), X5_TABELA CHAR(2), X5_CHAVE CHAR(6), X5_DESCRI CHAR(60), D_E_L_E_T_ CHAR(1))")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','1','25/12 Natal',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','2','01/01 Ano novo',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','3','21/04/27 so em 2027',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','4','07/09',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','5','*USO RESERVADO LOCALIZACAO*',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','6','28/12 apagado','*')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','12','7','29/12 outra tabela',' ')")
    TCSqlExec("INSERT INTO SX5 VALUES ('  ','63','8','21/04/26 so em 2026',' ')")
    cS += DToS(DataValida(SToD("20261226"))) + "," + DToS(DataValida(SToD("20261226"), .F.)) + ","
    cS += DToS(DataValida(SToD("20261225"))) + "," + DToS(DataValida(SToD("20261225"), .F.)) + ","
    cS += DToS(DataValida(SToD("20270101"))) + "," + DToS(DataValida(SToD("20270421"))) + ","
    cS += DToS(DataValida(SToD("20270907"))) + "," + DToS(DataValida(SToD("20261228"))) + ","
    cS += DToS(DataValida(SToD("20260421"))) + "," + DToS(DataValida(SToD("20281229")))
    ConOut(cS)
Return
`)
	want := "20261228,20261224,20261228,20261224,20270104,20270422,20270908,20261228,20260422,20281229"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// Bof() fica .T. depois de DbSkip(-1) no primeiro registro; Recno continua 1
// (medido no Protheus). Com filtro, o ponteiro vai ao 1º registro visível.
func TestLeva7BofAposSkipNoTopo(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cS := ""
    TCSqlExec("CREATE TABLE ZB1 (ZB_COD CHAR(2), ZB_VAL INTEGER, R_E_C_N_O_ INTEGER, D_E_L_E_T_ CHAR(1))")
    TCSqlExec("INSERT INTO ZB1 VALUES ('A', 1, 1, ' ')")
    TCSqlExec("INSERT INTO ZB1 VALUES ('B', 5, 2, ' ')")
    TCSqlExec("INSERT INTO ZB1 VALUES ('C', 6, 3, ' ')")
    DbUseArea(.T., "TOPCONN", "ZB1", "ZB1", .F., .F.)
    DbGoTop()
    cS += cValToChar(Bof()) + cValToChar(Eof()) + cValToChar(Recno()) + ","
    DbSkip(-1)
    cS += cValToChar(Bof()) + cValToChar(Eof()) + cValToChar(Recno()) + ","
    DbSkip(-1)
    cS += cValToChar(Bof()) + cValToChar(Recno()) + ","
    DbSkip(1)
    cS += cValToChar(Bof()) + cValToChar(Recno()) + ","
    DbGoTop()
    cS += cValToChar(Bof()) + "|"
    DbSetFilter({|| ZB1->ZB_VAL > 1}, "ZB_VAL > 1")
    DbGoTop()
    cS += cValToChar(Recno()) + cValToChar(Bof()) + ","
    DbSkip(-1)
    cS += cValToChar(Recno()) + cValToChar(Bof()) + ","
    DbSkip(1)
    cS += cValToChar(Recno()) + cValToChar(Bof())
    ConOut(cS)
Return
`)
	want := ".F..F.1,.T..F.1,.T.1,.F.2,.F.|2.F.,2.T.,3.F."
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}

// ChangeQuery traduz a concatenação de texto "+" por banco; soma numérica e
// literais ficam como estão.
func TestLeva7ChangeQueryConcatenacao(t *testing.T) {
	casos := []struct{ q, ora, my, ms string }{
		{"SELECT A + 'x' FROM T", "SELECT A || 'x' FROM T", "SELECT CONCAT(A, 'x') FROM T", "SELECT A + 'x' FROM T"},
		{"SELECT RTRIM(A) + '-' + RTRIM(B) AS K FROM T", "SELECT RTRIM(A) || '-' || RTRIM(B) AS K FROM T", "SELECT CONCAT(RTRIM(A), '-', RTRIM(B)) AS K FROM T", "SELECT RTRIM(A) + '-' + RTRIM(B) AS K FROM T"},
		{"SELECT A.X + B.Y FROM T", "SELECT A.X + B.Y FROM T", "SELECT A.X + B.Y FROM T", "SELECT A.X + B.Y FROM T"},
		{"SELECT A + 1, B + C FROM T WHERE D = 'a + b'", "SELECT A + 1, B + C FROM T WHERE D = 'a + b'", "SELECT A + 1, B + C FROM T WHERE D = 'a + b'", "SELECT A + 1, B + C FROM T WHERE D = 'a + b'"},
		{"SELECT 1 * 2 + 'x' FROM T", "SELECT 1 * 2 + 'x' FROM T", "SELECT 1 * 2 + 'x' FROM T", "SELECT 1 * 2 + 'x' FROM T"},
		{"WHERE A.F + B.C = 'x' + SUBSTRING(D, 1, 2) + 'y'", "WHERE A.F + B.C = 'x' || SUBSTR(D, 1, 2) || 'y'", "WHERE A.F + B.C = CONCAT('x', SUBSTRING(D, 1, 2), 'y')", "WHERE A.F + B.C = 'x' + SUBSTRING(D, 1, 2) + 'y'"},
		{"SELECT UPPER(A + 'z') FROM T WHERE X > +1", "SELECT UPPER(A || 'z') FROM T WHERE X > +1", "SELECT UPPER(CONCAT(A, 'z')) FROM T WHERE X > +1", "SELECT UPPER(A + 'z') FROM T WHERE X > +1"},
		{"SELECT 'it''s' + A FROM T", "SELECT 'it''s' || A FROM T", "SELECT CONCAT('it''s', A) FROM T", "SELECT 'it''s' + A FROM T"},
	}
	for _, c := range casos {
		for db, want := range map[string]string{"ORACLE": c.ora, "MYSQL": c.my, "MSSQL": c.ms} {
			got := changeQuery(c.q, db)
			if got != want {
				t.Errorf("%s: %s\n got %s\nwant %s", db, c.q, got, want)
			}
		}
		// Postgres e SQLite usam "||" como o Oracle (SUBSTRING muda só no Oracle/SQLite)
		pg := strings.ReplaceAll(c.ora, "SUBSTR(", "SUBSTRING(")
		if got := changeQuery(c.q, "POSTGRES"); got != pg {
			t.Errorf("POSTGRES: %s\n got %s\nwant %s", c.q, got, pg)
		}
		if got := changeQuery(c.q, "SQLITE"); got != c.ora {
			t.Errorf("SQLITE: %s\n got %s\nwant %s", c.q, got, c.ora)
		}
	}
}

func TestLeva7ChangeQueryConcatenaNoSQLite(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local aR
    TCSqlExec("CREATE TABLE ZCQ (A VARCHAR(5), N INTEGER)")
    TCSqlExec("INSERT INTO ZCQ VALUES ('ab ', 4)")
    aR := TCSqlQuery(ChangeQuery("SELECT RTRIM(A) + '-' + 'z' AS K, N + 1 AS M FROM ZCQ"))
    ConOut(aR[1]:K + "|" + cValToChar(aR[1]:M))
Return
`)
	if out != "ab-z|5" {
		t.Fatalf("saida %q", out)
	}
}

// motorDBAccessFalso imita o DBAccess pela bridge: não entende PRAGMA e só
// informa a estrutura pelos metadados da consulta (DescribeTable).
type motorDBAccessFalso struct {
	*db.SQLiteEngine
}

func (m motorDBAccessFalso) QueryRows(q string, args ...any) ([]map[string]string, error) {
	if strings.HasPrefix(strings.ToUpper(q), "PRAGMA") {
		return nil, errors.New("PRAGMA não suportado")
	}
	return m.SQLiteEngine.QueryRows(q, args...)
}

func (m motorDBAccessFalso) DescribeTable(table string) ([]db.FieldDesc, error) {
	if table != "ZST" {
		return nil, errors.New("tabela inexistente")
	}
	return []db.FieldDesc{{Name: "ZS_COD", Type: "C", Size: 6}, {Name: "ZS_VAL", Type: "N", Size: 12, Dec: 2},
		{Name: "ZS_DT", Type: "D", Size: 8}, {Name: "R_E_C_N_O_", Type: "F", Size: 10}}, nil
}

func TestLeva7DBStructTCStructViaDBAccess(t *testing.T) {
	sq, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sq.Close()
	eng := motorDBAccessFalso{sq}
	v := NewVM(compilarPrg(t, "User Function T()\nReturn\n"), false)
	v.SetDBEngine(eng)
	nat := map[string]func([]advplrt.Value) (advplrt.Value, error){}
	v.registerDbgenericasNatives(nat)
	v.registerDbaccessNatives(nat)
	v.currentAlias = "ZST"
	got, err := nat["DBSTRUCT"](nil)
	if err != nil {
		t.Fatal(err)
	}
	var linhas []string
	for _, r := range got.(*advplrt.ArrayValue).Elements {
		e := r.(*advplrt.ArrayValue).Elements
		linhas = append(linhas, advplrt.ToString(e[0])+":"+advplrt.ToString(e[1])+":"+advplrt.ToString(e[2])+":"+advplrt.ToString(e[3]))
	}
	// R_E_C_N_O_ fica fora do DbStruct de tabela (medido no Protheus)
	if want := "ZS_COD:C:6:0 ZS_VAL:N:12:2 ZS_DT:D:8:0"; strings.Join(linhas, " ") != want {
		t.Fatalf("DBSTRUCT = %q, quer %q", strings.Join(linhas, " "), want)
	}
	dbstate.mu.Lock()
	dbstate.conns[998] = &dbstateConn{id: 998, driver: "DBACCESS", engine: eng, sqlEng: eng, remote: true}
	dbstate.active = 998
	dbstate.mu.Unlock()
	defer func() { dbstate.mu.Lock(); delete(dbstate.conns, 998); dbstate.mu.Unlock() }()
	got, err = nat["TCSTRUCT"]([]advplrt.Value{advplrt.NewString("ZST")})
	if err != nil {
		t.Fatal(err)
	}
	r := got.(*advplrt.ArrayValue)
	if len(r.Elements) != 4 {
		t.Fatalf("TCSTRUCT linhas = %d, quer 4", len(r.Elements))
	}
	e := r.Elements[1].(*advplrt.ArrayValue).Elements
	if advplrt.ToString(e[0]) != "ZS_VAL" || advplrt.ToString(e[1]) != "N" || advplrt.ToFloat(e[3]) != 12 || advplrt.ToFloat(e[4]) != 2 || advplrt.ToString(e[5]) != "N" {
		t.Fatalf("TCSTRUCT[2] = %v", e)
	}
}
