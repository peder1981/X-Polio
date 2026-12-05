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

package ui

import "strings"

// ConsoleWriter adapts an OutputConsole to io.Writer, splitting arbitrary
// writes (e.g. VM console output, or a subprocess's combined stdout/stderr)
// into line-based Append calls; a partial trailing line is buffered until
// the next Write completes it.
type ConsoleWriter struct {
	console *OutputConsole
	partial string
}

// NewConsoleWriter performs a core operation.
func NewConsoleWriter(console *OutputConsole) *ConsoleWriter {
	return &ConsoleWriter{console: console}
}

func (w *ConsoleWriter) Write(p []byte) (int, error) {
	w.partial += string(p)
	lines := strings.Split(w.partial, "\n")
	for _, line := range lines[:len(lines)-1] {
		w.console.Append(line)
	}
	w.partial = lines[len(lines)-1]
	return len(p), nil
}
