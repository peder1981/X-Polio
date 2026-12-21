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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// maxDownload limita o arquivo mandado ao navegador (vai em base64 no SSE).
const maxDownload = 64 << 20

// DeliverFile implementa vm.FileDeliverer: manda o arquivo gerado (planilha,
// relatório) ao navegador, que o baixa.
func (p *Provider) DeliverFile(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.Size() > maxDownload {
		return fmt.Errorf("arquivo %s grande demais para o navegador (%d bytes, máximo %d)", path, st.Size(), maxDownload)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data, err := json.Marshal(map[string]any{"name": filepath.Base(path), "content": b}) // []byte vira base64
	if err != nil {
		return err
	}
	select {
	case p.s.events <- event{Type: "download", Data: data}:
	case <-p.s.quit:
	}
	return nil
}
