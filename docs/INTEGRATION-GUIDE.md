# Guia de integração com a API do KUAA

Para quem vai integrar outro sistema (o cadastro de usuários do alpr.sh, a Peráta e os demais) usando os SDKs oficiais, na versão **0.3.0**. Tudo aqui sai do contrato real da API (`openapi.json`, gerado a partir do app `kuaa.io` final e servido em `/documentacao/openapi.json`) e dos testes dos SDKs. O que o contrato não diz, este guia não inventa: quando algo não foi observado, está escrito.

Estado em 16/11/2026: **nada foi publicado em registro** (npm, PyPI, crates.io…), e nenhuma tag `v0.3.0` existe. Por isso a instalação, por enquanto, é a partir do repositório.

## 1. Escolha o caminho

| Você quer | Use | Seção |
|---|---|---|
| Saber, no cadastro, se um CPF ou CNPJ está regular, sem abrir um caso | Consulta (`lookups`) | 5 e 9 |
| Verificar a identidade de alguém com documento e selfie (KYC), ou uma empresa (KYB) | Caso (`cases`) | 4 |
| Ser avisado quando um caso muda ou é decidido | Webhook | 6 |

Quem decide é sempre o KUAA, nunca um motor ou um fornecedor: a API devolve evidência, a decisão do caso e, na consulta, uma conclusão (`regular`, `irregular`, `inconclusive`) sob uma regra versionada. O SDK nunca transforma uma resposta numa aprovação própria.

## 2. Instalar (a partir do repositório)

O repositório é `github.com/kuaa-io/sdk`. Cada pasta é um pacote. Os comandos abaixo valem depois que a branch com a versão 0.3.0 estiver enviada ao GitHub; antes disso, use um clone local do repositório no lugar da URL. Os nomes dos pacotes nos registros ainda dependem de decisão do Paulo (veja a seção 11), então **não use** `npm install @kuaa-io/sdk`, `pip install kuaa-io-sdk` e afins por enquanto: não existem.

| Linguagem | Instalação a partir do repositório |
|---|---|
| Go | `go get github.com/kuaa-io/sdk/go@<branch-ou-commit>` (módulo `github.com/kuaa-io/sdk/go`, pacote `kuaa`) |
| TypeScript | `git clone` do repositório, depois `cd typescript && npm install && npm run build && npm pack`, e `npm install ../caminho/kuaa-io-sdk-0.3.0.tgz` no seu projeto (o npm não instala uma subpasta de um repositório git) |
| Python | `pip install "git+https://github.com/kuaa-io/sdk.git#subdirectory=python"` (import `kuaa`) |
| PHP | num clone: `composer config repositories.kuaa path /caminho/sdk/php` e `composer require kuaa-io/sdk:@dev` |
| Ruby | no `Gemfile`: `gem "kuaa-io-sdk", git: "https://github.com/kuaa-io/sdk.git", glob: "ruby/*.gemspec"` |
| Java | num clone: `cd java && mvn install`, e a dependência `io.kuaa:sdk:0.3.0` |
| C# | `ProjectReference` para `csharp/src/KuaaIo.Sdk/KuaaIo.Sdk.csproj` do clone |
| Elixir | `{:kuaa_io_sdk, github: "kuaa-io/sdk", sparse: "elixir"}` no `mix.exs` |
| Dart | no `pubspec.yaml`: `kuaa_io_sdk: {git: {url: https://github.com/kuaa-io/sdk.git, path: dart}}` |
| Rust | `kuaa-io-sdk = { git = "https://github.com/kuaa-io/sdk" }` (o cargo acha o crate pelo nome na subpasta `rust/`) |
| Swift | SwiftPM: `.package(url: "https://github.com/kuaa-io/sdk.git", branch: "<branch>")`, produto `KuaaSDK`, `import Kuaa` |

O que foi conferido nesta rodada: os pacotes compilam e passam nos testes dentro do repositório (`docs/PUBLISH-READINESS.md`, seção "Resumo"). Os comandos de instalação por URL acima **não foram exercitados** (a branch ainda não está no GitHub); confira o primeiro no seu projeto antes de depender dele.

O alpr.sh é um projeto Arandu (Go): use o SDK de Go, ou chame a API direto com `net/http` seguindo o contrato.

## 3. Autenticar

