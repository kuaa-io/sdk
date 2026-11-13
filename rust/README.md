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

Uma consulta lê o cadastro de um CPF ou de um CNPJ fora de qualquer case: o que a Receita Federal guarda (pelo bureau Direct Data), cruzado com as listas do KUAA. A resposta abre com `summary`, o que um cadastro precisa já decidido: numa pessoa, `name`, `birth_date`, `adult`, `alive`, `sanctioned` e `valid`; numa empresa, `name`, `opened_at`, `active`, `sanctioned` e `valid`. `valid` só é verdadeiro quando o `status` é `regular`, e o `summary` vem nulo numa consulta além do limite diário lida de novo. Vem também `status` (`regular`, `irregular` ou `inconclusive`, a conclusão do KUAA sob `rule_version`; `failed` numa consulta lida cujo processamento não terminou), `reasons`, os dados (`person` ou `company`), `provenance` (de onde veio cada campo e quando), `screening`, `sources` e `cost` (`credits` são os créditos cobrados: um por consulta de cadastro respondida, mais um com `include: ["aml"]`, e zero numa repetição do mesmo dia, no limite diário e no sandbox). Acima do limite diário de consultas, ela responde `inconclusive` com `daily_limit_reached`, sem consultar o bureau; consultas demais num minuto, pela chave ou pela organização, recebem um 429 (`rate_limited`) com `Retry-After`. `purpose` é obrigatório e fica registrado com a sua base legal na LGPD. Com uma chave `kuaa_test_…`, o sandbox responde dados sintéticos pelos valores mágicos (o CPF `000.000.001-91` e o CNPJ `SA.NDB.OX0/0001-25` respondem `regular`) e nunca consulta o bureau.

```rust
use kuaa_io_sdk::{BusinessLookupRequest, BusinessLookupRequestPurpose, PersonLookupRequest, PersonLookupRequestPurpose};

let lookup = client
    .lookups()
    .idempotency_key("consulta-0001")
    .person(&PersonLookupRequest::new("000.000.001-91", PersonLookupRequestPurpose::Onboarding))?;

// O cadastro de um usuário só abre a conta quando summary.valid é verdadeiro.
let summary = match lookup.summary {
    Some(summary) if summary.valid => summary,
    _ => return Err(format!("abertura de conta negada: {:?} {:?}", lookup.status, lookup.reasons).into()),
};
println!("{:?} {:?}", summary.name, summary.adult);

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

Cada entrega leva `X-Arandu-Delivery-Id`, `X-Arandu-Timestamp` e `X-Arandu-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é `WebhookError::InvalidSignature`. `headers` pode ser um `http::HeaderMap`, um `HashMap` ou uma lista de pares (uma por linha). Passe o corpo cru, antes de interpretar; o evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.2.1 · contrato da API: 1.0.0
