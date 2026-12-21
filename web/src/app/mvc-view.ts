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

// Tela do FWExecView (pkg/vm/mvc_execview.go): espelho do spec que a VM
// manda (layout da view + dados do modelo + erro) e das ações que voltam.
// Cada alteração vai para a VM, que valida, roda gatilhos e devolve o spec
// atualizado — a tela não guarda regra de negócio.

import { Component, EventEmitter, Input, Output } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import {
  canEdit, comboOptions, displayValue, isRowOfColumns,
  type MvcAction, type MvcField, type MvcLine, type MvcNode, type MvcSpec, type MvcSub,
} from './mvc-view-util';

export type { MvcAction, MvcSpec } from './mvc-view-util';

@Component({
  selector: 'adv-mvc-view',
  imports: [NgTemplateOutlet],
  template: `
    <div class="advpp-mvc-overlay">
      <div class="advpp-mvc-dialog" role="dialog" [attr.aria-label]="spec.title || spec.layout.desc">
        <header class="advpp-mvc-head">
          <strong>{{ spec.title || spec.layout.desc }}</strong>
          <span class="advpp-mvc-buttons">
            @for (b of userButtons(); track b.i) {
              <button type="button" class="po-button po-button-default" [title]="b.b.tooltip || b.b.title"
                      (click)="emit({action: 'button', index: b.i})">{{ b.b.title }}</button>
            }
          </span>
        </header>
        @if (spec.error) {
          <div class="advpp-mvc-error" role="alert">{{ spec.error }}</div>
        }
        <div class="advpp-mvc-body">
          <ng-container [ngTemplateOutlet]="nodes" [ngTemplateOutletContext]="{ $implicit: spec.layout.root }"></ng-container>
        </div>
        <footer class="advpp-mvc-foot">
          @if (!spec.readOnly && !spec.noOk) {
            <button type="button" class="po-button" (click)="emit({action: 'ok'})">{{ spec.okLabel || 'Confirmar' }}</button>
          }
          <button type="button" class="po-button po-button-default" (click)="emit({action: 'cancel'})">
            {{ spec.cancelLabel || (spec.readOnly ? 'Fechar' : 'Cancelar') }}</button>
        </footer>
      </div>
    </div>

    <ng-template #nodes let-list>
      <div class="advpp-mvc-list" [class.advpp-mvc-row]="isRow(list)">
        @for (n of list; track n.id) {
          <ng-container [ngTemplateOutlet]="node" [ngTemplateOutletContext]="{ $implicit: n, row: isRow(list) }"></ng-container>
        }
      </div>
    </ng-template>

    <ng-template #node let-n let-row="row">
      @switch (n.type) {
        @case ('box') {
          <section class="advpp-mvc-box" [style.flex-basis]="row ? sizeOf(n) : null" [style.width]="row ? sizeOf(n) : null">
            <ng-container [ngTemplateOutlet]="nodes" [ngTemplateOutletContext]="{ $implicit: n.children || [] }"></ng-container>
          </section>
        }
        @case ('folder') {
          <div class="advpp-mvc-folder">
            <div class="advpp-mvc-tabs" role="tablist">
              @for (s of n.sheets; track s.id; let i = $index) {
                <button type="button" role="tab" [class.advpp-mvc-tab-on]="tab(n) === i" [attr.aria-selected]="tab(n) === i"
                        (click)="selectTab(n, i)">{{ s.title }}</button>
              }
            </div>
            @if (n.sheets?.[tab(n)]; as s) {
              <ng-container [ngTemplateOutlet]="nodes" [ngTemplateOutletContext]="{ $implicit: s.children || [] }"></ng-container>
            }
          </div>
        }
        @case ('view') {
          <div class="advpp-mvc-view">
            @if (n.title) { <h4 class="advpp-mvc-title">{{ n.title }}</h4> }
            @if (n.kind === 'FIELD' && sub(n); as d) {
              <div class="advpp-mvc-form">
                @for (f of n.fields; track f.id) {
                  <label class="advpp-mvc-field" [class.advpp-mvc-field-err]="spec.errorField === f.id">
                    <span class="po-label">{{ f.title || f.id }}</span>
                    <ng-container [ngTemplateOutlet]="input" [ngTemplateOutletContext]="{ n: n, f: f, line: d.lines[0], ln: 1 }"></ng-container>
                  </label>
                }
              </div>
            }
            @if (n.kind === 'GRID' && sub(n); as d) {
              <div class="advpp-mvc-grid-wrap">
                <table class="advpp-mvc-grid">
                  <thead><tr>
                    <th></th>
                    @for (f of n.fields; track f.id) { <th>{{ f.title || f.id }}</th> }
                  </tr></thead>
                  <tbody>
                    @for (l of d.lines; track $index; let i = $index) {
                      <tr [class.advpp-mvc-deleted]="l.deleted" [class.advpp-mvc-current]="d.line === i + 1">
                        <td>
                          @if (!spec.readOnly && !n.flags?.noDelete) {
                            <button type="button" class="advpp-mvc-del" [title]="l.deleted ? 'Restaurar linha' : 'Apagar linha'"
                                    (click)="emit({action: l.deleted ? 'undeleteline' : 'deleteline', sub: n.sub, line: i + 1})">
                              {{ l.deleted ? '↺' : '✕' }}</button>
                          }
                        </td>
                        @for (f of n.fields; track f.id) {
                          <td><ng-container [ngTemplateOutlet]="input" [ngTemplateOutletContext]="{ n: n, f: f, line: l, ln: i + 1 }"></ng-container></td>
                        }
                      </tr>
                    }
                  </tbody>
                </table>
                @if (!spec.readOnly && !n.flags?.noInsert) {
                  <button type="button" class="po-button po-button-default advpp-mvc-add" (click)="emit({action: 'addline', sub: n.sub})">Incluir linha</button>
                }
              </div>
            }
            @if (n.kind === 'OTHER') { <div class="advpp-mvc-other"></div> }
          </div>
        }
      }
    </ng-template>

    <ng-template #input let-n="n" let-f="f" let-line="line" let-ln="ln">
      @if (f.combo?.length) {
        <select class="po-select" [disabled]="!edit(n, f, line)" [value]="show(f, line.values[f.id])"
                (change)="set(n, f, ln, $any($event.target).value)">
          @for (o of options(f); track o.value) { <option [value]="o.value" [selected]="o.value === show(f, line.values[f.id])">{{ o.label }}</option> }
        </select>
      } @else if (f.type === 'L') {
        <input type="checkbox" [disabled]="!edit(n, f, line)" [checked]="!!line.values[f.id]"
               (change)="set(n, f, ln, $any($event.target).checked ? 'T' : 'F')">
      } @else if (f.type === 'D') {
        <input class="po-input" type="date" [readonly]="!edit(n, f, line)" [value]="show(f, line.values[f.id])"
               (change)="set(n, f, ln, $any($event.target).value)">
      } @else {
        <input class="po-input" type="text" [attr.inputmode]="f.type === 'N' ? 'decimal' : null"
               [attr.maxlength]="f.type === 'C' && f.size > 0 ? f.size : null" [readonly]="!edit(n, f, line)"
               [value]="show(f, line.values[f.id])" (change)="set(n, f, ln, $any($event.target).value)">
      }
    </ng-template>
  `,
  styles: [`
    .advpp-mvc-overlay { position: fixed; inset: 0; background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center; z-index: 1000; }
    .advpp-mvc-dialog { background: var(--color-neutral-light-00, #fff); width: min(1100px, 96vw); max-height: 92vh; display: flex; flex-direction: column; border-radius: 6px; }
    .advpp-mvc-head, .advpp-mvc-foot { display: flex; gap: 8px; align-items: center; padding: 12px 16px; }
    .advpp-mvc-head { justify-content: space-between; border-bottom: 1px solid #ddd; }
    .advpp-mvc-foot { justify-content: flex-end; border-top: 1px solid #ddd; }
    .advpp-mvc-buttons { display: flex; gap: 6px; flex-wrap: wrap; }
    .advpp-mvc-body { overflow: auto; padding: 12px 16px; }
    .advpp-mvc-error { margin: 8px 16px 0; padding: 8px 12px; background: #fdecea; color: #8a1c13; border-radius: 4px; }
    .advpp-mvc-list { display: flex; flex-direction: column; gap: 12px; }
    .advpp-mvc-row { flex-direction: row; }
    .advpp-mvc-box { min-width: 0; }
    .advpp-mvc-form { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 8px 16px; }
    .advpp-mvc-field { display: flex; flex-direction: column; }
    .advpp-mvc-field-err input, .advpp-mvc-field-err select { outline: 2px solid #c62828; }
    .advpp-mvc-tabs { display: flex; gap: 4px; border-bottom: 1px solid #ccc; margin-bottom: 8px; }
    .advpp-mvc-tabs button { border: 0; background: none; padding: 6px 12px; cursor: pointer; }
    .advpp-mvc-tab-on { border-bottom: 2px solid currentColor !important; font-weight: 600; }
    .advpp-mvc-grid-wrap { overflow-x: auto; }
    .advpp-mvc-grid { border-collapse: collapse; width: 100%; }
    .advpp-mvc-grid th, .advpp-mvc-grid td { border: 1px solid #e0e0e0; padding: 2px 4px; text-align: left; }
    .advpp-mvc-grid input, .advpp-mvc-grid select { width: 100%; min-width: 80px; }
    .advpp-mvc-deleted td { text-decoration: line-through; opacity: .55; }
    .advpp-mvc-current { background: rgba(0,0,0,.03); }
    .advpp-mvc-del { border: 0; background: none; cursor: pointer; }
    .advpp-mvc-add { margin-top: 6px; }
    .advpp-mvc-title { margin: 0 0 6px; }
  `],
})
export class MvcViewComponent {
  @Input({ required: true }) spec!: MvcSpec;
  @Output() acao = new EventEmitter<MvcAction>();
  private tabs: Record<string, number> = {};