1. A chave de API é criada no backoffice da organização, em Chaves de API. O segredo aparece uma única vez. Ela age só na organização para a qual foi emitida e só com os escopos marcados nela.
2. Formato: `kuaa_<prefixo>_<segredo>` em produção e `kuaa_test_<prefixo>_<segredo>` no ambiente de testes (sandbox). Uma chave de teste só funciona no sandbox, e uma chave de produção só em produção; a trocada responde 401. (O texto do esquema de segurança do contrato fala em `kuaa_live_`; o código do app e a documentação do sandbox usam o formato acima, e o conserto do texto está pendente no app.)
3. Guarde a chave só no ambiente do seu backend (variável de ambiente ou o cofre de segredos do deploy). Nunca no navegador, no aplicativo móvel, no repositório, em log ou em chat.
4. Escopos que este guia usa: `lookup.create` e `lookup.view` (consultas), `case.create`, `case.view`, `case.update`, `case.list` (casos), `capture_session.issue` (links de captura), `decision.view` e `dossier.view` (resultado), `webhook.manage` (endpoints de webhook). Cada operação do contrato lista os que pede; faltando um, a resposta é 403 `forbidden`.
5. O endereço é `https://kuaa.io` (o campo `servers` do contrato). Os SDKs já o trazem como padrão; só mude para apontar um servidor local.

```go
client := kuaa.New(os.Getenv("KUAA_API_KEY"))
```

```ts
const kuaa = new Kuaa({ apiKey: process.env.KUAA_API_KEY! });
```

```python
kuaa = Kuaa(os.environ["KUAA_API_KEY"])
```

O ambiente da última resposta vem em `Kuaa-Environment` e `Kuaa-Livemode` (o SDK os expõe em `LastResponse`, `lastResponse`, `last_response` e equivalentes). Em produção a resposta traz `live` e `true`.

## 4. Criar um caso (KYC ou KYB)

O fluxo, como o contrato descreve:

1. `POST /v1/cases` abre o caso com as partes conhecidas. `external_reference` é o seu identificador; repetir a mesma referência com o mesmo `kind` devolve o caso guardado (200, `meta.created: false`), e com outro `kind` é 409. `kind` é `KYC` (pessoa), `KYB` (empresa e seu grafo societário) ou `AGE` (só uma idade mínima).
2. Para cada parte: `kind` `PERSON` com `cpf` (texto), `full_name` e `birth_date` (`AAAA-MM-DD`), ou `BUSINESS` com `cnpj` (texto, pode ter letras) e `razao_social`. No máximo uma parte é `primary`. Mais partes entram por `POST /v1/cases/{id}/parties`.
3. A captura do documento e da selfie, quando o workflow pede: ou um **link de captura hospedado** (`POST /v1/cases/{id}/capture-sessions` devolve o token e a URL uma única vez; a pessoa abre a página, que o KUAA hospeda), ou o envio direto das imagens (`POST /v1/cases/{id}/media`, `multipart/form-data`, JPEG ou PNG com no mínimo 64 pixels de lado).
4. `POST /v1/cases/{id}/start` fixa o caso na última versão do workflow e da política e inicia a execução. As verificações rodam em segundo plano; começar duas vezes devolve a execução já iniciada (200, `meta.started: false`).
5. O resultado: o webhook `decision.recorded` avisa; `GET /v1/cases/{id}/decision` devolve a decisão (`approved`, `rejected`, `manual_review` ou `request_information`, com os códigos de motivo e a política que a produziu), e `GET /v1/cases/{id}/dossier` o dossiê. O CPF e o CNPJ vêm mascarados no dossiê, a menos que a chave tenha `party.pii.view`. `decision` é nulo enquanto o caso não foi decidido.

O `status` do caso é `open`, `processing`, `awaiting_input`, `in_review`, `approved`, `rejected`, `cancelled` ou `expired`; `status_market` o diz no vocabulário do mercado (`PROCESSING`, `PENDING_OCR`, `PENDING`, `APPROVED`, `REPROVED`, `BLOCKED`, `CANCELLED`, `EXPIRED`).

Documentos: o `status` de um documento é `received`, `processed`, `refused`, `superseded` ou `erased` (arquivo apagado a pedido do titular; `in_force` é falso).

