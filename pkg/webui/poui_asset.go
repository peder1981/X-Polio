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
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/advpl/compiler/pkg/tools/shared"
)

// GET /poui-asset?sid=<sessão>&p=<caminho relativo> — serve imagens e
// demais assets referenciados por componentes Po* (PoAvatar/PoImage/
// PoSlide) com src relativa. O caminho é resolvido contra o diretório
// de trabalho do serve e precisa passar pela mesma checagem do upload
// (DirUploadPermitido): nada fora da área permitida é servido, e ".."
// é rejeitado antes de qualquer I/O.

const pouiAssetMaxBytes = 10 << 20 // 10 MB por asset

// pouiAssetExtImagem: extensões que /poui-asset serve (whitelist).
var pouiAssetExtImagem = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".svg": true, ".ico": true, ".bmp": true,
}

func (srv *Server) handlePouiAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	// O sid precisa ser de uma sessão viva — asset não é endpoint público.
	sid := r.URL.Query().Get("sid")
	srv.mu.Lock()
	_, ok := srv.sessions[sid]
	srv.mu.Unlock()
	if !ok {
		http.Error(w, "sessão desconhecida", http.StatusNotFound)
		return
	}
	rel := filepath.FromSlash(r.URL.Query().Get("p"))
	if rel == "" || strings.Contains(rel, "\x00") {
		http.Error(w, "caminho inválido", http.StatusBadRequest)
		return
	}
	// Qualquer visitante tem sessão (a tela de login já é o programa), então
	// sid não autentica nada: sem esta lista, /poui-asset lia banco, fontes e
	// .git do diretório do serviço. Só imagens, que é o uso do PoAvatar/PoImage.
	if !pouiAssetExtImagem[strings.ToLower(filepath.Ext(rel))] {
		http.Error(w, "tipo de asset não permitido", http.StatusForbidden)
		return
	}
	cwd, err := os.Getwd()
	if err != nil {
		http.Error(w, "indisponível", http.StatusInternalServerError)
		return
	}
	abs := filepath.Join(cwd, rel)
	// Checagem de caminho idêntica ao upload: dentro do cwd ou de um
	// poui_upload_dirs configurado — e nunca acima da raiz permitida.
	if !shared.DirUploadPermitido(abs) {
		http.Error(w, "fora da área permitida", http.StatusForbidden)
		return
	}
	// Garante que o arquivo real (após symlinks) continua permitido.
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
		if !shared.DirUploadPermitido(abs) {
			http.Error(w, "fora da área permitida", http.StatusForbidden)
			return
		}
	}
	st, err := os.Stat(abs)
	if err != nil || st.IsDir() {
		http.Error(w, "não encontrado", http.StatusNotFound)
		return
	}
	if st.Size() > pouiAssetMaxBytes {
		http.Error(w, "asset acima do limite", http.StatusRequestEntityTooLarge)
		return
	}
	if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(abs))); ct != "" {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("Cache-Control", "private, max-age=300")
	http.ServeFile(w, r, abs)
}
