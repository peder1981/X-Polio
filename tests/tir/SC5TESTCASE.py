# X-Polio — compilador AdvPL/TLPP e toolchain
# Copyright (C) 2026 Peder Munksgaard
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU Affero General Public License as published
# by the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
# GNU Affero General Public License for more details.
#
# You should have received a copy of the GNU Affero General Public License
# along with this program.  If not, see <https://www.gnu.org/licenses/>.

"""
TIR E2E Tests for SC5 (Notas Fiscais)
Module: MATA
Tables: SC5
"""
from tir import Webapp
import unittest

class SC5(unittest.TestCase):
    """
    TIR E2E Tests for SC5 - Notas Fiscais
    Module: MATA
    Tables: SC5
    """

    @classmethod
    def setUpClass(inst):
        inst.oHelper = Webapp()
        inst.oHelper.Setup('MATA', '20260929', 'T1', '01')
        inst.oHelper.Program('SC5')

    def test_SC5_CT001(self):
        """CT001 — Visualizar NF existente"""
        self.oHelper.SearchBrowse('0101', key='Filial+numero')
        self.oHelper.SetButton('Visualizar')
        self.oHelper.CheckResult('C5_NUM', '01')
        self.oHelper.SetButton('Fechar')
        self.oHelper.AssertTrue()

    def test_SC5_CT002(self):
        """CT002 — Impression relatorio"""
        self.oHelper.SetButton('Imprimir')
        self.oHelper.SetButton('OK')
        self.oHelper.WaitProcessing('Processando')
        self.oHelper.AssertTrue()

    @classmethod
    def tearDownClass(inst):
        inst.oHelper.TearDown()

if __name__ == '__main__':
    unittest.main()
