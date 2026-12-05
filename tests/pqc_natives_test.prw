// Fixture: natives pós-quânticos (PQCKeyGen/PQCSign/PQCVerify/PQCSeal/
// PQCOpen/PQCPubFpr). Requer ADVPP_PQ_PASS no ambiente (chaves v2).
// Rode com: ADVPP_PQ_PASS=teste advplc run tests/pqc_natives_test.prw
#include "totvs.ch"

User Function PqcNativeT()
    Local lOk := .T.
    Local cPayload := "sub|emp|fil|ip|iat|exp"
    Local cSig := ""
    Local cEnv := ""
    Local cPlain := ""
    Local cFpr := ""

    ConOut("== PQCKeyGen ==")
    If !PQCKeyGen("ML-DSA-44", "pqc_fixture_sig")
        ConOut("FALHOU: keygen sig (ADVPP_PQ_PASS definido?)")
        Return .F.
    EndIf
    If !PQCKeyGen("ML-KEM-768", "pqc_fixture_kem", "kem")
        ConOut("FALHOU: keygen kem")
        Return .F.
    EndIf
    ConOut("OK: keygen sig+kem")

    ConOut("== Sign/Verify ==")
    cSig := PQCSign("pqc_fixture_sig", cPayload)
    If Empty(cSig)
        ConOut("FALHOU: sign retornou vazio")
        Return .F.
    EndIf
    If !PQCVerify("pqc_fixture_sig", cPayload, cSig)
        ConOut("FALHOU: verify de assinatura válida")
        Return .F.
    EndIf
    ConOut("OK: sign+verify")

    // Adulteração: payload modificado deve falhar (fail-closed)
    If PQCVerify("pqc_fixture_sig", cPayload + "x", cSig)
        ConOut("FALHOU: verify aceitou payload adulterado")
        Return .F.
    EndIf
    // Assinatura truncada deve falhar
    If PQCVerify("pqc_fixture_sig", cPayload, Left(cSig, 8))
        ConOut("FALHOU: verify aceitou sig truncada")
        Return .F.
    EndIf
    ConOut("OK: verify rejeita adulterações")

    ConOut("== Envelope KEM ==")
    cEnv := PQCSeal("pqc_fixture_kem", Encode64("segredo-de-sessao"))
    If Empty(cEnv)
        ConOut("FALHOU: seal retornou vazio")
        Return .F.
    EndIf
    cPlain := PQCOpen("pqc_fixture_kem", cEnv)
    If cPlain != Encode64("segredo-de-sessao")
        ConOut("FALHOU: open roundtrip diverge: " + cPlain)
        Return .F.
    EndIf
    ConOut("OK: seal+open roundtrip")

    ConOut("== Fingerprint ==")
    cFpr := PQCPubFpr("pqc_fixture_sig")
    If Empty(cFpr)
        ConOut("FALHOU: fingerprint vazio")
        Return .F.
    EndIf
    ConOut("OK: fingerprint " + cFpr)

    ConOut("OK: 4/4 verificacoes passaram.")
Return lOk
