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

package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/tools/shared"
	"github.com/advpl/compiler/pkg/vm"
	"github.com/advpl/compiler/pkg/webapp"
	"github.com/advpl/compiler/pkg/webapp/frontend"
	"github.com/advpl/compiler/pkg/webui"
)

// serveWebApp: advplc serve <fonte> --webapp-so <webapp.so>. As telas
// (MsgInfo/MsgYesNo/FWGetText/MSDIALOG…) são desenhadas pelo front-end
// oficial do SmartClient WebApp, lido do webapp.so do próprio usuário.
// ponytail: sem --watch, --debug-port, REST e TLS neste modo — ligar
// quando o fluxo básico estiver em uso.
func serveWebApp(sourceFile string, bc *compiler.Bytecode, opts *Options) error {
	if opts.watch || opts.debugPort != "" || opts.tlsCert != "" || opts.tlsKey != "" {
		return fmt.Errorf("--webapp-so ainda não combina com --watch, --debug-port ou TLS")
	}
	fe, err := frontend.Open(opts.webappSO)
	if err != nil {
		return err
	}
	if fe.Version != webapp.FrontendVersion {
		fmt.Fprintf(os.Stderr, "Aviso: front-end %s, protocolo gerado do %s — telas podem divergir\n", fe.Version, webapp.FrontendVersion)
	}
	program := strings.ToUpper(strings.TrimSuffix(filepath.Base(sourceFile), filepath.Ext(sourceFile)))
	srv := webapp.NewServer(fe, program, func(ui *webapp.Provider) error {
		v := vm.NewVM(bc, true)
		v.SetUIProvider(ui)
		if st, err := os.Stat(sourceFile); err == nil && st.IsDir() {
			v.SetSourceDir(sourceFile)
		} else {
			v.SetSourceDir(filepath.Dir(sourceFile))
		}
		attachDatabase(v, opts)
		defer v.CloseOwnedConnections()
		return executaPrograma(v, opts.main)
	})
	host := os.Getenv("ADVPL_SERVE_HOST")
	if host == "" {
		host = "localhost"
	}
	addr := host + ":" + shared.ResolveWebUIPort(opts.port)
	fmt.Fprintf(os.Stderr, "SmartClient WebApp %s em http://%s/\n", fe.Version, addr)
	return http.ListenAndServe(addr, webui.SameOrigin(srv))
}
