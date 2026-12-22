package vm

import "testing"

// Valores esperados medidos no Protheus real (empresa 99, filial 01).

const leva6UsuarioBase = `
Static Function Base6U()
    TCSqlExec("CREATE TABLE SYS_USR (USR_ID TEXT, USR_CODIGO TEXT, USR_NOME TEXT, USR_MSBLQL TEXT, USR_EMAIL TEXT, USR_DEPTO TEXT, USR_CARGO TEXT, USR_DTINC TEXT, USR_DTLOGON TEXT, USR_HRLOGON TEXT, USR_IPLOGON TEXT, USR_CNLOGON TEXT, USR_USERSOLOGON TEXT, USR_QTDACESSOS REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR (R_E_C_N_O_,USR_ID,USR_CODIGO,USR_NOME,USR_MSBLQL,USR_EMAIL,USR_DEPTO,USR_CARGO,USR_DTINC,USR_DTLOGON,USR_HRLOGON,USR_IPLOGON,USR_CNLOGON,USR_USERSOLOGON) VALUES (1,'000000','Administrador','Peder Munksgaard','2','','','','20241223','20261003','19:11:57','172.17.0.3','laptop-peder','@')")
    TCSqlExec("INSERT INTO SYS_USR (R_E_C_N_O_,USR_ID,USR_CODIGO,USR_NOME,USR_MSBLQL,USR_EMAIL,USR_DEPTO,USR_CARGO,USR_DTINC,USR_DTLOGON,USR_HRLOGON,USR_IPLOGON,USR_CNLOGON,USR_USERSOLOGON) VALUES (2,'000002','peder','Peder Munksgaard','2','peder@itmix.com.br','','','20241224','20261004','13:50:56','172.18.0.4','laptop-peder','@')")
    TCSqlExec("INSERT INTO SYS_USR (R_E_C_N_O_,USR_ID,USR_CODIGO,USR_NOME,USR_MSBLQL,USR_EMAIL,USR_DEPTO,USR_CARGO,USR_DTINC,USR_DTLOGON,USR_HRLOGON) VALUES (7,'000003','teste.rest','Teste REST Alterado','2','teste.alt@rest.com','Q','','20260927','','')")
    TCSqlExec("INSERT INTO SYS_USR (R_E_C_N_O_,USR_ID,USR_CODIGO,USR_NOME,USR_MSBLQL,USR_EMAIL,USR_DEPTO,USR_CARGO,USR_DTINC) VALUES (9,'000005','uacs.tst','Usuario Teste UACS Alterado','1','uacs@teste.com','TESTEX','Analista','20260927')")
    TCSqlExec("INSERT INTO SYS_USR (R_E_C_N_O_,USR_ID,USR_CODIGO,USR_NOME,D_E_L_E_T_) VALUES (10,'000009','apagado','Apagado','*')")
    TCSqlExec("CREATE TABLE SYS_GRP_GROUP (GR__ID TEXT, GR__CODIGO TEXT, GR__NOME TEXT, GR__MSBLQL TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_GRP_GROUP (R_E_C_N_O_,GR__ID,GR__CODIGO,GR__NOME) VALUES (1,'000000','Administradores','Administradores'), (2,'*','*','DEFAULT')")
    TCSqlExec("INSERT INTO SYS_GRP_GROUP (R_E_C_N_O_,GR__ID,GR__CODIGO,GR__NOME,D_E_L_E_T_) VALUES (3,'000001','999999','GRUPO TESTE REPL V2','*')")
    TCSqlExec("CREATE TABLE SYS_USR_GROUPS (USR_ID TEXT, USR_GRUPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_USR_GROUPS (R_E_C_N_O_,USR_ID,USR_GRUPO,D_E_L_E_T_) VALUES (1,'000002','000000','*'), (5,'000002','*',' '), (6,'000002','000000',' '), (8,'000003','000000',' '), (9,'000003','*',' ')")
    TCSqlExec("CREATE TABLE SYS_GRP_MODULE (GR__ID TEXT, GR__MODULO REAL, GR__NIVEL REAL, GR__ARQMENU TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_GRP_MODULE (GR__ID,GR__MODULO,GR__NIVEL,GR__ARQMENU) VALUES ('000000',1,9,'A90BEC52C18641EF8E830242AC120005'), ('000000',2,9,'9C822794C18641EFA4730242AC120005'), ('000000',3,9,'/system/sigacon.xnu'), ('000000',99,9,'A90BEC52C18641EF8E830242AC120005')")
    TCSqlExec("CREATE TABLE SYS_GRP_ACCESS (GR__ID TEXT, GR__ACESSO TEXT, GR__CODACESSO REAL, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SYS_GRP_ACCESS (GR__ID,GR__ACESSO,GR__CODACESSO) VALUES ('000000','T',1), ('000000','T',2), ('000000','F',3), ('000000','T',200)")
    TCSqlExec("CREATE TABLE SM0 (M0_CODIGO TEXT, M0_CODFIL TEXT, M0_NOME TEXT, M0_FILIAL TEXT, M0_NOMECOM TEXT, M0_CGC TEXT, M0_SIZEFIL REAL, M0_LEIAUTE TEXT, M0_TPINSC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SM0 (M0_CODIGO,M0_CODFIL,M0_NOME,M0_FILIAL,M0_NOMECOM,M0_CGC,M0_SIZEFIL,M0_LEIAUTE,M0_TPINSC) VALUES ('99','01','TESTE','MATRIZ','','',2,'FF','0')")
Return
`

