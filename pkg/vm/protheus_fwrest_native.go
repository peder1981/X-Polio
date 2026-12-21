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
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// FWRest: cliente REST do framework. GetHTTPCode devolve caractere (como no
// Protheus); com SetChkStatus(.T.), o padrão, resposta fora de 2xx faz o
// método devolver .F. e GetLastError traz a linha de status.

type fwRest struct {
	host, path, body, getParams string
	timeout                     time.Duration
	chk                         bool
	result, lastErr, code       string
}

const fwRestTimeout = 120 * time.Second

func (v *VM) registerFWRestNatives(n map[string]nativeFn) {
	n["FWREST"] = func(args []advplrt.Value) (advplrt.Value, error) {
		obj := advplrt.NewObject("FWRest", nil)
		obj.Native = &fwRest{host: getArgString(args, 0, ""), timeout: fwRestTimeout, chk: true}
		return obj, nil
	}
}

func (r *fwRest) do(method string, header advplrt.Value, body string) bool {
	r.result, r.lastErr, r.code = "", "", ""
	url := strings.TrimRight(r.host, "/") + "/" + strings.TrimLeft(r.path, "/")
	if r.getParams != "" && method == http.MethodGet {
		sep := "?"
		if strings.Contains(url, "?") {
			sep = "&"
		}
		url += sep + strings.TrimLeft(r.getParams, "?&")
	}
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		r.lastErr = err.Error()
		return false
	}
	for _, h := range strs(header) {
		if k, val, ok := strings.Cut(h, ":"); ok {
			req.Header.Add(strings.TrimSpace(k), strings.TrimSpace(val))
		}
	}
	resp, err := (&http.Client{Timeout: r.timeout}).Do(req)
	if err != nil {
		r.lastErr = err.Error()
		return false
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		r.lastErr = err.Error()
		return false
	}
	r.result, r.code = string(b), strconv.Itoa(resp.StatusCode)
	if r.chk && (resp.StatusCode < 200 || resp.StatusCode > 299) {
		r.lastErr = fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
		return false
	}
	return true
}

func (v *VM) callFWRestMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	r, ok := obj.Native.(*fwRest)
	if !ok {
		return fmt.Errorf("FWRest: objeto sem estado interno")
	}
	ret := advplrt.Value(advplrt.Nil)
	switch method {
	case "NEW":
		r.host = getArgString(args, 0, r.host)
		ret = obj
	case "SETPATH":
		r.path = getArgString(args, 0, "")
	case "SETPOSTPARAMS":
		r.body = getArgString(args, 0, "")
	case "GETPOSTPARAMS":
		ret = advplrt.NewString(r.body)
	case "SETGETPARAMS":
		r.getParams = getArgString(args, 0, "")
	case "SETCHKSTATUS":
		r.chk = advplrt.ToBool(getArg(args, 0))
	case "SETTIMEOUT":
		if s := advplrt.ToFloat(getArg(args, 0)); s > 0 {
			r.timeout = time.Duration(s * float64(time.Second))
		}
	case "GET":
		if p := getArgString(args, 1, ""); p != "" {
			r.getParams = p
		}
		ret = advplrt.NewBool(r.do(http.MethodGet, getArg(args, 0), ""))
	case "POST":
		ret = advplrt.NewBool(r.do(http.MethodPost, getArg(args, 0), r.body))
	case "PUT":
		ret = advplrt.NewBool(r.do(http.MethodPut, getArg(args, 0), getArgString(args, 1, r.body)))
	case "DELETE":
		ret = advplrt.NewBool(r.do(http.MethodDelete, getArg(args, 0), getArgString(args, 1, "")))
	case "GETRESULT":
		ret = advplrt.NewString(r.result)
	case "GETLASTERROR":
		ret = advplrt.NewString(r.lastErr)
	case "GETHTTPCODE":
		ret = advplrt.NewString(r.code)
	default:
		return fmt.Errorf("FWRest: método %s não suportado", method)
	}
	obj.SetProp("CRESULT", advplrt.NewString(r.result))
	v.push(ret)
	return nil
}
