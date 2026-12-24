#include "totvs.ch"
User Function TTIMERE2E()
    Local oDlg, oTmr, nN := 0, cHora := Space(8)
    DEFINE MSDIALOG oDlg TITLE "Relogio" FROM 0, 0 TO 120, 240 PIXEL
    @ 10, 10 GET cHora SIZE 60, 10 OF oDlg PIXEL
    @ 40, 10 BUTTON "Sair" SIZE 40, 12 OF oDlg PIXEL ACTION oDlg:End()
    oTmr := TTimer():New(300, {|| nN++, cHora := "tique " + cValToChar(nN), ConOut(cHora), If(nN >= 4, oDlg:End(), Nil)}, oDlg)
    oTmr:Activate()
    ACTIVATE MSDIALOG oDlg CENTERED
    ConOut("fim " + cValToChar(nN))
Return
