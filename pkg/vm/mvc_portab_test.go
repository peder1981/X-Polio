package vm

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Cenário MVC de portabilidade: o mesmo DDL (tipos por dialeto) e o mesmo
// programa rodam no SQLite (sempre) e nos bancos remotos
// (mvc_integration_test.go, -tags=integration).
type mvcIntDB struct {
	name, driver, char, num, intT, recno string
	cfg                                  db.ConnConfig
}

func (d mvcIntDB) c(n int) string { return strings.Replace(d.char, "%d", strconv.Itoa(n), 1) }

func (d mvcIntDB) ddl() []string {
	c := d.c
	return []string{
		"CREATE TABLE SX3 (X3_ARQUIVO " + c(3) + ", X3_ORDEM " + c(2) + ", X3_CAMPO " + c(10) + ", X3_TIPO " + c(1) +
			", X3_TAMANHO " + d.intT + ", X3_DECIMAL " + d.intT + ", X3_TITULO " + c(12) + ", D_E_L_E_T_ " + c(1) + " DEFAULT ' ', R_E_C_N_O_ " + d.intT + ")",
		"CREATE TABLE SIX (INDICE " + c(3) + ", ORDEM " + c(1) + ", CHAVE " + c(60) + ", D_E_L_E_T_ " + c(1) + " DEFAULT ' ', R_E_C_N_O_ " + d.intT + ")",
		"CREATE TABLE ZZ1 (ZZ1_FILIAL " + c(2) + " DEFAULT '  ', ZZ1_COD " + c(6) + ", ZZ1_QTD " + d.num +
			", D_E_L_E_T_ " + c(1) + " DEFAULT ' ', R_E_C_N_O_ " + d.recno + ", R_E_C_D_E_L_ " + d.intT + " DEFAULT 0)",
		"CREATE TABLE ZZ2 (ZZ2_FILIAL " + c(2) + " DEFAULT '  ', ZZ2_NUM " + c(6) + ", ZZ2_ITEM " + c(2) + ", ZZ2_VAL " + d.num +
			", D_E_L_E_T_ " + c(1) + " DEFAULT ' ', R_E_C_N_O_ " + d.recno + ", R_E_C_D_E_L_ " + d.intT + " DEFAULT 0)",
		// chave única como a do Protheus: item repetido no mesmo pedido falha no banco
		"CREATE UNIQUE INDEX ZZ2_UNQ ON ZZ2 (ZZ2_FILIAL, ZZ2_NUM, ZZ2_ITEM, R_E_C_D_E_L_)",
		"INSERT INTO SX3 VALUES ('ZZ1','01','ZZ1_FILIAL','C',2,0,'Filial',' ',1)",
		"INSERT INTO SX3 VALUES ('ZZ1','02','ZZ1_COD','C',6,0,'Codigo',' ',2)",
		"INSERT INTO SX3 VALUES ('ZZ1','03','ZZ1_QTD','N',12,2,'Qtd',' ',3)",
		"INSERT INTO SX3 VALUES ('ZZ2','01','ZZ2_FILIAL','C',2,0,'Filial',' ',4)",
		"INSERT INTO SX3 VALUES ('ZZ2','02','ZZ2_NUM','C',6,0,'Num',' ',5)",
		"INSERT INTO SX3 VALUES ('ZZ2','03','ZZ2_ITEM','C',2,0,'Item',' ',6)",
		"INSERT INTO SX3 VALUES ('ZZ2','04','ZZ2_VAL','N',12,2,'Valor',' ',7)",
		"INSERT INTO SIX VALUES ('ZZ1','1','ZZ1_FILIAL+ZZ1_COD',' ',8)",
	}
}

