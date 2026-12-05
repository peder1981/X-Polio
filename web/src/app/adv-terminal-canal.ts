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

// Saída dos terminais (op "term"), por id. Fica fora de adv-terminal.ts
// para o app.ts não puxar o xterm.js para o pacote inicial: o
// AdvTerminal é carregado sob demanda (@defer). Bytes que chegam antes de
// o componente existir ficam guardados e são escritos quando ele registra.
const escritores = new Map<number, (d: Uint8Array) => void>();
const pendentes = new Map<number, Uint8Array[]>();

export function entregaTerm(id: number, dados: Uint8Array) {
  const w = escritores.get(id);
  if (w) { w(dados); return; }
  pendentes.set(id, [...(pendentes.get(id) ?? []), dados]);
}

// registraTerm liga o escritor do terminal id e já escreve o que estava
// pendente.
export function registraTerm(id: number, w: (d: Uint8Array) => void) {
  escritores.set(id, w);
  for (const d of pendentes.get(id) ?? []) { w(d); }
  pendentes.delete(id);
}

export function removeTerm(id: number) {
  escritores.delete(id);
}