```go
c, err := client.Cases.Create(ctx, kuaa.CaseRequest{
	ExternalReference: "pedido-0001",
	Kind:              "KYC",
	Parties:           []kuaa.CaseRequestParty{{Kind: "PERSON", Primary: kuaa.Ptr(true), Cpf: kuaa.Ptr("123.456.789-09")}},
}, kuaa.WithIdempotencyKey("pedido-0001"))
run, err := client.Cases.Start(ctx, c.ID, kuaa.WithIdempotencyKey("pedido-0001-start"))
decision, err := client.Cases.Decision(ctx, c.ID)
```

Listar os casos é paginado por cursor (seção 8). Os métodos de cada linguagem estão na tabela "Recursos" do README da pasta dela.

## 5. Consultar um CPF ou um CNPJ

`POST /v1/lookups/person` (CPF), `POST /v1/lookups/business` (CNPJ) e `GET /v1/lookups/{id}` (ler de novo uma consulta já feita, sem consultar outra vez). Escopos: `lookup.create` e `lookup.view`.

- **Pedido de pessoa**: `{"cpf": "000.000.001-91", "purpose": "onboarding"}`; `include: ["aml"]` pede também o AML Vínculos (PEP e óbito com data). **Pedido de empresa**: `{"cnpj": "SA.NDB.OX0/0001-25", "purpose": "onboarding"}`; `product: "plus"` pede o Cadastro PJ Plus (o padrão é `basic`).
- **CPF e CNPJ são texto**, com ou sem pontuação, nunca número (um CPF começado por zero perde o zero; um CNPJ novo tem letras). O dígito verificador é conferido antes de qualquer consulta: documento inválido é 422 e não custa nada.
- **`purpose`** é obrigatório e fechado: `onboarding`, `fraud_prevention`, `legal_obligation`, `credit_protection` ou `contract_execution`. Fica gravado com a base legal (LGPD, art. 6º, I; `legal_basis` na resposta). Para o cadastro, `onboarding`.
- **A resposta** (`data`) abre com `summary`: numa pessoa `name`, `birth_date`, `adult` (18 anos ou mais na data, no horário de Brasília; `null` se a data não veio), `alive` (`false` com óbito, `null` se não deu para ler), `sanctioned` e `valid`; numa empresa `name` (razão social), `opened_at`, `active`, `sanctioned` e `valid`. `valid` só é verdadeiro quando `status` é `regular`. `summary` pode vir nulo (numa consulta além do limite diário lida de novo). Vêm também `status`, `reasons`, `rule_version`, `person` ou `company`, `provenance` (de onde veio cada campo e quando), `screening`, `sources`, `cost` e `created_at`. Endereço, telefone, e-mail e parentes nunca são guardados nem devolvidos.
- **`status`**: `regular`, `irregular`, `inconclusive` e `failed` (só numa leitura `GET` de uma consulta cujo processamento não terminou).

### O que 1 crédito compra

Uma consulta respondida custa **1 crédito** KUAA (`cost.credits`); `include: ["aml"]` soma mais 1. Não cobram:

- a repetição do mesmo documento no mesmo dia (horário de Brasília), respondida da primeira consulta;
- o documento inválido (422);
- a consulta que o bureau não respondeu (`provider_unavailable`, `no_token`, `budget_exceeded`, `product_disabled`, `bureau_not_enabled`);
- a consulta acima do limite diário (`daily_limit_reached`) e o 429;
- o sandbox, que nunca é cobrado.

Com cobrança pré-paga, uma organização sem créditos para o que ainda falta pagar recebe **402** `payment_required` e nada é consultado; a repetição de um documento já pago hoje responde mesmo com a carteira zerada. O saldo e o extrato estão em `GET /v1/billing/balance` e `GET /v1/billing/statement` (escopo `billing.view`); o preço do crédito é o da venda de créditos da organização, que este guia não fixa.

### Limites

Valores padrão da plataforma, que quem opera o KUAA pode mudar:

| Limite | Padrão | O que acontece ao passar |
|---|---|---|
| Por minuto, por chave de API | 60 | 429 `rate_limited` com `Retry-After`; nada é consultado nem cobrado |
| Por minuto, por organização | 600 | o mesmo |
| Por dia, por organização (dia de Brasília) | 2.000 | a consulta responde `inconclusive` com `daily_limit_reached`, sem consultar o bureau |
| Orçamento diário em reais da Direct Data, por organização | configurado na organização | `inconclusive` com `budget_exceeded` |

