#include "totvs.ch"
User Function XPMSCBM()
    Local cMod := GetEnv("XPMOD"), nDen := Val(GetEnv("XPDEN")), nTam := Val(GetEnv("XPTAM")), xR, cR
    Local bE := ErrorBlock({|e| Break(e)})
    If nDen == 0
        nDen := Nil
    EndIf
    If nTam == 0
        nTam := Nil
    EndIf
    MSCBPRINTER(cMod, "LPT1", nDen, nTam, .T.)
    MSCBCHKSTATUS(.F.)
    Begin Sequence
        xR := MSCBLOADGRF("XPTESTE.BMP")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R001 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E001 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBLOADGRF("XPTESTE.PCX")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R002 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E002 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBEGIN(1, 6)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R003 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E003 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "2", "01,01")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R004 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E004 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R005 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E005 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "2", "02,02")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R006 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E006 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "1", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R007 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E007 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "C", "10,10")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R008 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E008 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "A", "012,008")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R009 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E009 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "0", "035,035")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R010 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E010 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "0", "020,030")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R011 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E011 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "4", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R012 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E012 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "N", "3", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R013 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E013 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "2", "01,01")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R014 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E014 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R015 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E015 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "2", "02,02")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R016 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E016 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "1", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R017 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E017 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "C", "10,10")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R018 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E018 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "A", "012,008")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R019 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E019 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "0", "035,035")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R020 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E020 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "0", "020,030")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R021 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E021 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "4", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R022 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E022 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "R", "3", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R023 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E023 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "2", "01,01")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R024 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E024 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R025 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E025 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "2", "02,02")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R026 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E026 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "1", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R027 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E027 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "C", "10,10")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R028 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E028 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "A", "012,008")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R029 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E029 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "0", "035,035")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R030 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E030 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "0", "020,030")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R031 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E031 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "4", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R032 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E032 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "I", "3", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R033 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E033 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "2", "01,01")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R034 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E034 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R035 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E035 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "2", "02,02")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R036 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E036 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "1", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R037 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E037 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "C", "10,10")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R038 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E038 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "A", "012,008")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R039 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E039 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "0", "035,035")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R040 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E040 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "0", "020,030")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R041 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E041 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "4", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R042 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E042 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "Ab 12", "B", "3", "1,2")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R043 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E043 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "SEM TAM", "N", "0")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R044 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E044 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "SEM FONTE")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R045 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E045 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "REV", "N", "0", "30,30", .T.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R046 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E046 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "  esp  ", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R047 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E047 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "  esp  ", "N", "0", "30,30", .F., .F., , .F., .T.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R048 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E048 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, "ação ^ ~ _ x", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R049 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E049 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(12.5, 3.3, "frac", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R050 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E050 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(5, 7, 123, "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R051 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E051 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBGRAFIC(2, 3, "XPTESTE")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R052 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E052 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBGRAFIC(2.3, 2.5, "XPTESTE", .T.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R053 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E053 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBEND()
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R054 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E054 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBEGIN(3, 4, 50)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R055 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E055 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "MB01", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R056 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E056 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "MB02", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R057 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E057 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "123456789012", "N", "MB03", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R058 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E058 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "123456789012", "N", "MB04", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R059 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E059 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "MB05", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R060 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E060 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "MB06", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R061 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E061 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "MB07", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R062 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E062 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "A", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R063 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E063 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "3", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R064 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E064 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "N", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R065 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E065 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "1", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R066 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E066 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "C", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R067 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E067 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "1234567", "N", "2", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R068 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E068 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "123456789012", "N", "E", 8)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R069 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E069 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "R", "MB07", 10)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R070 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E070 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "I", "MB07", 10)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R071 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E071 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "B", "MB07", 10)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R072 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E072 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB07", 10, .T., .T., .F.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R073 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E073 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB07", 10, .F., .F., .F.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R074 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E074 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB07", 10, .F., .T., .T.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R075 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E075 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB07", 10, .F., .T., .F., "B", 3, 2)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R076 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E076 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "123456", "N", "MB07", 10, .F., .T., .F., "C", 1, 3)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R077 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E077 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB07")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R078 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E078 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "ABC123", "N", "MB02", 10, .T.)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R079 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E079 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYBAR(5, 10, "12345678", "N", "MB01", 10, .F., .T., .F., , 2, 3)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R080 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E080 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBEND()
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R081 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E081 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBEGIN(2)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R082 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E082 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBOX(1, 2, 30, 20)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R083 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E083 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBOX(30, 20, 1, 2, 4)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R084 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E084 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBOX(1, 2, 30, 20, 3, "W")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R085 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E085 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBLINEH(1, 5, 40)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R086 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E086 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBLINEH(40, 5, 1, 5, "W")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R087 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E087 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBLINEV(10, 1, 30)
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R088 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E088 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBLINEV(10, 30, 1, 2, "W")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R089 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E089 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBWRITE("^FO10,10^FDRAW^FS" + CHR(13) + CHR(10))
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R090 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E090 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBWRITE("SEMCRLF")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R091 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E091 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBINFOETI("Desc Etq", "100X50")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R092 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E092 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAYMEMO(2, 2, 40, 3, "linha um linha dois linha tres", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R093 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E093 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBEND()
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R094 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E094 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBBEGIN()
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R095 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E095 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBSAY(1, 1, "SO", "N", "0", "30,30")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R096 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E096 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBEND()
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R097 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E097 " + oE:Description)
    End Sequence
    Begin Sequence
        xR := MSCBWRITE("FORA")
        cR := cValToChar(xR)
        cR := StrTran(StrTran(cR, CHR(13), "\r"), CHR(10), "\n")
        ConOut("R098 " + ValType(xR) + " " + cR)
    Recover Using oE
        ConOut("E098 " + oE:Description)
    End Sequence
    xR := MSCBCLOSEPRINTER()
    ConOut("RCLOSE " + ValType(xR) + " " + cValToChar(xR))
    ErrorBlock(bE)
    ConOut("M fim")
Return
