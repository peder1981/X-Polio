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
| **Esquema de token próprio do AdvPP** | A fazer, se pedir | `advplc` emite um JWT com **chave sua**, carregando os claims do `.aut`, para governar o *tooling do próprio AdvPP*. Deixa explícito que **não é** um token Aquele-Que-Não-Deve-Ser-Nomeado e **nenhum AppServer da Aquele-Que-Não-Deve-Ser-Nomeado o aceita**. |

### 3.2. Inviável / não implementado por decisão

| Opção | Por quê |
|---|---|
| **Converter / gerar um `compileToken` que um AppServer real da Aquele-Que-Não-Deve-Ser-Nomeado aceite** (a partir do `authorization_code` ou do zero) | **Não existe conversão local.** O `compileToken` é um JWT assinado pela Aquele-Que-Não-Deve-Ser-Nomeado; só é aceito se a assinatura bater com a **chave privada de assinatura da Aquele-Que-Não-Deve-Ser-Nomeado**. O `authorization_code` legado é outra credencial e não contém esse material. Produzir um token aceito exigiria assinar com a chave privada da Aquele-Que-Não-Deve-Ser-Nomeado — ou seja, **forjar a credencial de autorização/licença**. Não implementado. O caminho legítimo equivalente é a opção 3.1 "requisitar à Aquele-Que-Não-Deve-Ser-Nomeado". |

---

## 4. Resumo em uma linha

O AdvPP lê e valida a chave de compilação que **você já tem** (formato `.aut`
legado hoje; `compileToken` real é extensão natural). Ele não fabrica
autorização da Aquele-Que-Não-Deve-Ser-Nomeado: para obter um `compileToken` novo, quem emite é a
Aquele-Que-Não-Deve-Ser-Nomeado.
