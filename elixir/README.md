# KUAA SDK para Elixir

SDK oficial da API do KUAA para Elixir 1.18+, sem dependências: só `:httpc`, `:crypto` e o módulo `JSON`. É gerado a partir do contrato da API (`openapi.json`, na raiz de [kuaa-io/sdk](https://github.com/kuaa-io/sdk)) por `generator/`. Não edite os arquivos desta pasta: regenere.

```elixir
# mix.exs
{:kuaa_io_sdk, "~> 0.3.0"}
```

```elixir
client = Kuaa.new(System.fetch_env!("KUAA_API_KEY")) # kuaa_<prefixo>_<segredo> ou kuaa_test_<prefixo>_<segredo>

{:ok, kase} =
  Kuaa.Cases.create(
    client,
    %{external_reference: "pedido-0001", kind: "KYC", parties: [%{kind: "PERSON", primary: true, cpf: "123.456.789-09"}]},
    idempotency_key: "pedido-0001"
  )

{:ok, _run} = Kuaa.Cases.start(client, kase.id, idempotency_key: "pedido-0001-start")

client
|> Kuaa.Cases.list_stream(status: "in_review")
|> Enum.each(&IO.puts("#{&1.id} #{&1.status}"))

Kuaa.last_response().livemode # false no sandbox (cabeçalho Kuaa-Livemode)
```

A chave decide a organização e o ambiente: `kuaa_test_…` só funciona no sandbox, e a chave sem `test` só em produção. `Kuaa.last_response/0` traz, por processo, o `status`, o `livemode`, o `environment`, o `idempotent_replayed` e o `request_id` da última resposta.

## Recursos

| Módulo | Funções |
|---|---|
| `Kuaa.Billing` | `balance`, `statement`, `statement_stream` |
| `Kuaa.CaseCaptureSessions` | `create`, `list`, `revoke` |
| `Kuaa.CaseChipChallenges` | `create` |
| `Kuaa.CaseChipReads` | `create` |
| `Kuaa.CaseDocuments` | `list` |
| `Kuaa.CaseMedia` | `create` |
| `Kuaa.CaseOwnership` | `create`, `get` |
| `Kuaa.CaseParties` | `create` |
| `Kuaa.CaseTags` | `create`, `delete`, `list` |
| `Kuaa.Cases` | `create`, `decision`, `dossier`, `get`, `list`, `list_stream`, `start`, `submit`, `update` |
| `Kuaa.Health` | `get` |
| `Kuaa.Lookups` | `business`, `get`, `person` |
| `Kuaa.Parties` | `get`, `list`, `list_stream` |
| `Kuaa.Webhooks` | `create`, `delete`, `list` |
| `Kuaa.Workflows` | `list` |

Cada função recebe o cliente primeiro e devolve `{:ok, valor}` ou `{:error, %Kuaa.Error{}}`. Os objetos respondidos são structs com os nomes da API (`kase.external_reference`). O corpo de uma escrita é a struct de parâmetros do método (`%Kuaa.CaseRequest{…}`), uma keyword list ou um mapa com chaves atom; um campo opcional não informado fica fora do JSON. As listas paginadas respondem um `%Kuaa.Page{items, next_cursor, has_more}`, e as funções `_stream` devolvem um `Stream` preguiçoso que percorre todas as páginas pelo cursor e levanta `Kuaa.Error` numa recusa. O envio de imagens (`Kuaa.CaseMedia.create`) vai como `multipart/form-data`, com cada arquivo num `%Kuaa.FilePart{}` (ou `Kuaa.FilePart.from_path/2`).

As escritas aceitam `idempotency_key:`, e todas aceitam `api_key:` para usar outra chave numa chamada. `Kuaa.new/2` aceita `base_url:`, `timeout:` (30 segundos, em milissegundos) e `transport:`.

## Consultas de CPF e CNPJ

Uma consulta lê o cadastro de um CPF ou de um CNPJ fora de qualquer case: o que a Receita Federal guarda (pelo bureau Direct Data), cruzado com as listas do KUAA. É o que um formulário de cadastro de usuário precisa: o seu backend chama a consulta com a chave de API (nunca o navegador) e decide pelo resultado. O CPF e o CNPJ são sempre **texto**, com ou sem pontuação (o CNPJ pode ter letras); o dígito verificador é conferido antes de qualquer consulta, e um documento inválido responde 422 e não custa nada. `purpose` é obrigatório e fica registrado com a sua base legal na LGPD (`onboarding` para o cadastro).

A resposta abre com `summary`, o que um cadastro precisa já decidido: numa pessoa, `name`, `birth_date`, `adult`, `alive`, `sanctioned` e `valid`; numa empresa, `name`, `opened_at`, `active`, `sanctioned` e `valid`. `valid` só é verdadeiro quando o `status` é `regular`, e o `summary` pode vir nulo. Vêm também `status`, `reasons`, os dados (`person` ou `company`), `provenance` (de onde veio cada campo e quando), `screening`, `sources` e `cost`.

**O que 1 crédito compra.** Uma consulta de cadastro respondida custa 1 crédito KUAA (`cost.credits`); `include: ["aml"]` na consulta de CPF soma mais 1. A mesma consulta do mesmo documento no mesmo dia (horário de Brasília) é respondida da primeira e não cobra. Não custam crédito: o documento inválido (422), a consulta que o bureau não respondeu (`provider_unavailable`, `no_token`, `budget_exceeded`…), o limite diário, o 429 e o sandbox. Sem créditos suficientes para o que ainda falta pagar, a resposta é 402 (`payment_required`) e nada é consultado.

**Limites.** Valores padrão da plataforma: 60 consultas por minuto por chave de API e 600 por minuto por organização; acima disso a resposta é 429 (`rate_limited`) com `Retry-After`, e nada é consultado nem cobrado. Há também um limite diário por organização (2.000 por padrão, no dia de Brasília): acima dele a consulta responde `inconclusive` com o motivo `daily_limit_reached`, sem consultar o bureau.

**Como tratar cada `status`:**

| `status` | O que significa | O que fazer no cadastro |
|---|---|---|
| `regular` | situação regular e o documento fora das listas de sanções do KUAA | seguir |
| `irregular` | situação cadastral irregular (`cpf_suspended`, `cnpj_unfit`…), óbito (`deceased`) ou o próprio documento numa lista de sanções (`sanctions_confirmed`) | recusar a abertura |
| `inconclusive` | o KUAA não conseguiu concluir: registro não lido ou não encontrado, só o nome numa lista (`sanctions_possible`), limite diário (`daily_limit_reached`)… | **não bloquear o cadastro**: deixar seguir e marcar para revisão ou nova tentativa; `reasons` diz por quê |
| `failed` | só numa leitura (`lookups.get`) de uma consulta cujo processamento não terminou | tratar como `inconclusive`; repetir no mesmo dia não paga de novo |

`inconclusive` não é um erro nem uma reprovação: é a ausência de uma resposta confiável, e quem decide o que fazer com ela é o seu sistema. Um PEP (`pep`) é só um motivo informativo, e a regra de idade (`summary.adult`) também é do seu sistema. Recomendação para o cadastro: 422, peça outro documento; 429, espere `Retry-After` e tente de novo; 401, 402 ou uma falha de rede, não prenda o usuário (siga como `inconclusive`) e avise a operação. Use sempre o mesmo `Idempotency-Key` ao repetir o mesmo cadastro. Com uma chave `kuaa_test_…`, o sandbox responde dados sintéticos pelos valores mágicos (o CPF `000.000.001-91` e o CNPJ `SA.NDB.OX0/0001-25` respondem `regular`; o CPF `000.000.003-53`, `irregular`) e nunca consulta o bureau.

**Cadastro de usuário** (`createAccount`, `refuse` e `createAccountForReview` são do seu sistema):

```elixir
# cpf é texto, com ou sem pontuação: nunca um número.
{:ok, lookup} =
  Kuaa.Lookups.person(client, %{cpf: cpf, purpose: "onboarding"}, idempotency_key: "cadastro-#{signup_id}")

case lookup.status do
  "regular" -> create_account(lookup.summary && lookup.summary.name)
  "irregular" -> refuse(lookup.reasons) # deceased, cpf_suspended, sanctions_confirmed…
  _ -> create_account_for_review(lookup.reasons) # inconclusive ou failed: não bloqueie o cadastro
end

{:ok, _company} =
  Kuaa.Lookups.business(client, %{cnpj: "SA.NDB.OX0/0001-25", purpose: "onboarding"}, idempotency_key: "consulta-0002")

{:ok, _again} = Kuaa.Lookups.get(client, lookup.id)
```

## Erros

Uma recusa da API é um `{:error, %Kuaa.Error{}}`, com `status`, `code` (`validation_failed`, `not_found`, `conflict`, `payment_required`…), `message`, `fields` (as mensagens de cada campo), `retry_after` em segundos (num 429 ou 503) e `request_id`.

## Webhooks

```elixir
{:ok, event} = Kuaa.verify_webhook(System.fetch_env!("KUAA_WEBHOOK_SECRET"), conn.req_headers, raw_body)
IO.puts("#{event.type} #{event.data.case_id}")
```

Cada entrega leva `X-KUAA-Delivery-Id`, `X-KUAA-Timestamp` e `X-KUAA-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é recusado com `{:error, %Kuaa.WebhookVerificationError{}}`. Passe o corpo cru, antes de interpretar; o evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.3.0 · contrato da API: 1.0.0