const mvcIntProg = `
Static Function ModelI()
    Local oModel := MPFormModel():New("ZZ1I")
    oModel:AddFields("ZZ1MASTER", , FWFormStruct(1, "ZZ1"))
    oModel:AddGrid("ZZ2DETAIL", "ZZ1MASTER", FWFormStruct(1, "ZZ2"))
    oModel:SetRelation("ZZ2DETAIL", {{"ZZ2_FILIAL", 'xFilial("ZZ2")'}, {"ZZ2_NUM", "ZZ1_COD"}}, "ZZ2_FILIAL+ZZ2_NUM+ZZ2_ITEM")
    oModel:SetPrimaryKey({"ZZ1_FILIAL", "ZZ1_COD"})
Return oModel

Static Function Q(cSql)
Return cValToChar(TCSqlQuery(cSql)[1]:N)

User Function T()
    Local oM := ModelI(), lOk
    Private lMsErroAuto := .F.
    lOk := FWMVCRotAuto(oM, "ZZ1", 3, {{"ZZ1MASTER", {{"ZZ1_COD", "000001", Nil}, {"ZZ1_QTD", 3, Nil}}}, {"ZZ2DETAIL", {{{"ZZ2_ITEM", "01", Nil}, {"ZZ2_VAL", 5.25, Nil}}, {{"ZZ2_ITEM", "02", Nil}, {"ZZ2_VAL", 6, Nil}}}}})
    ConOut(cValToChar(lOk) + Q("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '") + "|" + Q("SELECT SUM(ZZ2_VAL) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '"))
    lOk := FWMVCRotAuto(oM, "ZZ1", 4, {{"ZZ1MASTER", {{"ZZ1_COD", "000001", Nil}, {"ZZ1_QTD", 8, Nil}}}, {"ZZ2DETAIL", {{{"LINPOS", "ZZ2_ITEM", "02"}, {"AUTDELETA", "S", Nil}}, {{"LINPOS", "ZZ2_ITEM", "01"}, {"ZZ2_VAL", 15, Nil}}, {{"ZZ2_ITEM", "05", Nil}, {"ZZ2_VAL", 50, Nil}}}}})
    ConOut(cValToChar(lOk) + Q("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '") + "|" + Q("SELECT SUM(ZZ2_VAL) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = ' '") + "|" + Q("SELECT ZZ1_QTD AS N FROM ZZ1 WHERE ZZ1_COD = '000001'") + "|" + Q("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000001' AND D_E_L_E_T_ = '*' AND R_E_C_D_E_L_ = R_E_C_N_O_"))
    // item repetido: a 2ª linha falha na chave única; nada do pedido fica gravado
    lOk := FWMVCRotAuto(oM, "ZZ1", 3, {{"ZZ1MASTER", {{"ZZ1_COD", "000002", Nil}}}, {"ZZ2DETAIL", {{{"ZZ2_ITEM", "01", Nil}, {"ZZ2_VAL", 1, Nil}}, {{"ZZ2_ITEM", "01", Nil}, {"ZZ2_VAL", 2, Nil}}}}})
    ConOut(cValToChar(lOk) + cValToChar(lMsErroAuto) + Q("SELECT COUNT(*) AS N FROM ZZ1 WHERE ZZ1_COD = '000002'") + Q("SELECT COUNT(*) AS N FROM ZZ2 WHERE ZZ2_NUM = '000002'"))
    lOk := FWMVCRotAuto(oM, "ZZ1", 5, {{"ZZ1MASTER", {{"ZZ1_COD", "000001", Nil}}}})
    ConOut(cValToChar(lOk) + Q("SELECT COUNT(*) AS N FROM ZZ1 WHERE D_E_L_E_T_ = ' '") + Q("SELECT COUNT(*) AS N FROM ZZ2 WHERE D_E_L_E_T_ = ' '"))
Return
`

const mvcIntWant = ".T.2|11.25\n.T.2|65|8|1\n.F..T.00\n.T.00"