Um cadastro público é um endpoint que qualquer pessoa pode acionar com documentos digitados por ela, e cada documento novo custa um crédito: ponha o seu próprio limite (por IP ou por conta, e uma verificação de robô) **antes** de chamar o KUAA.

### Como tratar cada resultado

| `status` | O que fazer no cadastro |
|---|---|
| `regular` | Seguir. `pep` nos `reasons` é só um aviso, e a decisão sobre um PEP é da sua política. |
| `irregular` | Recusar a abertura. Os motivos: `cpf_suspended`, `cpf_cancelled`, `cpf_null`, `cpf_pending_regularization`, `cnpj_suspended`, `cnpj_unfit`, `cnpj_closed`, `cnpj_null`, `deceased`, `sanctions_confirmed`. |
| `inconclusive` | **Não bloquear o cadastro.** O KUAA não conseguiu concluir (`not_found`, `situacao_unknown`, `obito_unknown`, `sanctions_possible`, `screening_unavailable`, `daily_limit_reached`, `bureau_not_enabled`, `product_disabled`, `no_token`, `budget_exceeded`, `provider_unavailable`). Deixe o cadastro seguir, marque a conta para revisão ou para nova tentativa, e use `reasons` para saber por quê. |
| `failed` | Trate como `inconclusive`. Repetir no mesmo dia não paga de novo. |

`inconclusive` não é erro nem reprovação, e o SDK o devolve como resposta normal (sem lançar exceção). `summary.adult` falso (o motivo `minor`) não é irregularidade: a regra de idade é do seu sistema.

## 6. Receber webhooks e verificar a assinatura

**Registrar o endpoint**: `POST /v1/webhooks` com `{"name": "...", "url": "https://...", "events": ["decision.recorded", ...]}` (escopo `webhook.manage`). A URL é `https://`, sem usuário e senha, e não pode ser nem resolver para um endereço local, privado, de metadados ou compartilhado (422). A resposta traz o **segredo de assinatura** (`whsec_…`) em claro **uma única vez**; guarde-o no ambiente do seu backend. Repetir o pedido com o mesmo `Idempotency-Key` devolve o mesmo endpoint com `secret: null`.

**Eventos** (`events`): `case.created`, `case.updated` (só quando o status muda), `check.completed`, `decision.recorded`, `review.recorded`, `capture_session.finished`, `document.decided`, `capture_session.opened`, `capture_session.consent_given`, `capture_session.document_submitted`, `capture_session.selfie_submitted`, `capture_session.expired` e `capture_session.revoked`.

**A entrega** é um `POST` com um evento CloudEvents 1.0 em JSON (`specversion`, `type`, `source` `urn:kuaa:tenant:<id>`, `id`, `time`, `subject` `cases/<id>`, `data`). Ela não carrega dado pessoal: é um aviso, e o caso se lê por `GET /v1/cases/{id}`.

**Cabeçalhos de assinatura** (nomes sem diferença entre maiúsculas e minúsculas):

| Cabeçalho | Conteúdo |
|---|---|
| `X-KUAA-Delivery-Id` | o id da entrega, o mesmo em toda nova tentativa |
| `X-KUAA-Timestamp` | o horário Unix, em segundos, em que a tentativa foi assinada |
| `X-KUAA-Signature` | `sha256=` e o HMAC-SHA256 em hexadecimal minúsculo de `timestamp + "." + delivery_id + "." + corpo`, com o segredo do endpoint (os bytes UTF-8, `whsec_` incluído) |

Os nomes `X-Arandu-*` nunca foram publicados e não são aceitos.

**Verificar**: use a função do SDK, que faz os passos certos: lê o corpo **cru** antes de interpretá-lo, recusa um timestamp a mais de 5 minutos do seu relógio, compara a assinatura em tempo constante com cada linha de `X-KUAA-Signature` (depois de uma rotação de segredo o anterior continua assinando por 24 horas, e vem uma linha por segredo: basta uma conferir) e só então devolve o evento tipado.

```go
event, err := kuaa.VerifyWebhook(os.Getenv("KUAA_WEBHOOK_SECRET"), r.Header, body)
if err != nil {
	http.Error(w, "assinatura inválida", http.StatusBadRequest)
	return
}
```

```ts
const event = await verifyWebhook(process.env.KUAA_WEBHOOK_SECRET!, request.headers, await request.text());
```

```python
event = verify_webhook(os.environ["KUAA_WEBHOOK_SECRET"], request.headers, request.get_data())
```

