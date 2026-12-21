// Testes das regras de tela do FWExecView (sem Angular):
//   node --test src/app/mvc-view-util.spec.ts
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { canEdit, comboOptions, displayValue, isRowOfColumns, MvcReplyQueue, type MvcField, type MvcNode, type MvcSpec } from './mvc-view-util.ts';

const spec = (over: Partial<MvcSpec> = {}): MvcSpec => ({
  title: 't', operation: 4, readOnly: false, layout: { desc: '', root: [] }, data: {}, error: '', ...over,
});
const fld = (over: Partial<MvcField> = {}): MvcField => ({ id: 'A', type: 'C', size: 6, dec: 0, ...over });
const grid: MvcNode = { type: 'view', id: 'V', kind: 'GRID', sub: 'S', flags: { noUpdate: true } };
const form: MvcNode = { type: 'view', id: 'F', kind: 'FIELD', sub: 'M', flags: {} };

test('comboOptions aceita lista e texto com ;', () => {
  assert.deepEqual(comboOptions(['1=Sim', '2=Não']), [{ value: '1', label: 'Sim' }, { value: '2', label: 'Não' }]);
  assert.deepEqual(comboOptions('A=Ativo;;I=Inativo'), [{ value: 'A', label: 'Ativo' }, { value: 'I', label: 'Inativo' }]);
  assert.deepEqual(comboOptions(['X']), [{ value: 'X', label: 'X' }]);
  assert.deepEqual(comboOptions(undefined), []);
});

test('canEdit respeita visualização, CANCHANGE, linha apagada, onlyView e noUpdate', () => {
  const l = { values: {} };
  assert.equal(canEdit(spec(), form, fld(), l), true);
  assert.equal(canEdit(spec({ readOnly: true }), form, fld(), l), false);
  assert.equal(canEdit(spec(), form, fld({ canChange: false }), l), false);
  assert.equal(canEdit(spec(), form, fld(), { values: {}, deleted: true }), false);
  assert.equal(canEdit(spec(), { ...form, flags: { onlyView: true } }, fld(), l), false);
  assert.equal(canEdit(spec(), grid, fld(), l), false);
  assert.equal(canEdit(spec(), grid, fld(), { values: {}, inserted: true }), true);
});

test('displayValue formata número com vírgula decimal e lógico', () => {
  assert.equal(displayValue(fld({ type: 'N', dec: 2 }), 7.5), '7,50');
  assert.equal(displayValue(fld({ type: 'N' }), 12), '12');
  assert.equal(displayValue(fld({ type: 'L' }), true), 'T');
  assert.equal(displayValue(fld(), null), '');
  assert.equal(displayValue(fld({ type: 'D' }), '2026-12-20'), '2026-12-20');
});

test('isRowOfColumns: só boxes verticais ficam lado a lado', () => {
  const v = (id: string): MvcNode => ({ type: 'box', id, vertical: true });
  assert.equal(isRowOfColumns([v('a'), v('b')]), true);
  assert.equal(isRowOfColumns([v('a'), { type: 'box', id: 'h' }]), false);
  assert.equal(isRowOfColumns([]), false);
});

// I8: ação feita antes da VM responder a anterior (OK logo depois de
// editar) não se perde — espera o próximo spec e vai para ele.
test('MvcReplyQueue segura a ação até o próximo spec', () => {
  const sent: Array<[number, string]> = [];
  const q = new MvcReplyQueue((id, a) => sent.push([id, a.action]));
  q.spec(1);
  q.act({ action: 'set', sub: 'M', line: 1, field: 'A', value: 'x' });
  q.act({ action: 'ok' });
  assert.deepEqual(sent, [[1, 'set']]);
  q.spec(2);
  assert.deepEqual(sent, [[1, 'set'], [2, 'ok']]);
  q.spec(3); // nada pendente
  q.act({ action: 'cancel' });
  assert.deepEqual(sent, [[1, 'set'], [2, 'ok'], [3, 'cancel']]);
});
