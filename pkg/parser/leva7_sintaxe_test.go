package parser

import "testing"

// Fontes mínimos (sintéticos) com construções que o compilador do Protheus
// aceita (medido no AppServer) e que o X-Polio recusava.
func TestSintaxeLeva7Compila(t *testing.T) {
	casos := map[string]string{
		"atribuicao composta encadeada": `User Function A()
Local cA := "", cB := "", cC := "", cD := ""
cA += cB += cC += cD
Return cA
`,
		"coordenada com composta encadeada": `User Function A()
Local nLin := 1, nInc := 2, oSay, cV := ""
@ nLin += nInc-=1,090 Get cV Object oSay
Return
`,
		"coluna com atribuicao composta no @ PSAY": `User Function A()
Local nLin := 1, nPos := 2
@nLin,nPos+=4 PSAY "05"
Return
`,
		"linha com chamada e soma no @ PSAY": `User Function A()
@Prow()+2,000 PSAY "x"
Return
`,
		"@ com quatro coordenadas e BOX": `User Function A()
@ 06,04,21,04 Box 'x'
Return
`,
		"dois pontos separado do igual": `User Function A()
Local o := Nil
o:lWordWrap : = .F.
o:lOutro :	= .T.
Return
`,
		"subscrito vazio": `User Function A()
Local aV := {{1,2}}
Local x := Transform(aV[][2], "@E 999")
Return x
`,
		"dois pontos duplo apos objeto": `User Function A()
Local o := Nil, x := 1
IIf(x == 0, o::Enable(), o:Disable())
Return
`,
	}
	for nome, src := range casos {
		if _, err := parseSrc(t, src); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}

func TestSintaxeLeva7MsgetComAtribuicao(t *testing.T) {
	src := `User Function A()
Local oDlg, cNome := "", cX := "a"
@ 030,058 MSGET cNome : = (Trim(cX)+If(Len(cX)>1,"  ","")) When .F. SIZE 250,009 OF oDlg PIXEL
Return
`
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

func TestSintaxeLeva7ParamTypeVariosTipos(t *testing.T) {
	src := `Method Cell(xStyle) Class Planilha
	PARAMTYPE 0	VAR xStyle	AS NUMERIC,OBJECT	OPTIONAL
	PARAMTYPE 1	VAR xOutro	AS CHARACTER,NUMERIC,ARRAY	OPTIONAL DEFAULT 5
Return Self
`
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

func TestSintaxeLeva7AsteriscoAposFechamento(t *testing.T) {
	src := `User Function A()
Local x := 1, n
If x == 1
	x := 2
Endif*
For n := 1 To 2
	If x == 2
		x := 3
	endif*/
Next
Return x * 2
`
	if _, err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

func TestSintaxeLeva7AtAposReturn(t *testing.T) {
	for nome, src := range map[string]string{
		"apos return com parenteses":  "User Function A()\n\nReturn(nil)\n\n\t@Prow()+2,000 PSAY \"x\"\n",
		"apos return e outra funcao":  "User Function A()\nReturn(nil)\n\t@Prow()+2,000 PSAY \"x\"\nStatic Function B()\nReturn\n",
		"set color com cor sem aspas": "User Function A()\n\tSet Color to W+/R\n\tSet Color To N/W,,,,\nReturn\n",
	} {
		if _, err := parseSrc(t, src); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}
