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

package webui

import (
	"errors"
	"regexp"
)

// AppResolver devolve o programa de um app ("" = página inicial). Erro
// ErrAppNaoEncontrado vira 404; outros erros, 500.
type AppResolver func(app string) (RunFunc, error)

// ErrAppNaoEncontrado: não há programa com esse nome.
var ErrAppNaoEncontrado = errors.New("app não encontrado")

var reNomeApp = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// NomeDeAppValido: só letras, dígitos, '_' e '-' (até 64): o nome nunca vira
// caminho de arquivo (sem '/', '.', NUL).
func NomeDeAppValido(nome string) bool { return reNomeApp.MatchString(nome) }

// NewApps cria o servidor de vários programas: cada sessão roda o app pedido
// em /events?app=<nome>, e /app/<nome> serve a página.
func NewApps(titulo string, resolve AppResolver) *Server {
	return &Server{sourceName: titulo, resolve: resolve, sessions: map[string]*session{}}
}