func TestLeva6UsuarioPsw(t *testing.T) {
	out := rodaComBanco(t, leva6UsuarioBase+`
User Function T()
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Base6U()
    ConOut("[" + PswID() + "]")
    PswOrder(1)
    PswSeek("000002", .T.)
    ConOut("[" + PswID() + "][" + PswChave("000002") + "][" + PswChave("000000") + "][" + PswChave() + "]")
    ConOut(cValToChar(PswName("x")) + cValToChar(Len(AllUsers())))
    ConOut(cValToChar(UsrExist("000002")) + cValToChar(UsrExist("peder")) + cValToChar(UsrExist("zzz")) + cValToChar(UsrExist(" ")))
    ConOut(cValToChar(Len(UsrRetGrp("peder"))) + UsrRetGrp("peder")[1] + UsrRetGrp("000002")[2] + cValToChar(Len(UsrRetGrp("zzz"))) + UsrRetGrp("000003")[1] + cValToChar(Len(UsrRetGrp())))
    ConOut("[" + GrpRetName("000000") + "][" + GrpRetName("*") + "][" + GrpRetName("000001") + "][" + GrpRetName("zzz") + "][" + GrpRetName() + "][" + GrpRetName("000000 ") + "]")
    aG := AllGroups()
    ConOut(cValToChar(Len(aG)) + "[" + aG[1][1][1] + "][" + aG[1][1][2] + "][" + aG[1][1][3] + "][" + aG[2][1][1] + "]" + cValToChar(Len(aG[1])))
Return
`)
	want := "[]\n[000002][peder][Administrador][]\n.F.0\n.T..F..F..F.\n2*     00000000000000\n" +
		"[Administradores               ][DEFAULT                       ][               ][               ][               ][Administradores               ]\n" +
		"2[000000][Administradores             ][Administradores               ][*     ]1"
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}

func TestLeva6UsuarioDados(t *testing.T) {
	out := rodaComBanco(t, leva6UsuarioBase+`
User Function T()
    Local a, u, m, c
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Base6U()
    a := FWSFAllUsers()
    ConOut(cValToChar(Len(a)) + cValToChar(Len(a[1])) + cValToChar(a[1][1]) + a[2][2] + a[2][5] + a[4][6] + a[4][7] + cValToChar(a[3][1]))
    a := FWSFAllUsers({"000002"}, {"USR_ID", "USR_CODIGO", "USR_NOME"})
    ConOut(cValToChar(Len(a)) + cValToChar(Len(a[1])) + a[1][3])
    a := FWSFAllUsers({"000005"}, {"USR_MSBLQL", "USR_DEPTO", "USR_CARGO", "USR_DTINC"})
    ConOut(cValToChar(Len(a[1])) + a[1][3] + a[1][5] + DToS(a[1][6]) + ValType(a[1][6]))
    ConOut(cValToChar(Len(FWSFAllUsers({"zzz"}))))
    u := FWUsrUltLog("000002")
    ConOut(DToS(u[1]) + u[2] + u[3] + u[4] + u[5] + cValToChar(Len(u)))
    u := FWUsrUltLog("000003")
    ConOut("[" + DToS(u[1]) + "][" + u[2] + "][" + u[3] + "]" + ValType(FWUsrUltLog("zzz")[1]) + FWUsrUltLog("zzz")[3])
    m := FWGrpMenu("000000")
    ConOut(cValToChar(Len(m)) + m[1] + "|" + m[2] + "|" + m[3] + "|" + m[99] + "|" + m[100])
    m := FWGrpMenu("zzz")
    ConOut(m[1] + "|" + m[2] + "|" + m[3] + "|" + m[6] + "|" + m[99])
    c := FWGrpAcess("000000")
    ConOut(cValToChar(Len(c)) + SubStr(c, 1, 4) + SubStr(c, 199, 3) + cValToChar(At("S", SubStr(FWGrpAcess("zzz"), 37, 1))))
    ConOut(FWGrpAcess("zzz") == FWGrpAcess("000002"))
Return
`)
	want := "471000002peder@itmix.com.brTESTEXAnalista7\n14peder\n61Analista20260927D\n0\n" +
		"2026100413:50:56172.18.0.4laptop-peder@5\n[        ][        ][]U\n" +
		"100019SIGAATF|029/SYSTEM/SIGACOM.XNU|039/system/sigacon.xnu|999SIGACFG|00X\n" +
		"01XSIGAATF|02X/SYSTEM/SIGACOM.XNU|03X|06XSIGAFIN|99XSIGACFG\n512SSNNNSN0\n.T."
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}

