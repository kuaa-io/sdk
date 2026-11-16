# KUAA SDK para Rust

SDK oficial da API do KUAA para Rust 1.88+ (edição 2021), síncrono, com HTTP por [ureq](https://docs.rs/ureq) e rustls, JSON por serde e HMAC por RustCrypto. É gerado a partir do contrato da API (`openapi.json`, na raiz de [kuaa-io/sdk](https://github.com/kuaa-io/sdk)) por `generator/`. Não edite os arquivos desta pasta: regenere.

```sh
cargo add kuaa-io-sdk
```

```rust
use kuaa_io_sdk::{CaseRequest, CaseRequestKind, CaseRequestParty, CaseRequestPartyKind, CasesListParams, Client};

let client = Client::new(std::env::var("KUAA_API_KEY")?); // kuaa_<prefixo>_<segredo> ou kuaa_test_<prefixo>_<segredo>

let party = CaseRequestParty::new(CaseRequestPartyKind::Person).primary(true).cpf("123.456.789-09");
let kase = client
    .cases()
    .idempotency_key("pedido-0001")
    .create(&CaseRequest::new("pedido-0001", CaseRequestKind::Kyc).parties(vec![party]))?;
client.cases().idempotency_key("pedido-0001-start").start(&kase.id)?;

for summary in client.cases().list_iter(CasesListParams::new().status("in_review")) {
    println!("{}", summary?.id);
}

println!("{:?}", client.last_response().and_then(|last| last.livemode)); // Some(false) no sandbox
```

A chave decide a organização e o ambiente: `kuaa_test_…` só funciona no sandbox, e a chave sem `test` só em produção. `client.last_response()` traz o `status`, o `livemode` (`Kuaa-Livemode`), o `environment`, o `idempotent_replayed` e o `request_id` da última resposta.

## Recursos

| Serviço | Métodos |
|---|---|
| `client.billing()` | `balance`, `statement`, `statement_iter` |
| `client.case_capture_sessions()` | `create`, `list`, `revoke` |
| `client.case_chip_challenges()` | `create` |
| `client.case_chip_reads()` | `create` |
| `client.case_documents()` | `list` |
| `client.case_media()` | `create` |
| `client.case_ownership()` | `create`, `get` |
| `client.case_parties()` | `create` |
| `client.case_tags()` | `create`, `delete`, `list` |
| `client.cases()` | `create`, `decision`, `dossier`, `get`, `list`, `list_iter`, `start`, `submit`, `update` |
| `client.health()` | `get` |
| `client.lookups()` | `business`, `get`, `person` |
| `client.parties()` | `get`, `list`, `list_iter` |
| `client.webhooks()` | `create`, `delete`, `list` |
| `client.workflows()` | `list` |

Os corpos das escritas são structs com `new(obrigatórios…)` e um método por campo opcional; os campos opcionais não definidos não são enviados. Os campos enumerados são enums (`CaseStatus::Approved`) que guardam em `Unrecognized` um valor que esta versão ainda não conhece. As listas respondem uma `Page` (`items`, `next_cursor`, `has_more`), e o `…_iter` devolve um `Iterator` que percorre todas as páginas pelo cursor. O envio de imagens (`client.case_media().create`) vai como `multipart/form-data`, com cada arquivo num `FilePart`. Antes da chamada, `.idempotency_key(…)` torna uma escrita segura para repetir, e `.api_key(…)` usa outra chave. `Client::builder(chave)` aceita `base_url`, `timeout` (30 s por padrão) e `transport`, para usar outro cliente HTTP ou testar sem rede.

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

```rust
use kuaa_io_sdk::{BusinessLookupRequest, BusinessLookupRequestPurpose, LookupStatus, PersonLookupRequest, PersonLookupRequestPurpose};

// cpf é texto, com ou sem pontuação: nunca um número.
let lookup = client
    .lookups()
    .idempotency_key(format!("cadastro-{signup_id}"))
    .person(&PersonLookupRequest::new(cpf, PersonLookupRequestPurpose::Onboarding))?;

match lookup.status {
    LookupStatus::Regular => create_account(lookup.summary.and_then(|summary| summary.name)),
    LookupStatus::Irregular => refuse(&lookup.reasons), // deceased, cpf_suspended, sanctions_confirmed…
    _ => create_account_for_review(&lookup.reasons), // Inconclusive ou Failed: não bloqueie o cadastro
}

let company = client
    .lookups()
    .idempotency_key("consulta-0002")
    .business(&BusinessLookupRequest::new("SA.NDB.OX0/0001-25", BusinessLookupRequestPurpose::Onboarding))?;
let again = client.lookups().get(&lookup.id)?;
```

## Erros

Uma recusa da API é `Error::Api(ApiError)`, com `status`, `code` (`validation_failed`, `not_found`, `conflict`, `payment_required`…), `message`, `fields` (as mensagens de cada campo), `retry_after` (num 429 ou 503) e `request_id`. Falhas de rede são `Error::Transport`, e respostas ilegíveis, `Error::Json`.

## Webhooks

```rust
let event = kuaa_io_sdk::verify_webhook(&std::env::var("KUAA_WEBHOOK_SECRET")?, &headers, &body)?;
println!("{} {}", event.type_, event.data.case_id);
```

Cada entrega leva `X-KUAA-Delivery-Id`, `X-KUAA-Timestamp` e `X-KUAA-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é `WebhookError::InvalidSignature`. `headers` pode ser um `http::HeaderMap`, um `HashMap` ou uma lista de pares (uma por linha). Passe o corpo cru, antes de interpretar; o evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.3.0 · contrato da API: 1.0.0