Nas outras linguagens a função é `Kuaa\Webhook::verify` (PHP), `Kuaa.verify_webhook` (Ruby e Elixir), `WebhookSignature.verify` (Java), `WebhookSignature.Verify` (C#), `verifyWebhook` (Dart e Swift) e `verify_webhook` (Rust). Todas passam pelos mesmos vetores de teste.

**Depois de verificar**: responda 2xx logo, **deduplique pelo `id` do evento** (a entrega é pelo menos uma vez) e processe depois, de forma assíncrona.

**Reenvio do KUAA**: uma resposta que não seja 2xx, ou nenhuma, é tentada de novo, até 5 tentativas no total, com 5 s, 30 s, 2 min e 10 min de intervalo, respeitando `Retry-After`; 408, 425, 429 e 5xx são tentadas de novo, e qualquer outra resposta é definitiva. Redirecionamentos não são seguidos. Um endpoint cujas entregas desistem 20 vezes seguidas é desligado, com `disabled_reason` `consecutive_failures`.

## 7. Ambiente de testes (sandbox)

O sandbox é uma organização de testes, pareada com a de produção e aberta por um administrador no backoffice. Ele responde as mesmas operações, com os mesmos escopos, workflows e políticas, mas todo motor e toda fonte é um **dublê determinístico**: nenhum modelo roda, nenhuma lista ou registro oficial é consultado e nada é cobrado. Toda resposta diz isso: `Kuaa-Environment: sandbox`, `Kuaa-Livemode: false`, `livemode: false` no caso e `environment`/`livemode` em cada webhook. Os webhooks do sandbox são entregues de verdade, assinados, por https. Use uma chave `kuaa_test_…`.

O resultado vem do CPF ou do CNPJ das partes. Qualquer documento fora da tabela passa em todas as verificações.

| Tipo | Valor | Cenário | Decisão do caso (política `br.default` v2) |
|---|---|---|---|
| CPF | `000.000.001-91` | `clean` | `approved` |
| CPF | `000.000.002-72` | `pep_match` | `manual_review` |
| CPF | `000.000.003-53` | `sanctions_match` | `rejected` |
| CPF | `000.000.004-34` | `document_invalid` | `rejected` |
| CPF | `000.000.005-15` | `face_mismatch` | `manual_review` |
| CPF | `000.000.006-04` | `liveness_inconclusive` | `manual_review` |
| CPF | `000.000.007-87` | `liveness_failed` | `rejected` |
| CPF | `000.000.008-68` | `document_unreadable` | `request_information` |
| CNPJ | `SA.NDB.OX0/0001-25` | `clean` | `approved` |
| CNPJ | `SA.NDB.OX0/0002-06` | `shell_indicators` | `approved` (a política padrão não lê os indicadores) |
| CNPJ | `SA.NDB.OX0/0003-97` | `ubo_unresolved` | `manual_review` |
| CNPJ | `SA.NDB.OX0/0004-78` | `sanctions_match` | `rejected` |

Nas **consultas** (`lookups`), o sandbox responde assim: CPF `000.000.001-91` e qualquer outro, `regular`; CPF `000.000.002-72`, `regular` com o motivo `pep`; CPF `000.000.003-53`, `irregular` (`cpf_suspended`, `sanctions_confirmed`); CNPJ `SA.NDB.OX0/0001-25` e qualquer outro, `regular`; CNPJ `SA.NDB.OX0/0004-78`, `irregular` (`cnpj_unfit`, `sanctions_confirmed`). A documentação do sandbox não traz um valor mágico que produza `inconclusive`: teste esse ramo com um dublê do seu lado (os testes do SDK mostram a resposta exata, com `summary` nulo e `reasons: ["daily_limit_reached"]`).

A captura aceita qualquer JPEG ou PNG legível (mínimo de 64 pixels de lado); o KUAA serve duas imagens sintéticas prontas, `/sandbox-documento.png` e `/sandbox-selfie.png`. O resultado vem do CPF, não da imagem. A decisão vem da política da organização, não do dublê: uma política própria pode decidir outra coisa sobre os mesmos fatos. Os escores dos dublês são fixos e não dizem nada sobre o desempenho dos modelos reais.

## 8. Convenções da API

- **Envelope**: toda resposta de sucesso é `{"data": ..., "meta": ...}`; os SDKs devolvem o `data` já tipado.
- **Idempotência**: todo `POST`, e `PATCH /v1/cases/{id}`, aceita `Idempotency-Key` (1 a 255 caracteres ASCII imprimíveis, único por requisição). A mesma chave com a mesma requisição repete a primeira resposta com `Idempotent-Replayed: true`; a mesma chave com outra requisição, ou enquanto a primeira ainda roda, é 409. Uma resposta 5xx não fica guardada, e a chave pode ser reutilizada. Dica: derive a chave do identificador da sua operação (`cadastro-<id-da-tentativa>`), não de um sorteio a cada tentativa.
- **Paginação**: as listas usam cursor. Mande `limit` e `cursor`; siga `meta.next_cursor` com os mesmos filtros até ele ser nulo (`meta.has_more`). O cursor é opaco e assinado: um cursor alterado, ou usado com outros filtros, é 400 `invalid_cursor`. A paginação não repete nem pula um caso. Cada SDK traz o iterador que percorre todas as páginas no idioma da linguagem (Go `ListIter`, TypeScript `listIter` assíncrono, Python e Ruby `list_iter`, PHP gerador, Java `Iterable`, C# `IAsyncEnumerable`, Elixir `list_stream`, Dart e Swift streams, Rust `Iterator`).
- **Erros**: toda recusa responde `{"error": {"code", "message", "fields"}}` com `Content-Type: application/json`. O contrato não usa `application/problem+json` (RFC 9457); o schema se chama `Problem`, mas o formato é esse envelope. Ramifique por `code`, não por `message` (que não é estável). `fields` (só no 422) lista as mensagens por campo.
- **Cabeçalhos de resposta**: `X-Request-ID` (guarde-o para falar com o suporte), `Kuaa-Environment`, `Kuaa-Livemode`, `Idempotent-Replayed` e, em 429 e 503, `Retry-After` em segundos.

## 9. Erros e reenvio: o que fazer com cada resposta

Os SDKs **não repetem** uma chamada sozinhos: a decisão de repetir é sua. Toda recusa vira um erro tipado (`*kuaa.Error` em Go, `KuaaError` em TypeScript e Python, `KuaaException` em PHP, Java e C#, e assim por diante) com `status`, `code`, `message`, `fields`, `retry_after` e `request_id`.

| Resposta | `code` | O que fazer |
|---|---|---|
| 400 | `malformed_json`, `invalid_idempotency_key`, `invalid_cursor` | Defeito do cliente. Corrija; repetir igual não adianta. |
| 401 | `unauthenticated` | Chave ausente, desconhecida, revogada, expirada ou do ambiente trocado. Corrija a configuração e avise a operação. |
| 402 | `payment_required` | Sem créditos (cobrança pré-paga). Nada foi consultado nem cobrado; recarregue e repita. No cadastro, não prenda o usuário. |
| 403 | `forbidden` | A chave não tem um escopo que a operação pede. |
| 404 | `not_found` | O recurso não existe, ou é de outra organização (a resposta é a mesma). |
| 409 | `conflict`, `idempotency_key_reused` | Conflito com o estado do caso ou com um pedido anterior (por exemplo, a mesma `external_reference` com outro `kind`, ou a mesma `Idempotency-Key` com outro corpo). |
| 422 | `validation_failed` | Entrada inválida; `fields` diz o campo. Num documento inválido nada foi cobrado. |
| 429 | `rate_limited` | Espere `Retry-After` segundos e tente de novo; nada foi consultado. |
| 5xx e falha de rede | | Tente de novo com recuo (por exemplo 1 s, 2 s, 4 s) **com a mesma `Idempotency-Key`**: uma escrita que chegou não é feita duas vezes. |

## 10. Cadastro de usuário: passo a passo para o alpr.sh

Objetivo: no cadastro, conferir o CPF digitado e decidir se a conta abre, sem nunca travar um cadastro legítimo por causa da consulta.

1. **Chave e ambiente.** Peça uma chave de API de **teste** (`kuaa_test_…`) com os escopos `lookup.create` e `lookup.view`, e depois uma de produção. Guarde cada uma como segredo do deploy do alpr.sh (`KUAA_API_KEY`), nunca no repositório nem no front.
2. **Só no backend.** O formulário de cadastro manda o CPF ao backend do alpr.sh, e o backend chama o KUAA. O navegador nunca vê a chave. O front pode conferir o dígito verificador para avisar de um erro de digitação, mas o KUAA confere de novo.
3. **Proteja o seu endpoint.** Cada CPF novo custa 1 crédito e o limite é de 60 consultas por minuto por chave: aplique no alpr.sh um limite por IP e por tentativa e uma verificação de robô antes de chamar o KUAA.
4. **Chamada.** CPF como **texto**, `purpose: "onboarding"` e um `Idempotency-Key` estável por tentativa de cadastro (`cadastro-<id da tentativa>`):

   ```go
   lookup, err := client.Lookups.Person(ctx, kuaa.PersonLookupRequest{Cpf: cpf, Purpose: "onboarding"},
   	kuaa.WithIdempotencyKey("cadastro-"+attemptID))
   ```

5. **Erros da chamada** (seção 9): 422, peça outro CPF; 429, espere `Retry-After` (ou ponha na fila) e repita com a mesma chave; 401, 402, 5xx e falha de rede, não prenda o usuário: trate como `inconclusive` e avise a operação.
6. **Decisão pelo `status`:**

   ```go
   var refused *kuaa.Error
   if errors.As(err, &refused) && refused.StatusCode == 422 {
   	return ErrCPFInvalid // peça outro CPF; nada foi cobrado
   }
   if err != nil {
   	return createAccountForReview(nil) // 401, 402, 429 depois das tentativas, 5xx, rede
   }
   switch lookup.Status {
   case "regular":
   	return createAccount(lookup.Summary)
   case "irregular": // deceased, cpf_suspended, sanctions_confirmed…
   	return refuse(lookup.Reasons)
   default: // "inconclusive" ou "failed": não bloqueie o cadastro
   	return createAccountForReview(lookup.Reasons)
   }
   ```

   Com `regular`, use `summary.name` para conferir ou preencher o nome e `summary.adult` para a regra de idade do alpr.sh (a decisão é sua). Um CPF `irregular` por `deceased` ou `sanctions_confirmed` recusa a abertura; por `cpf_suspended`, o alpr.sh decide a mensagem ao usuário (o KUAA não dita o texto).
7. **O que guardar.** Guarde o `id` da consulta (`lkp_…`), o `status`, os `reasons`, a `rule_version` e a data, para auditoria; o CPF o alpr.sh já guarda como dado do usuário. Não guarde o resto da resposta sem necessidade (princípio da minimização, LGPD). `GET /v1/lookups/{id}` lê a consulta de novo, sem custo.
8. **Reconsulta.** Um `inconclusive` pode ser reconsultado depois (a mesma consulta no mesmo dia, depois de um resultado pago, não cobra de novo). O que fazer com a conta marcada para revisão é regra do alpr.sh.
9. **Testes.** No sandbox, `000.000.001-91` abre a conta (`regular`); `000.000.003-53` deve recusar (`irregular`); `000.000.002-72` é `regular` com `pep`. Para `inconclusive`, simule a resposta no seu teste (seção 7). Rode também o caminho do 429 e do 402 com um dublê de HTTP.
10. **Produção.** Troque a chave para a de produção, confira o saldo (`GET /v1/billing/balance`) e acompanhe o consumo no extrato.

Para uma verificação mais forte que a consulta de cadastro (documento e selfie), o próximo passo é abrir um caso (seção 4) para o usuário e esperar o webhook `decision.recorded`.

## 11. O que ainda depende do Paulo

- Os **nomes públicos** dos pacotes: `kuaa-io-sdk` e `kuaa_io_sdk` (o que o repositório usa) ou `kuaa-sdk` e `kuaa_sdk` (o proposto). Até a decisão, nada é publicado.
- Publicação em registro, tag `v0.3.0` e `go/v0.3.0`, criação das organizações e do repositório `kuaa-io/sdk-php`, push e merge: veja `docs/PUBLISH-READINESS.md`.

## 12. De onde vem cada afirmação

O contrato `openapi.json` deste repositório é o documento que o `kuaa.io` serve em `/documentacao/openapi.json`; foi gerado do app em 16/11/2026 e é a fonte de tudo que é endpoint, campo, escopo e código de erro aqui. Os limites e a cobrança das consultas estão no próprio contrato (descrição das três rotas de `lookups`) e na documentação do app. Os valores mágicos do sandbox vêm de `docs/sandbox.md` do app. O que não está em nenhum desses lugares não está neste guia.
