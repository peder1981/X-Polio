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

import { Component, OnInit, inject, signal } from '@angular/core';
import { PoButtonModule, PoTableColumn, PoTableModule } from '@po-ui/ng-components';
import { ProAppConfigService, ProJsToAdvplService } from '@totvs/protheus-lib-core';

@Component({
  selector: 'app-root',
  imports: [PoTableModule, PoButtonModule],
  template: `
    <div class="po-wrapper">
      <h1>Fixture App — Armazéns</h1>
      @if (apiUrl()) {
        <po-table
          [p-service-api]="apiUrl()"
          [p-columns]="columns"
          p-container="light"
          [p-hide-select-all]="true"
        ></po-table>
      }
      <div class="po-row">
        <po-button p-label="Pingar AdvPL" (p-click)="ping()"></po-button>
        <po-button p-label="Fechar" (p-click)="fechar()"></po-button>
      </div>
      @if (pong()) {
        <p id="pong">{{ pong() }}</p>
      }
    </div>
  `
})
export class App implements OnInit {
  private readonly advpl = inject(ProJsToAdvplService);
  private readonly appConfig = inject(ProAppConfigService);

  readonly apiUrl = signal('');
  readonly pong = signal('');
  readonly columns: PoTableColumn[] = [
    { property: 'codigo', label: 'Código', width: '100px' },
    { property: 'descri', label: 'Descrição' },
    { property: 'estoque', label: 'Estoque', width: '100px', type: 'number' }
  ];

  async ngOnInit(): Promise<void> {
    await this.appConfig.loadAppConfig();
    const base = this.appConfig.proAppConfig?.api_baseUrl ?? '';
    this.apiUrl.set(base + '/api/est/v1/armazens');
  }

  ping(): void {
    this.advpl
      .buildObservable<{ protheusResponse?: string }>(
        (res: { protheusResponse?: string }) => this.pong.set(res.protheusResponse ?? ''),
        { sendInfo: { type: 'ping' }, autoDestruct: true }
      )
      .subscribe();
  }

  fechar(): void {
    this.appConfig.callAppClose(false);
  }
}
