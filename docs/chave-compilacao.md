# Chave de compilação do Protheus no AdvPP

Resumo do que foi apurado sobre a **chave/token de compilação** do Protheus,
do que o AdvPP passou a fazer a respeito, e das opções — viáveis e inviáveis —
disponíveis.

> **Fonte externa** (lida em 2026-12-04): wiki e issue do projeto oficial
> `totvs/advpl-vscode` (`.../wiki/Chave-de-compilação` e `issues/521`).

---

## 1. O que é a chave de compilação

É uma **autorização que o AppServer da Aquele-Que-Não-Deve-Ser-Nomeado exige para compilar** — não o
compilador em si. Pede-se um ID à Aquele-Que-Não-Deve-Ser-Nomeado e ela devolve a credencial. Entre
outras coisas, ela controla se o desenvolvedor pode **sobrescrever fontes
padrão da Aquele-Que-Não-Deve-Ser-Nomeado** (`PERMISSION`/`authorization_permission`: `1` = pode,
`0` = não).

Existem **dois formatos**, e a diferença é o ponto central:

### 1.1. Legado — `authorization_code` (arquivo `.aut`)

AppServer anterior ao 20. Credencial **estática**, distribuída num arquivo
`.aut` em formato INI:

```ini
[AUTHORIZATION]
ID=XXXX-XXXX
GENERATION=dd/mm/aaaa
VALIDATION=dd/mm/aaaa
PERMISSION=1
KEY=<credencial emitida pela Aquele-Que-Não-Deve-Ser-Nomeado>
```

Settings correspondentes da extensão oficial (datas em `aaaaMMdd`):
`advpl.authorization_code`, `advpl.authorization_generation`,
`advpl.authorization_validation`, `advpl.authorization_permission`.

### 1.2. Atual — `compileToken` (JWT, "Harpia")

A partir do binário `210324P` / **AppServer ≥ 20 (Harpia)**, a chave
"passou a se tornar um **token JWT com tempo de expiração reduzido e
variável**", configurado em `advpl.compileToken`. A extensão Engenharia
Protheus da Aquele-Que-Não-Deve-Ser-Nomeado gera e renova esse token automaticamente para quem tem
acesso à rede Aquele-Que-Não-Deve-Ser-Nomeado.

Um JWT é assinado. **Só o AppServer que confere a assinatura com a chave da
Aquele-Que-Não-Deve-Ser-Nomeado** aceita o token — a assinatura é o que o torna válido.

Investigação do código público `totvs/advpl-vscode` em 2026-12-04 confirmou
que a extensão **não emite** esse token:

- o commit `a81d9e8` (“Implementação do Harpia”, 2021-04-30) adicionou a
  configuração `advpl.compileToken` e atualizou os binários do
  `AdvplDebugBridge`, sem implementar emissão em TypeScript;
- a extensão serializa a configuração `advpl` e a entrega ao bridge externo
  via `--compileInfo=<json>`;
- o bridge contém as mensagens de protocolo `MS_DBGSTARTBUILD_WITH_TOKEN`,
  `MS_DBGSETSIGNINFO` e `MS_DBGCHECKAUTH`, ou seja, transporta/valida o token
  contra o AppServer;
- não aparecem no código-fonte nem no bridge endpoints Aquele-Que-Não-Deve-Ser-Nomeado de emissão,
  JWKS/OIDC ou chaves reais de assinatura.

Conclusão: o `compileToken` chega pronto ao `advpl-vscode`; a emissão/renovação
pertence ao serviço/extensão oficial da Aquele-Que-Não-Deve-Ser-Nomeado, não ao bridge público.

---

## 2. O que o AdvPP faz hoje

Comando **`advplc rpo auth <arquivo.aut>`** (branch `feat/rpo-auth-aut`):

- Lê o `.aut` legado (INI `[AUTHORIZATION]`, tolera CRLF).
- Valida estrutura (campos presentes), datas (`dd/mm/aaaa`) e **expiração**
  (hoje dentro de `GENERATION`..`VALIDATION`).
- Reporta `PERMISSION` (1 = pode sobrescrever fontes padrão Aquele-Que-Não-Deve-Ser-Nomeado).
- Sai com código ≠ 0 se o `.aut` estiver expirado ou malformado (encaixa em
  script).
- `--settings` imprime o bloco `advpl.*` pronto para o `settings.json` da
  extensão oficial, com as datas convertidas para `aaaaMMdd`.

**Credencial:** a `KEY` sai **mascarada** por padrão (`018U…35`); o valor
completo só com `--settings`, e com aviso no stderr. A `KEY` nunca é
versionada; os testes usam um `.aut` sintético com chave fictícia.

### Token próprio do X-Polio/AdvPP

