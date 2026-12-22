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

// Package frontend lê o front-end do SmartClient WebApp embutido no
// webapp.so do usuário. O front-end NÃO é distribuído com o X-Polio.
package frontend

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
)

// Frontend é o conjunto de arquivos (index.html, resources/...) embutido no
// webapp.so, já como fs.FS. Version é a versão do front-end (ex.: "10.2.5").
type Frontend struct {
	FS      fs.FS
	Version string
	JSPath  string // resources/js/webapp-<versão>-frontend.min.js
}

var reFrontendJS = regexp.MustCompile(`^resources/js/webapp-([0-9.]+)-frontend\.min\.js$`)

// Open lê o webapp.so e devolve o ZIP do front-end embutido nele.
// O .so inteiro vai para a memória (alguns MB); o ZIP não fica no fim do
// arquivo, então o início é calculado pelo End Of Central Directory.
func Open(soPath string) (*Frontend, error) {
	data, err := os.ReadFile(soPath)
	if err != nil {
		return nil, err
	}
	zr, err := embeddedZip(data)
	if err != nil {
		return nil, fmt.Errorf("webapp: %s: %w", soPath, err)
	}
	fe := &Frontend{FS: zr}
	for _, f := range zr.File {
		if m := reFrontendJS.FindStringSubmatch(f.Name); m != nil {
			fe.Version, fe.JSPath = m[1], f.Name
		}
	}
	if fe.JSPath == "" {
		return nil, fmt.Errorf("webapp: %s: front-end JS não encontrado no ZIP embutido", soPath)
	}
	if _, err := fs.Stat(zr, "index.html"); err != nil {
		return nil, fmt.Errorf("webapp: %s: index.html ausente no ZIP embutido", soPath)
	}
	return fe, nil
}

// ReadFile lê um arquivo do front-end.
func (fe *Frontend) ReadFile(name string) ([]byte, error) {
	return fs.ReadFile(fe.FS, path.Clean(name))
}

// embeddedZip procura, do fim para o começo, um EOCD cujo diretório central
// aponte para um local header válido — o primeiro que fechar é o ZIP.
func embeddedZip(data []byte) (*zip.Reader, error) {
	eocdSig := []byte("PK\x05\x06")
	for end := len(data); ; {
		i := bytes.LastIndex(data[:end], eocdSig)
		if i < 0 {
			return nil, fmt.Errorf("ZIP embutido não encontrado")
		}
		end = i
		if i+22 > len(data) {
			continue
		}
		cdSize := int64(binary.LittleEndian.Uint32(data[i+12:]))
		cdOff := int64(binary.LittleEndian.Uint32(data[i+16:]))
		commentLen := int(binary.LittleEndian.Uint16(data[i+20:]))
		start := int64(i) - cdSize - cdOff
		stop := i + 22 + commentLen
		if start < 0 || stop > len(data) || !bytes.HasPrefix(data[start:], []byte("PK\x03\x04")) {
			continue
		}
		zr, err := zip.NewReader(bytes.NewReader(data[start:stop]), int64(stop)-start)
		if err == nil && len(zr.File) > 0 {
			return zr, nil
		}
	}
}

// FrontendJS devolve o código do front-end (usado pelo gerador de codecs).
func (fe *Frontend) FrontendJS() (string, error) {
	b, err := fe.ReadFile(fe.JSPath)
	return string(b), err
}
