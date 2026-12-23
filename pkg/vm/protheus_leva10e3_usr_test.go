package vm

import "testing"

// Complementa a base da leva 6 com o que as medições usam: regra de grupo
// por usuário e os dois usuários restantes do grupo 000000.
const l10e3UsrBase = `
Static Function Base10U()
    TCSqlExec("ALTER TABLE SYS_USR ADD COLUMN USR_GRPRULE TEXT")
    TCSqlExec("UPDATE SYS_USR SET USR_GRPRULE = '2' WHERE USR_ID IN ('000000','000002')")
    TCSqlExec("UPDATE SYS_USR SET USR_GRPRULE = '1' WHERE USR_ID = '000003'")
    TCSqlExec("INSERT INTO SYS_USR_GROUPS (R_E_C_N_O_,USR_ID,USR_GRUPO) VALUES (10,'000004','000000'), (11,'000005','000000')")
Return
`

func TestLeva10e3Usuario(t *testing.T) {
	t.Run("D1", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
Base6U()
Base10U()
Local x := Nil, a := {}, o := Nil
P("CS", {|| CreateSession()})
P("FAA", {|| FWAuthAdmin()})
P("FAA2", {|| FWAuthAdmin("admin", "")})
P("FAA3", {|| FWAuthAdmin("admin", "errada")})
P("FAU", {|| FWAuthUser()})
P("FAU2", {|| FWAuthUser("admin", "")})
P("FAU3", {|| FWAuthUser("admin", "x")})
P("FGN", {|| FWGrpName()})
P("FGN2", {|| FWGrpName("99")})
P("FGN3", {|| FWGrpName("XX")})
P("FLE", {|| FWLSEnable()})
P("FLE2", {|| FWLSEnable(1)})
P("FLE3", {|| FWLSEnable(3089)})
P("FAG", {|| FWSFAllGrps()})
P("FAG2", {|| FWSFAllGrps({"000000"})})
P("FGU", {|| FWSFGrpUsers()})
P("FGU2", {|| FWSFGrpUsers("000000")})
P("FGU3", {|| FWSFGrpUsers({"000000"})})
P("FUS", {|| FWSFUsrSup("000000")})
P("FUS2", {|| FWSFUsrSup()})
P("FUS3", {|| FWSFUsrSup("999999")})
P("FUR", {|| FWUsrGrpRule("000000")})
P("FUR2", {|| FWUsrGrpRule()})
P("FUR3", {|| FWUsrGrpRule("999999")})
P("GLK", {|| GetLSKeys()})
P("GUC", {|| GetUsrCode()})
P("GUC2", {|| GetUsrCode("admin")})
P("MUA", {|| o := MPUserAccount():New(), o:ClassName()})
P("PBL", {|| PswBlock("ZZXPNAOEXISTE")})
P("PBL2", {|| PswBlock()})
P("PGM", {|| PswGetMemo()})
P("PGM2", {|| PswOrder(1), PswSeek("000000"), PswGetMemo()})
P("PRC", {|| PswOrder(1), PswSeek("000000"), PswRecno()})
P("PRC2", {|| PswRecno()})
P("PGT", {|| PswGoTo(1), PswRet(1)[1][1]})
P("PGT2", {|| PswGoTo(999)})
P("PGT3", {|| PswGoTo()})
P("PGT4", {|| {PswGoTo(1), PswID(), PswRecno()}})
P("PIS", {|| PswInfoSession("x")})
P("PIS2", {|| PswInfoSession()})
P("PSS", {|| PswIsSession("x")})
P("PSS2", {|| PswIsSession()})
P("PVS", {|| PswValidSession("x")})
P("PVS2", {|| PswValidSession()})
P("PSE", {|| PswSerie("000000")})
P("PSE2", {|| PswSerie()})
P("PSE3", {|| PswSerie("999999")})
P("PGS", {|| PtGetSessions()})
P("PKS", {|| PtKillSession(999999)})
P("PRS", {|| PtRunInSession(999999, "Time()")})
P("SGU", {|| SSGravaUser()})
P("SGU2", {|| SSGravaUser("999999", "dns", "souser")})
P("SIA", {|| SSIsAssociate()})
P("SLU", {|| SSListUser("000000")})
P("SLU2", {|| SSListUser()})
P("SRU", {|| SSRemovUser({})})
P("SRU2", {|| SSRemovUser()})
P("PCH", {|| PswChg()})
`, `
>>CS ERRO argument #0 error, expected C->U,  function CreateSession/1
>>FAA ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FAA2 ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FAA3 ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FAU ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FAU2 ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FAU3 ERRO Function GetScreenRes() isn't available in JOB. in file ../../../interface/srvfunctions.inl at line 3818
>>FGN = C'TESTE                                   '
>>FGN2 = C'TESTE                                   '
>>FGN3 = C''
>>FLE ERRO argumento #0 , parâmetro nSlot erro, previsto N->U/56
>>FLE2 = .F.
>>FLE3 = .F.
>>FAG = {{N1,C'000000',C'Administradores             ',C'Administradores               '},{N2,C'*     ',C'*                           ',C'DEFAULT                       '}}
>>FAG2 ERRO argumento #0 , parâmetro lCache erro, previsto L->A/56
>>FGU ERRO argumento #0 , parâmetro xSeek erro, previsto N,C->U/56
>>FGU2 = {C'000002',C'000003',C'000004',C'000005'}
>>FGU3 ERRO argumento #0 , parâmetro xSeek erro, previsto N,C->A/56
>>FUS = {}
>>FUS2 = {}
>>FUS3 = {}
>>FUR = C'2'
>>FUR2 ERRO argumento #0 , parâmetro cUsrID erro, previsto C->U/56
>>FUR3 = C''
>>GLK = {}
>>GUC ERRO invalid use of httpSession in file ../../../advpl/globallst.cpp at line 357
>>GUC2 ERRO invalid use of httpSession in file ../../../advpl/globallst.cpp at line 357
>>MUA = C'MPUSERACCOUNT'
>>PBL = .F.
>>PBL2 ERRO argumento #0 , parâmetro xSeek erro, previsto N,C->U/56
>>PGM = C''
>>PGM2 = C''
>>PRC = N1
>>PRC2 = N1
>>PGT = C''
>>PGT2 = U
>>PGT3 = U
>>PGT4 = {U,C'',N0}
>>PIS = {}
>>PIS2 ERRO argument error in function Len()/1
>>PSS = .F.
>>PSS2 ERRO argument error in function Len()/1
>>PVS = .F.
>>PVS2 ERRO argument error in function Len()/1
>>PSE = C''
>>PSE2 = C''
>>PSE3 = C''
>>PGS = {}
>>PKS ERRO argument #0 error, expected C->N,  function PtKillSession/1
>>PRS ERRO argument #0 error, expected C->N,  function PtRunInSession/1
>>SGU ERRO type mismatch on + /33
>>SGU2 = .T.
>>SIA = C''
>>SLU = {}
>>SLU2 ERRO type mismatch on + /33
>>SRU = .T.
>>SRU2 ERRO argument error in function Len()/1
>>PCH ERRO argumento #0 , parâmetro cUserLogin erro, previsto C->U/56
`, leva6UsuarioBase, l10e3UsrBase)
	})
	t.Run("T81", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
Base6U()
Base10U()
Local x := Nil, a := {}, c := "", o := Nil
P("CS2", {|| CreateSession("x")})
P("CS3", {|| CreateSession("admin", "")})
P("PKS2", {|| PtKillSession("999999")})
P("PRS2", {|| PtRunInSession("999999", "Time()")})
P("PCH2", {|| PswChg("zzxpnaoexiste")})
P("PCH3", {|| PswChg("zzxpnaoexiste", "a", "b")})
P("FGU4", {|| FWSFGrpUsers(1)})
P("FGU5", {|| FWSFGrpUsers("*")})
P("FGU6", {|| FWSFGrpUsers("999999")})
P("FUR4", {|| {FWUsrGrpRule("000002"), FWUsrGrpRule("000003")}})
P("PRC3", {|| PswOrder(1), PswSeek("000003"), PswRecno()})
P("PRC4", {|| PswOrder(1), PswSeek("999999"), PswRecno()})
P("PBL3", {|| PswBlock(999)})
P("SLU3", {|| SSListUser("000002")})
P("SIA2", {|| SSIsAssociate("000002")})
P("FGN4", {|| FWGrpName("")})
P("FAG3", {|| FWSFAllGrps(.T.)})
`, `
>>CS2 ERRO argument #1 error, expected O->U,  function CreateSession/1
>>CS3 ERRO argument #1 error, expected O->C,  function CreateSession/1
>>PKS2 = U
>>PRS2 = {}
>>PCH2 ERRO argumento #1 , parâmetro cPassword erro, previsto C->U/56
>>PCH3 = .F.
>>FGU4 ERRO argument error in function Len()/1
>>FGU5 = {C'000002',C'000003'}
>>FGU6 = {}
>>FUR4 = {C'2',C'1'}
>>PRC3 = N7
>>PRC4 = N0
>>PBL3 ERRO argument #0 error, expected C->N,  function upper/1
>>SLU3 = {}
>>SIA2 = C''
>>FGN4 = C''
>>FAG3 = {{N1,C'000000',C'Administradores             ',C'Administradores               '},{N2,C'*     ',C'*                           ',C'DEFAULT                       '}}
`, leva6UsuarioBase, l10e3UsrBase)
	})
	t.Run("T91", func(t *testing.T) {
		l10e3Confere(t, `Private cEmpAnt := "99", cFilAnt := "01"
Base6U()
Base10U()
Local x := Nil, a := {}, c := "", o := Nil
P("MU1", {|| o := MPUserAccount():New(), o:Activate()})
P("MU2", {|| o := MPUserAccount():New(), o:Activate(), o:GetGrpEmpresas()})
P("MU3", {|| o := MPUserAccount():New(), o:Activate(), o:GetEmpresas("99")})
P("MU4", {|| o := MPUserAccount():New(), o:Activate(), o:IsAllCompany()})
P("MU5", {|| o := MPUserAccount():New(), o:Activate(), {o:GetLoginSize(), o:GetPswSize()}})
P("MU6", {|| o := MPUserAccount():New(), o:Activate(), o:Authentication("zzxpnao", "x")})
P("MU7", {|| o := MPUserAccount():New(), o:Activate(), o:PoliceActive()})
P("MU8", {|| o := MPUserAccount():New(), o:Activate(), o:GetModulos()})
P("MU9", {|| o := MPUserAccount():New(), o:Activate(), o:DeActivate()})
P("MU10", {|| o := MPUserAccount():New(), o:GetGrpEmpresas()})
P("MU11", {|| o := MPUserAccount():New(), o:Activate(), o:GetGrpEmpresas(.T.)})
P("MU12", {|| o := MPUserAccount():New(), o:Activate(), o:GetRules()})
P("CS4", {|| CreateSession("x", MPUserAccount():New())})
`, `
>>MU1 = U
>>MU2 ERRO variable is not an object /57
>>MU3 ERRO variable is not an object /57
>>MU4 ERRO variable is not an object /57
>>MU5 = {N150,N25}
>>MU6 = N0
>>MU7 = U
>>MU8 ERRO variable is not an object /57
>>MU9 = U
>>MU10 ERRO variable is not an object /57
>>MU11 ERRO variable is not an object /57
>>MU12 ERRO variable is not an object /57
>>CS4 ERRO argument #2 error, expected C->U,  function CreateSession/1
`, leva6UsuarioBase, l10e3UsrBase)
	})
}