  protected emit(a: MvcAction) { this.acao.emit(a); }
  protected sub(n: MvcNode): MvcSub | undefined { return n.sub ? this.spec.data[n.sub] : undefined; }
  protected show(f: MvcField, v: any) { return displayValue(f, v); }
  protected options(f: MvcField) { return comboOptions(f.combo); }
  protected edit(n: MvcNode, f: MvcField, l: MvcLine) { return canEdit(this.spec, n, f, l); }
  protected isRow(list: MvcNode[]) { return isRowOfColumns(list); }
  protected sizeOf(n: MvcNode) { return n.size ? (n.pixel ? n.size + 'px' : n.size + '%') : null; }
  protected tab(n: MvcNode) { return this.tabs[n.id] ?? n.active ?? 0; }
  protected selectTab(n: MvcNode, i: number) {
    this.tabs[n.id] = i;
    this.emit({ action: 'folder', folder: n.id, sheet: i + 1 });
  }
  protected userButtons() {
    return (this.spec.layout.buttons ?? []).map((b, i) => ({ b, i }))
      .filter(x => !x.b.ops?.length || x.b.ops.includes(this.spec.operation));
  }
  protected set(n: MvcNode, f: MvcField, line: number, value: string) {
    this.emit({ action: 'set', sub: n.sub, line, field: f.id, value });
  }
}
