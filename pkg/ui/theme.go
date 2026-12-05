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
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// advppPrimary é o mesmo azul-petróleo usado no tema web (advplc serve,
// web/src/styles.css --color-brand-01-base) — consistência visual entre
// os dois jeitos de rodar um programa AdvPP.
var advppPrimary = color.NRGBA{R: 0x0f, G: 0x6e, B: 0x68, A: 0xff}

// Theme retema só a cor primária (botões, seleção, foco) sobre o tema
// padrão do Fyne — mantém contraste/acessibilidade do tema base intactos,
// só troca a matiz de roxo/azul padrão pela identidade visual do AdvPP.
type appTheme struct {
	fyne.Theme
}

// NewTheme retorna o tema visual padrão do AdvPP pra aplicações desktop
// (standalone build e advpp-ide) — usar em vez de theme.DefaultTheme().
func NewTheme() fyne.Theme {
	return &appTheme{Theme: theme.DefaultTheme()}
}

func (t *appTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNamePrimary {
		return advppPrimary
	}
	return t.Theme.Color(name, variant)
}
