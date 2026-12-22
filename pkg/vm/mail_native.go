// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"fmt"
	"net/smtp"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// mailState é o estado Go da classe TMailMessage: parâmetros da mensagem e
// do servidor SMTP, setados via métodos antes de Send() (mesmo estilo de
// configuração por método já usado em WSRestServer/MCPServer neste
// projeto, em vez de emular a API por-propriedade do TMailMessage real do
// Protheus). Envio via net/smtp da stdlib — sem CGO, sem dependência
// externa, mesmo padrão do resto do AdvPP.
type mailState struct {
	from    string
	to      []string
	subject string
	body    string
	server  string
	port    string
	user    string
	pass    string
	files   []string
}

func newTMailMessageObject() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TMailMessage", nil)
	obj.Native = &mailState{port: "587"}
	for _, p := range []string{"CFROM", "CTO", "CCC", "CBCC", "CSUBJECT", "CBODY"} {
		obj.Props[p] = advplrt.NewString("")
	}
	obj.Props["MSGBODYTYPE"] = advplrt.NewString("text/html")
	return obj
}

// callTMailMessageMethod implementa a classe nativa TMailMessage: envio de
// e-mail real via SMTP (net/smtp, stdlib) — capacidade de compilador nova,
// motivada pela necessidade futura de mala direta do GesCon (o GesCon em
// si não consome esta classe ainda; fica disponível pro Plano 2).
func (v *VM) callTMailMessageMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	st, ok := obj.Native.(*mailState)
	if !ok {
		return fmt.Errorf("TMailMessage: objeto sem estado interno")
	}

	switch method {
	case "NEW":
		v.push(obj)
	case "SETSERVER":
		st.server = advplrt.ToString(getArg(args, 0))
		if len(args) > 1 {
			st.port = advplrt.ToString(args[1])
		}
		v.push(advplrt.Nil)
	case "SETAUTH":
		st.user = advplrt.ToString(getArg(args, 0))
		st.pass = advplrt.ToString(getArg(args, 1))
		v.push(advplrt.Nil)
	case "SETFROM":
		st.from = advplrt.ToString(getArg(args, 0))
		v.push(advplrt.Nil)
	case "ADDTO":
		st.to = append(st.to, advplrt.ToString(getArg(args, 0)))
		v.push(advplrt.Nil)
	case "SETSUBJECT":
		st.subject = advplrt.ToString(getArg(args, 0))
		v.push(advplrt.Nil)
	case "SETBODY":
		st.body = advplrt.ToString(getArg(args, 0))
		v.push(advplrt.Nil)
	case "CLEAR":
		for _, p := range []string{"CFROM", "CTO", "CCC", "CBCC", "CSUBJECT", "CBODY"} {
			obj.Props[p] = advplrt.NewString("")
		}
		st.files = nil
		v.push(advplrt.Nil)
	case "ATTACHFILE":
		v.push(advplrt.NewNumber(float64(l6AttachFile(st, advplrt.ToString(getArg(args, 0))))))
	case "SEND":
		if o, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
			if m, ok := o.Native.(*l6MailMgr); ok {
				v.push(advplrt.NewNumber(float64(l6SendMessage(obj, st, m))))
				return nil
			}
		}
		if st.server == "" {
			return advplrt.NewError("TMailMessage:Send: chame SetServer() primeiro")
		}
		if st.from == "" || len(st.to) == 0 {
			return advplrt.NewError("TMailMessage:Send: chame SetFrom() e AddTo() primeiro")
		}
		if err := l6SemCRLF("cabeçalho", append([]string{st.from, st.subject}, st.to...)...); err != nil {
			v.push(advplrt.False)
			return advplrt.NewError(fmt.Sprintf("TMailMessage:Send: %v", err))
		}
		msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s\r\n",
			st.from, strings.Join(st.to, ", "), st.subject, st.body)
		var auth smtp.Auth
		if st.user != "" {
			auth = smtp.PlainAuth("", st.user, st.pass, st.server)
		}
		addr := st.server + ":" + st.port
		if err := smtp.SendMail(addr, auth, st.from, st.to, []byte(msg)); err != nil {
			v.push(advplrt.False)
			return advplrt.NewError(fmt.Sprintf("TMailMessage:Send: %v", err))
		}
		v.push(advplrt.True)
	default:
		return fmt.Errorf("TMailMessage: método desconhecido %s", method)
	}
	return nil
}
