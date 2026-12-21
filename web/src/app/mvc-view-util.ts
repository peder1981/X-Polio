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

// Regras puras da tela do FWExecView (sem Angular, testáveis com node --test):
// o espelho do spec que a VM manda (pkg/vm/mvc_execview.go) e das ações.

export interface MvcField {
  id: string; type: string; size: number; dec: number; title?: string; picture?: string;
  canChange?: boolean; combo?: string[]; order?: string; virtual?: boolean;
}
export interface MvcSheet { id: string; title: string; children?: MvcNode[]; }
export interface MvcNode {
  type: 'box' | 'folder' | 'view'; id: string; vertical?: boolean; pixel?: boolean; size?: number;
  kind?: string; sub?: string; title?: string; increment?: string; flags?: Record<string, boolean>;
  fields?: MvcField[]; sheets?: MvcSheet[]; active?: number; children?: MvcNode[];
}
export interface MvcLine { values: Record<string, any>; deleted?: boolean; inserted?: boolean; }
export interface MvcSub { grid: boolean; line: number; lines: MvcLine[]; }
export interface MvcButton { title: string; tooltip?: string; ops?: number[]; }
export interface MvcSpec {
  title: string; operation: number; readOnly: boolean;
  layout: { desc: string; root: MvcNode[]; buttons?: MvcButton[] };
  data: Record<string, MvcSub>; error: string; errorField?: string;
  okLabel?: string; cancelLabel?: string; noOk?: boolean;
}
export interface MvcAction {
  action: string; sub?: string; line?: number; field?: string; value?: string; index?: number;
  folder?: string; sheet?: number;
}

/** Opções de um combo "1=Sim;2=Não" (ou lista ["1=Sim","2=Não"]). */
export function comboOptions(combo: string[] | string | undefined): { value: string; label: string }[] {
  const items = typeof combo === 'string' ? combo.split(';') : (combo ?? []);
  return items.filter(s => s.trim() !== '').map(s => {
    const i = s.indexOf('=');
    return i < 0 ? { value: s.trim(), label: s.trim() } : { value: s.slice(0, i).trim(), label: s.slice(i + 1).trim() };
  });
}

/** Boxes verticais ficam lado a lado; o resto empilha. */
export function isRowOfColumns(list: MvcNode[]): boolean {
  return list.length > 0 && list.every(n => n.type === 'box' && n.vertical);
}

/** O campo aceita edição nesta linha? */
export function canEdit(spec: MvcSpec, node: MvcNode, f: MvcField, line: MvcLine): boolean {
  if (spec.readOnly || f.canChange === false || line.deleted) { return false; }
  if (node.flags?.['onlyView']) { return false; }
  if (node.kind === 'GRID' && node.flags?.['noUpdate'] && !line.inserted) { return false; }
  return true;
}

/** Texto do campo para o input (número com vírgula decimal, lógico como T/F). */
export function displayValue(f: MvcField, v: any): string {
  if (v === null || v === undefined) { return ''; }
  if (f.type === 'N' && typeof v === 'number') {
    return f.dec > 0 ? v.toFixed(f.dec).replace('.', ',') : String(v);
  }
  if (f.type === 'L') { return v ? 'T' : 'F'; }
  return String(v);
}

/** Respostas ao FWExecView: a VM espera UMA ação por spec (cada evento
 *  "mvcview" tem um id). Uma ação feita antes de chegar o spec seguinte —
 *  o OK clicado logo depois de editar um campo, cujo change já foi — fica
 *  na fila e vai para o próximo spec, em vez de se perder. */
export class MvcReplyQueue {
  private id = 0;
  private replied = true;
  private queue: MvcAction[] = [];
  private send: (id: number, a: MvcAction) => void;
  constructor(send: (id: number, a: MvcAction) => void) { this.send = send; }

  /** chegou um spec novo (id do evento) */
  spec(id: number) {
    this.id = id;
    this.replied = false;
    const a = this.queue.shift();
    if (a) { this.reply(a); }
  }

  act(a: MvcAction) {
    if (this.replied) { this.queue.push(a); return; }
    this.reply(a);
  }

  private reply(a: MvcAction) {
    this.replied = true;
    if (a.action === 'ok' || a.action === 'cancel' || a.action === 'close') { this.queue = []; }
    this.send(this.id, a);
  }
}
