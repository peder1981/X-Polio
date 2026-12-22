package parser

import "testing"

// Fontes mínimos (próprios) com construções reais que o Protheus compila.
func TestSintaxeLeva6Compila(t *testing.T) {
	casos := map[string]string{
		"prepare environment com USER/PASSWORD literais": `User Function A()
PREPARE ENVIRONMENT EMPRESA "99" FILIAL "01" USER 'admin' PASSWORD 'x' TABLES 'SA1,SB1'
Return
`,
		"prepare environment com USER/PASSWORD variaveis e MODULO": `User Function A()
Local cU := "a", cP := "b"
PREPARE ENVIRONMENT EMPRESA "99" FILIAL "01" USER cU PASSWORD cP MODULO "FAT"
Return
`,
		"default com cadeia de indice e propriedade": `WSMETHOD Teste WSSERVICE Svc
Local nY := 1
DEFAULT ::Itens[nY]:Quant := {}
DEFAULT oWS:Lista[nY][2] := 0
Return .T.
`,
		"nome de funcao comecando com digito": `User Function 51340004()
Return U_15Cpi(1)

User Function 15Cpi(l)
Return l

Static Function 2PCP22(l)
Return l
`,
		"local sem nome": `User Function A()
Local := .T.
Local := _lRet := .F.
Return
`,
		"comando abreviado a 4+ letras": `User Function A()
Local cV := "x"
Repla A1_NOME with cV, A1_COD with "b"
Dele For A1_COD <> "N"
REPLACE A1_COD WITH cV := "z"
Return
`,
		"try exception do tryexception.ch": `Static Function A(n)
	Local cMsg := ""
	TRY EXCEPTION
		If !( n )
			Break
		Endif
	CATCH EXCEPTION
		cMsg := aTryException[Len(aTryException),04]:Description + CRLF
	END EXCEPTION
	TRY EXCEPTION
		n := 1
	CATCH EXCEPTION USING oErr
		cMsg := oErr:Description
	END EXCEPTION
Return .T.

Static Function B(oError as object) as character
Return ""
`,
		"clausula vazia antes de SIZE e FIELDS com virgula": `User Function A()
Local oDlg, lChk := .F., cObs := ""
@ 112, 10 CheckBox oChk Var lChk Prompt "Todos" Message Size 40, 007 Pixel Of oDlg
@ 1,1 MSPANEL oPan Prompt Size 120,120 of oDlg
@ 060,050 Get oObs VAR cObs MEMO When Size 195,40 PIXEL OF oDlg
@ 020,003 ListBox oL Fields, HEADER "a","b" Size 379,185 Of oDlg Pixel
Return
`,
		"macro com texto colado depois do ponto": `User Function A()
Local cArea := "SB1->"
Local x := &cArea.B1_GRUPO
Local y := &cArea. + "1"
Return
`,
		"funcao com nome qualificado": `User Function mod.sub.Nome()
Return
`,
		"item vazio em codeblock": `User Function A()
Local b := {|| x := 1,, y := 2 }
Return
`,
		"user web function": `User Web Function Teste()
Return "ok"
`,
		"class from Object": `class Meu from Object
	public method novo()
endclass
method novo() class Meu
return self
`,
	}
	for nome, src := range casos {
		if err := parseFonte(src); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}
