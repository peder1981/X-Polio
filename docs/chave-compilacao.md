# Chave de compilação no X-Polio

Este documento descreve como o X-Polio trata arquivos `.aut` legados e como
emite um token JWT interno para automação do próprio tooling.

O escopo é deliberadamente limitado: o X-Polio **não reproduz, não renova e
não substitui** mecanismos externos de autorização de compilação. O formato
descrito aqui é uma credencial operacional do próprio X-Polio.

---

## 1. Arquivo `.aut` legado

O `.aut` é um arquivo INI com a seção `[AUTHORIZATION]`:

```ini
[AUTHORIZATION]
ID=XXXX-XXXX
GENERATION=dd/mm/aaaa
VALIDATION=dd/mm/aaaa
PERMISSION=1
KEY=<credencial>
```

Campos reconhecidos:

| Campo | Significado |
|---|---|
| `ID` | Identificador da autorização |
| `GENERATION` | Data de geração, em `dd/mm/aaaa` |
| `VALIDATION` | Data de expiração, em `dd/mm/aaaa` |
| `PERMISSION` | `1` permite sobrescrever fontes padrão; `0` não permite |
| `KEY` | Credencial associada à autorização |

A `KEY` deve ser tratada como segredo operacional: ela não deve ser
versionada, impressa em logs ou copiada para artefatos derivados.

---

## 2. Validação com `advplc rpo auth`

O comando **`advplc rpo auth <arquivo.aut>`** lê e valida o arquivo:

- confere a presença dos campos obrigatórios;
- valida as datas `GENERATION` e `VALIDATION`;
- verifica se a autorização está dentro da validade;
- interpreta `PERMISSION`;
- mascara a `KEY` por padrão;
- retorna código de saída diferente de zero se o arquivo estiver expirado ou
  malformado, permitindo uso em scripts.

Com `--settings`, o comando emite o bloco `X-Polio.*` correspondente para uso
em configurações de tooling legadas, com datas convertidas para `aaaammdd`.
Nesse modo a `KEY` pode aparecer completa; por isso o comando emite aviso no
stderr.

Exemplo:

```bash
advplc rpo auth autorizacao.aut
advplc rpo auth autorizacao.aut --settings
```

---

## 3. Token interno com `advplc rpo token`

O comando **`advplc rpo token`** emite e verifica um JWT HS256 interno,
assinado com segredo do operador e derivado apenas dos metadados do `.aut`.

```bash
export ADVPP_TOKEN_SECRET='troque-por-um-segredo-longo'
advplc rpo token mint autorizacao.aut --ttl 1h --out token.jwt
advplc rpo token verify --file token.jwt
```

Características:

- algoritmo HS256;
- claims padrão `iss`, `sub`, `aud`, `iat`, `nbf`, `exp` e `jti`;
- issuer padrão `xpolio-advpp`;
- audience padrão `xpolio-tooling`;
- TX-Polio padrão de uma hora;
- segredo preferencialmente por `ADVPP_TOKEN_SECRET` ou `--secret-env`;
- arquivo criado por `--out` com permissão `0600`;
- bloco customizado `xpolio` com ID, datas normalizadas, permissão e
  fingerprint SHA-256 da `KEY`.

A `KEY` original **nunca** entra no payload do JWT. JWT é assinatura e
codificação, não criptografia; qualquer pessoa com o token consegue ler seus
claims. Por isso apenas o fingerprint da credencial é transportado.

`verify` valida assinatura, formato, `nbf`, `exp`, issuer e audience. Isso o
torna útil para governar automação do próprio X-Polio: geração de artefatos,
scripts operacionais, integrações internas e validação de procedência.

---

## 4. Limite explícito

O token emitido pelo X-Polio é **interno**. Ele não é interoperável com
formatos externos de autorização de compilação e não deve ser apresentado a
servidores de aplicação de terceiros como credencial válida.

Do mesmo modo, `advplc rpo auth` é informativo: ele lê campos textuais do
`.aut`, mas não verifica criptograficamente a autenticidade da `KEY` nem
executa um algoritmo externo de validação.

Essa separação é intencional: o X-Polio fornece tooling próprio, auditável e
seguro, sem simular credenciais de terceiros.