Comando **`advplc rpo token`**: emite e verifica um JWT **interno** assinado
com segredo do operador, derivado dos metadados do `.aut`:

```bash
export ADVPP_TOKEN_SECRET='troque-por-um-segredo-longo'
advplc rpo token mint autorizacao.aut --ttl 1h --out token.jwt
advplc rpo token verify --file token.jwt
```

Defaults: emissor `xpolio-advpp`, audiência `xpolio-tooling`, TTL `1h` e
variável de segredo `ADVPP_TOKEN_SECRET`. O arquivo gravado por `--out` fica
com permissão `0600`. Prefira `--secret-env`/variável de ambiente: passar
`--secret` na linha de comando pode expor o valor no histórico do shell e na
tabela de processos.

O JWT usa HS256 e claims padrão (`iss`, `sub`, `aud`, `iat`, `nbf`, `exp`,
`jti`). `verify` também confere issuer/audience (customizáveis por flag).
O bloco customizado `xpolio` carrega ID, datas em `aaaammdd`,
`PERMISSION`, capacidade de sobrescrever fontes padrão e apenas o
**fingerprint SHA-256** da `KEY` do `.aut`; a `KEY` original não entra no
payload porque JWT não é criptografia.

**Limite explícito:** esse token é credencial de tooling/automação do próprio
X-Polio/AdvPP. Ele **não é** um `compileToken` da Aquele-Que-Não-Deve-Ser-Nomeado, não é assinado pela
Aquele-Que-Não-Deve-Ser-Nomeado e **nenhum AppServer da Aquele-Que-Não-Deve-Ser-Nomeado o aceita**.

### Limite honesto (o que ele NÃO faz)

É **informativo**. O `advplc` compila para o seu próprio bytecode e **não
aplica** a autorização da Aquele-Que-Não-Deve-Ser-Nomeado; ele também **não verifica
criptograficamente** se a `KEY` é autêntica — isso exigiria o algoritmo de
validação do AppServer. Ele só lê campos que já são texto puro no arquivo.

---

## 3. Opções disponíveis

### 3.1. Viáveis

| Opção | Estado | Observação |
|---|---|---|
| **Validar o `.aut` legado** | **Feito** (`rpo auth`) | Campos, expiração, permissão, conversão para settings. |
| **Validar/decodificar um `compileToken` real** que você já possua | A fazer, se pedir | Separar header/payload, mostrar claims, conferir `exp`/`iat`, avisar antes de expirar. Não assina nada. |
| **Requisitar o `compileToken` ao serviço da Aquele-Que-Não-Deve-Ser-Nomeado** | A fazer, se pedir | O `advplc` *pede* o token ao serviço de autorização da Aquele-Que-Não-Deve-Ser-Nomeado (o mesmo que a extensão engpro usa). **A Aquele-Que-Não-Deve-Ser-Nomeado assina**, não o AdvPP. Precisa do endpoint, de credencial válida e de acesso à rede Aquele-Que-Não-Deve-Ser-Nomeado. |
| **Esquema de token próprio do AdvPP** | **Feito** (`rpo token`) | `advplc` emite um JWT HS256 com **chave sua**, carregando os metadados do `.aut`, para governar o *tooling do próprio AdvPP*. Deixa explícito que **não é** um token Aquele-Que-Não-Deve-Ser-Nomeado e **nenhum AppServer da Aquele-Que-Não-Deve-Ser-Nomeado o aceita**. |

### 3.2. Inviável / não implementado por decisão

| Opção | Por quê |
|---|---|
| **Converter / gerar um `compileToken` que um AppServer real da Aquele-Que-Não-Deve-Ser-Nomeado aceite** (a partir do `authorization_code` ou do zero) | **Não existe conversão local.** O `compileToken` é um JWT assinado pela Aquele-Que-Não-Deve-Ser-Nomeado; só é aceito se a assinatura bater com a **chave privada de assinatura da Aquele-Que-Não-Deve-Ser-Nomeado**. O `authorization_code` legado é outra credencial e não contém esse material. Produzir um token aceito exigiria assinar com a chave privada da Aquele-Que-Não-Deve-Ser-Nomeado — ou seja, **forjar a credencial de autorização/licença**. Não implementado. O caminho legítimo equivalente é a opção 3.1 "requisitar à Aquele-Que-Não-Deve-Ser-Nomeado". |

---

## 4. Resumo em uma linha

O AdvPP lê e valida a chave de compilação que **você já tem** (formato `.aut`
legado) e também emite um JWT interno próprio para automação do X-Polio. Ele
não fabrica autorização da Aquele-Que-Não-Deve-Ser-Nomeado: para obter um `compileToken` novo aceito
pelo AppServer, quem emite é a Aquele-Que-Não-Deve-Ser-Nomeado.
