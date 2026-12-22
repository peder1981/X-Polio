package vm

// Leva 6 — grupo tela: mensagens, utilidades de janela e browse.
//
// Sem interface (lote/job) as funções visuais dão o mesmo erro que o
// Protheus mediu em job: "JOB threads doesn't support remote/visual
// components." (ApMsgNoYes, FWAlert*).

import (
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

const l6TelaErroJob = "JOB threads doesn't support remote/visual components."

// l6TelaVisual devolve o erro de job quando não há interface.
func (v *VM) l6TelaVisual() error {
	if v.uiProvider == nil {
		return advplrt.NewError(l6TelaErroJob)
	}
	return nil
}

func (v *VM) registerLeva6Tela(n map[string]nativeFn) {
	v.registerLeva6TelaAx(n)
	v.registerLeva6TelaCtl(n)
	v.registerLeva6TelaModelo(n)
	// ApMsgNoYes(cMsg, [cTitulo]) -> .T. se Sim (o padrão da tela é "Não").
	n["APMSGNOYES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.l6TelaVisual(); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
	}
	n["FWALERTNOYES"] = n["APMSGNOYES"]
	n["FWALERTYESNO"] = n["APMSGNOYES"]
	n["FWALERTSUCESS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.l6TelaVisual(); err != nil {
			return advplrt.Nil, err
		}
		v.uiProvider.MsgInfo(getArgString(args, 0, ""), getArgString(args, 1, ""))
		return advplrt.True, nil
	}
	n["FWALERTSUCCESS"] = n["FWALERTSUCESS"]

	// medido em job: ProcessMessages() -> .F.; ProcessMessage() -> .T.
	n["PROCESSMESSAGES"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	n["PROCESSMESSAGE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
}
