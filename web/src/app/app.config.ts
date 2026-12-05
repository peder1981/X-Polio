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

import { ApplicationConfig, provideBrowserGlobalErrorListeners, provideZoneChangeDetection } from '@angular/core';
import { provideAnimations } from '@angular/platform-browser/animations';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { advppAntesInterceptor } from './dyn-hooks';
import { provideRouter } from '@angular/router';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    // PO-UI ainda depende do Zone.js para disparar a change detection
    provideZoneChangeDetection(),
    provideAnimations(),
    // O interceptador responde aos hooks "before" dos templates PO-UI
    // com o round-trip ao AdvPL (dyn-hooks.ts).
    provideHttpClient(withInterceptors([advppAntesInterceptor])),
    // po-navbar, po-slide e po-link com URL interna usam routerLink, que
    // exige o Router (sem ele: NG0201 e a página inteira não renderiza).
    // A SPA não tem rotas próprias: um coringa vazio aceita / e /app/<nome>.
    provideRouter([{ path: '**', children: [] }]),
  ]
};