func TestLeva6UsuarioEmpresa(t *testing.T) {
	out := rodaComBanco(t, leva6UsuarioBase+`
User Function T()
    Local a, c := ""
    Private cEmpAnt := "99"
    Private cFilAnt := "01"
    Base6U()
    TCSqlExec("CREATE TABLE SX2 (X2_CHAVE TEXT, X2_MODO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX2 (X2_CHAVE,X2_MODO) VALUES ('SA1','C'), ('SX5','C'), ('SE5','E'), ('SE2','E')")
    TCSqlExec("CREATE TABLE SX3 (X3_CAMPO TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO SX3 (X3_CAMPO) VALUES ('E5_FILORIG'), ('E5_FILIAL'), ('E2_FILORIG'), ('E2_FILIAL')")
    ConOut("[" + FWSM0Layout() + "][" + FWSM0Layout(, 1) + "][" + FWSM0Layout(, 2) + "][" + FWSM0Layout(, 3) + "][" + FWSM0Layout("99", 0) + "][" + FWSM0Layout("zz", 2) + "]")
    ConOut("[" + FWCompany() + "][" + FWCompany("SA1") + "][" + FWUnitBusiness() + "][" + FWUnitBusiness("01") + "]")
    a := FWAllFilial()
    ConOut(cValToChar(Len(a)) + a[1] + cValToChar(Len(FWAllFilial("99"))) + cValToChar(Len(FWAllFilial(,,"99"))) + cValToChar(Len(FWAllFilial(,,"zz"))) + cValToChar(Len(FWAllFilial(,"SA1"))))
    a := FWArrFilAtu()
    ConOut(cValToChar(Len(a)) + a[1] + a[2] + a[5] + "[" + a[6] + "][" + a[7] + "]" + cValToChar(a[8]) + "[" + a[9] + "]" + ValType(a[10]) + cValToChar(a[11]) + cValToChar(a[12]) + a[15] + a[16] + "[" + a[18] + "]" + ValType(a[19]) + "[" + a[21] + "]")
    ConOut(cValToChar(Len(FWArrFilAtu("zz", "01"))) + cValToChar(Len(FWArrFilAtu("99", "zz"))) + cValToChar(Len(FWArrFilAtu("99"))))
    ConOut(ValType(FWCompanyName()) + "[" + FWCompanyName("zz") + "]" + FWEmpName("99") + FWEmpName("9") + FWEmpName("") + "[" + FWEmpName("zz") + "][" + FWEmpName("99  ") + "][" + FWFilRazSocial() + "]")
    ConOut(cValToChar(Len(FWEmpLoad())) + cValToChar(Len(SearchSM0("123"))) + "[" + FWPesqSM0("M0_CODFIL", "zz") + "]")
    ConOut("[" + GetRngFil({"01"}, "SA1") + "][" + GetRngFil({"01"}, "SX5") + "][" + GetRngFil({"01"}, "SE5", .T.) + "][" + GetRngFil({"01", "02"}, "SE5") + "][" + GetRngFil({}, "SE5") + "][" + GetRngFil({"9901"}, "SE5") + "]")
    ConOut("[" + FinSelFil({"01"}, "SE5") + "][" + FinSelFil({"01"}, "SE5", .F.) + "][" + FinSelFil({"01"}, "SX5", .T.) + "][" + FinSelFil({"01"}) + "][" + FinSelFil(Nil, "SE2") + "]")
    ConOut("[" + FValidFil() + "][" + FValidFil("01") + "][" + FValidFil({"zz"}, 2) + "]" + cValToChar(AmIIn(34)) + cValToChar(AmIIn()))
    ConOut(cValToChar(KillUser("zzz", "host", 1, "")) + "[" + FWLeUserLG("A1_USERLGI", 1) + "]" + cValToChar(PswName("x")))
Return
`)
	want := "[FF          ][][][FF][][]\n[][][][]\n1010101\n" +
		"24990101[TESTE                                   ][MATRIZ                                   ]2[FF          ]U.T.1FF0[              ]U[TESTE                                   ]\n" +
		"0024\nU[]TESTETESTETESTE[][][]\n00[]\n" +
		"[ = '  ' ][ = '  ' ][ = '01' ][IN ('01','02') ][ = '01' ][ = '9901' ]\n" +
		"[E5_FILORIG = '01' ][E5_FILIAL = '01' ][ = '01' ][E2_FILORIG = '01' ][E2_FILORIG = '01' ]\n" +
		"[  /01/][  /01/][  /].T..T.\n[].F."
	if out != want {
		t.Fatalf("obtido:\n%s\nesperado:\n%s", out, want)
	}
}
