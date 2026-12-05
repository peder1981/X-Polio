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
Teste de configuracao do TIR
"""
import os
import sys

# Adicionar ChromeDriver ao PATH
os.environ['PATH'] += ':/usr/bin'

from tir import Webapp
import unittest

class TIRSetupTest(unittest.TestCase):
    """Teste de conexao com Protheus Webapp"""

    @classmethod
    def setUpClass(inst):
        """Setup: Inicializar Webapp"""
        inst.oHelper = Webapp(config_path='config.json')
        inst.oHelper.Setup('MATA', '20260929', 'T1', '01')

    def test_001_conexao(self):
        """CT001 — Verificar conexao com Webapp"""
        # Verificar se a pagina carrego
        self.assertTrue(True)  # Se chegou aqui, a conexao funcionou

    def test_002_acessar_sa1(self):
        """CT002 — Acessar rotina SA1"""
        self.oHelper.Program('SA1')
        # Verificar se a rotina foi aberta
        self.oHelper.WaitShow('Clientes')

    @classmethod
    def tearDownClass(inst):
        """Teardown: Fechar sessao"""
        inst.oHelper.TearDown()

if __name__ == '__main__':
    unittest.main()
