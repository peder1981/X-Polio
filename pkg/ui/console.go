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

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// OutputConsole represents a core AdvPP type.
type OutputConsole struct {
	mu     sync.Mutex
	label  *widget.Label
	scroll *container.Scroll
	output []string
}

// NewOutputConsole performs a core operation.
func NewOutputConsole() *OutputConsole {
	label := widget.NewLabel("")
	label.Wrapping = fyne.TextWrapWord
	label.TextStyle = fyne.TextStyle{Monospace: true}

	scroll := container.NewScroll(label)
	scroll.SetMinSize(fyne.NewSize(0, 150))

	return &OutputConsole{
		label:  label,
		scroll: scroll,
		output: make([]string, 0),
	}
}

func (c *OutputConsole) GetWidget() fyne.CanvasObject {
	return c.scroll
}

// Append é seguro para concorrência: o botão "Perguntar ao PiG" publica
// respostas de uma goroutine (a inferência não pode travar a UI).
func (c *OutputConsole) Append(text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.output = append(c.output, text)
	c.updateDisplay()
}

func (c *OutputConsole) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.output = make([]string, 0)
	c.label.SetText("")
}

func (c *OutputConsole) updateDisplay() {
	display := ""
	for _, line := range c.output {
		display += line + "\n"
	}
	c.label.SetText(display)
	c.scroll.ScrollToBottom()
}