func runMvcInt(t *testing.T, d mvcIntDB, eng interface {
	DBEngine
	Exec(string, ...any) error
}) {
	t.Helper()
	for _, q := range d.ddl() {
		if err := eng.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	v := NewVM(compilarPrg(t, mvcIntProg), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	if got := strings.TrimSpace(out.String()); got != mvcIntWant {
		t.Fatalf("%s: saida:\n%s\nquer:\n%s", d.name, got, mvcIntWant)
	}
}

func TestMVCPortabilidadeSQLite(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	runMvcInt(t, mvcIntDB{name: "sqlite", char: "VARCHAR(%d)", num: "NUMERIC", intT: "INTEGER", recno: "INTEGER PRIMARY KEY"}, eng)
}

// motor sem PRAGMA (como o DBAccess): só SQL comum.
type semPragma struct{ DBEngine }

func (e semPragma) QueryRows(q string, a ...any) ([]map[string]string, error) {
	if strings.HasPrefix(strings.ToUpper(q), "PRAGMA") {
		return nil, fmt.Errorf("sintaxe desconhecida: %s", q)
	}
	return e.DBEngine.(SQLEngine).QueryRows(q, a...)
}
func (e semPragma) Exec(q string, a ...any) error { return e.DBEngine.(SQLEngine).Exec(q, a...) }

// como o DbapiSQLEngine: SetOrder e transação, sem NextRecno
func (e semPragma) SetOrder(o string) { e.DBEngine.(interface{ SetOrder(string) }).SetOrder(o) }
func (e semPragma) BeginTx() error    { return e.DBEngine.(mvcTxEngine).BeginTx() }
func (e semPragma) CommitTx() error   { return e.DBEngine.(mvcTxEngine).CommitTx() }
func (e semPragma) RollbackTx() error { return e.DBEngine.(mvcTxEngine).RollbackTx() }

func TestMVCColunasSemPragma(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	d := mvcIntDB{name: "sem-pragma", char: "VARCHAR(%d)", num: "NUMERIC", intT: "INTEGER", recno: "INTEGER PRIMARY KEY"}
	for _, q := range d.ddl() {
		if err := eng.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	se := semPragma{eng}
	if c := tableCols(se, "SX3"); !c["X3_CAMPO"] || !c["X3_ORDEM"] || c["NAOHA"] {
		t.Fatalf("SX3 sem PRAGMA: %v", c)
	}
	// tabela vazia: sem PRAGMA nem catálogo (information_schema/ALL_TAB_COLUMNS)
	// não há de onde tirar as colunas — o SQLite não tem catálogo SQL.
	if c := tableCols(se, "ZZ1"); len(c) != 0 {
		t.Fatalf("ZZ1 vazia: %v", c)
	}
	if err := eng.Exec("INSERT INTO ZZ1 (ZZ1_COD, ZZ1_QTD, R_E_C_N_O_) VALUES ('1', 2, 1)"); err != nil {
		t.Fatal(err)
	}
	if c := tableCols(se, "ZZ1"); !c["ZZ1_COD"] || !c["R_E_C_N_O_"] {
		t.Fatalf("ZZ1 com linha: %v", c)
	}
	f := (&VM{natives: map[string]*advplrt.FunctionValue{}}).mvcCamposFisicos(se, "ZZ1")
	ids := ""
	for _, x := range f {
		ids += x.ID + ":" + advplrt.ToString(x.M[mfTipo]) + " "
	}
	if ids != "ZZ1_COD:C ZZ1_FILIAL:C ZZ1_QTD:C " {
		t.Fatalf("campos físicos sem PRAGMA: %q", ids)
	}
}

func TestMVCPortabilidadeSemPragma(t *testing.T) {
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	runMvcInt(t, mvcIntDB{name: "sem-pragma", char: "VARCHAR(%d)", num: "NUMERIC", intT: "INTEGER", recno: "INTEGER PRIMARY KEY"}, semPragma{eng})
}

// Campo C vai ao banco completado até o tamanho, como o Protheus grava: no
// Oracle '' é NULL e quebraria os filtros "= ' '".
func TestMVCValorSQLCompletaCaractere(t *testing.T) {
	f := newMvcField("ZZ1_COD", "C", "Cod", 6, 0)
	for in, want := range map[string]string{"": "      ", "12": "12    ", "1234567": "1234567"} {
		if got := mvcSQLValue(f, advplrt.NewString(in)); got != want {
			t.Errorf("%q -> %q, quer %q", in, got, want)
		}
	}
	if got := mvcSQLValue(newMvcField("X", "C", "X", 0, 0), advplrt.NewString("")); got != " " {
		t.Errorf("sem tamanho: %q", got)
	}
	if got := mvcSQLValue(newMvcField("ZZ1_OBS", "M", "Obs", 10, 0), advplrt.NewString("ab")); got != "ab" {
		t.Errorf("memo não é completado: %q", got)
	}
}
