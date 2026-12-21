package vm

import "testing"

func TestBeginSqlExecuta(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local cAlias := GetNextAlias(), cNome := "O'BRIEN", dIni := SToD("20260101")
    Local cWhere := "%" + "VALOR > 1" + "%", cS := ""
    TCSqlExec("CREATE TABLE SA1 (A1_FILIAL VARCHAR(2), A1_NOME VARCHAR(20), A1_DTCAD VARCHAR(8), VALOR NUMERIC(5,1), D_E_L_E_T_ VARCHAR(1) DEFAULT ' ', R_E_C_N_O_ INTEGER)")
    TCSqlExec("INSERT INTO SA1 VALUES ('" + xFilial("SA1") + "', 'O''BRIEN', '20260105', 2, ' ', 1)")
    TCSqlExec("INSERT INTO SA1 VALUES ('" + xFilial("SA1") + "', 'ANA', '20251231', 3, ' ', 2)")
    TCSqlExec("INSERT INTO SA1 VALUES ('" + xFilial("SA1") + "', 'MARIANA', '20260110', 0.5, ' ', 3)")
    TCSqlExec("INSERT INTO SA1 VALUES ('" + xFilial("SA1") + "', 'APAGADO', '20260110', 9, '*', 4)")
    BeginSql Alias cAlias
        COLUMN A1_DTCAD AS DATE
        %noparser%
        SELECT A1_NOME, A1_DTCAD, VALOR
          FROM %table:SA1% SA1
         WHERE A1_FILIAL = %xFilial:SA1%
           AND SA1.%notDel%
           AND (A1_NOME = %Exp:cNome% OR A1_NOME LIKE '%ANA%')
           AND A1_DTCAD >= %Exp:dIni%
           AND %Exp:cWhere%
         ORDER BY A1_NOME
    EndSql
    While !(cAlias)->(Eof())
        cS += AllTrim((cAlias)->A1_NOME) + ":" + ValType((cAlias)->A1_DTCAD) + ";"
        (cAlias)->(DbSkip())
    EndDo
    ConOut(cS)
    BeginSql Alias "QRY"
        SELECT COUNT(*) N FROM %table:SA1% WHERE %notDel%
    EndSql
    ConOut(cValToChar(QRY->N))
Return
`)
	if want := "O'BRIEN:D;\n3"; out != want {
		t.Fatalf("saida %q quer %q", out, want)
	}
}

// cQuery := ChangeQuery(cQuery) é o idioma Protheus: não pode perder a consulta.
func TestChangeQueryDevolveConsulta(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local cQuery := "SELECT 1 N"
    cQuery := ChangeQuery(cQuery)
    ConOut(cQuery)
Return
`)
	if out != "SELECT 1 N" {
		t.Fatalf("saida %q", out)
	}
}
