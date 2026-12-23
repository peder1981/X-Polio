Static Function V(x)
Local c := ""
Local cT := ValType(x)
If cT == "C"
  c := "C" + cValToChar(Len(x)) + "[" + x + "]"
ElseIf cT == "N"
  c := "N[" + cValToChar(x) + "] S=[" + Str(x,30,8) + "]"
ElseIf cT == "L"
  c := "L" + IIf(x, "T", "F")
ElseIf cT == "D"
  c := "D" + DToS(x)
Else
  c := cT
EndIf
Return c
Static Function P(cN, bB)
Local xR
Local cE := ""
Local bOld := ErrorBlock({|e| cE := e:Description, Break(e)})
Begin Sequence
  xR := Eval(bB)
  ConOut(">>" + PadR(cN, 28) + " = " + V(xR))
Recover
  ConOut(">>" + PadR(cN, 28) + " ERRO " + cE)
End Sequence
ErrorBlock(bOld)
Return
User Function F9()
Local x := 10/4
Local nBig := 123456789.123456789
Local cA := "a"
Local xN := Nil
Local n1 := 1
P("Str(12345678.9)", {|| Str(12345678.9)})
P("Str(123456789.5)", {|| Str(123456789.5)})
P("Str(999999999.5)", {|| Str(999999999.5)})
P("Str(99999999.99)", {|| Str(99999999.99)})
P("Str(9999999.99)", {|| Str(9999999.99)})
P("Str(999999.99)", {|| Str(999999.99)})
P("Str(1234567890.5)", {|| Str(1234567890.5)})
P("Str(12345678901.5)", {|| Str(12345678901.5)})
P("Str(123456789012.5)", {|| Str(123456789012.5)})
P("Str(999999999.99)", {|| Str(999999999.99)})
P("Str(999999999.9)", {|| Str(999999999.9)})
P("Str(999999999.999)", {|| Str(999999999.999)})
P("Str(100000000.01)", {|| Str(100000000.01)})
P("Str(123456789.12)", {|| Str(123456789.12)})
P("Str(123456789.123)", {|| Str(123456789.123)})
P("Str(123456789.1234)", {|| Str(123456789.1234)})
P("Str(123456789.12345)", {|| Str(123456789.12345)})
P("Str(123456789.123456)", {|| Str(123456789.123456)})
P("Str(123456789.1234567)", {|| Str(123456789.1234567)})
P("Str(12345678.12)", {|| Str(12345678.12)})
P("Str(1234567.12)", {|| Str(1234567.12)})
P("Str(99999999.5)", {|| Str(99999999.5)})
P("Str(9999999.5)", {|| Str(9999999.5)})
P("Transform(0.5,'.99')", {|| Transform(0.5,".99")})
P("Transform(0.25,'.99')", {|| Transform(0.25,".99")})
P("Transform(0.75,'.99')", {|| Transform(0.75,".99")})
P("Transform(0.05,'.99')", {|| Transform(0.05,".99")})
P("Transform(1.25,'.99')", {|| Transform(1.25,".99")})
P("Transform(0.5,'.9')", {|| Transform(0.5,".9")})
P("Transform(0.5,'.9999')", {|| Transform(0.5,".9999")})
P("Transform(0.5,'9')", {|| Transform(0.5,"9")})
P("Transform(0.5,'99')", {|| Transform(0.5,"99")})
P("Transform(1.5,'9')", {|| Transform(1.5,"9")})
P("Transform(0,'.99')", {|| Transform(0,".99")})
P("Transform(0.5,'@E .99')", {|| Transform(0.5,"@E .99")})
P("n1/0", {|| n1/0})
P("0/0", {|| 0/0})
P("n1%0", {|| n1%0})
P("Mod(n1,0)", {|| Mod(n1,0)})
P("Int(n1/0)", {|| Int(n1/0)})
P("Str(n1/0)", {|| Str(n1/0)})
Return
