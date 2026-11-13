# KUAA SDK para TypeScript

SDK oficial da API do KUAA para TypeScript e JavaScript (Node 20.3+, Deno, Bun e navegadores com `fetch`), sem dependências. É gerado a partir do contrato da API (`openapi.json`, na raiz de [kuaa-io/sdk](https://github.com/kuaa-io/sdk)) por `generator/`. Não edite os arquivos desta pasta: regenere.

```sh
npm install @kuaa-io/sdk
```

```ts
import { Kuaa } from "@kuaa-io/sdk";

const kuaa = new Kuaa({ apiKey: process.env.KUAA_API_KEY! }); // kuaa_<prefixo>_<segredo> ou kuaa_test_<prefixo>_<segredo>

const kase = await kuaa.cases.create(
  { external_reference: "pedido-0001", kind: "KYC", parties: [{ kind: "PERSON", primary: true, cpf: "123.456.789-09" }] },
  { idempotencyKey: "pedido-0001" },
);
await kuaa.cases.start(kase.id, { idempotencyKey: "pedido-0001-start" });

for await (const summary of kuaa.cases.listIter({ status: "in_review" })) {
  console.log(summary.id, summary.status);
}

console.log(kuaa.lastResponse?.livemode); // false no sandbox (cabeçalho Kuaa-Livemode)
```

A chave decide a organização e o ambiente: `kuaa_test_…` só funciona no sandbox, e a chave sem `test` só em produção. `kuaa.lastResponse` traz o `status`, o `livemode` (`Kuaa-Livemode`), o `environment` (`Kuaa-Environment`), o `idempotentReplayed` (`Idempotent-Replayed`) e o `requestId` (`X-Request-ID`) da última resposta.

## Recursos

| Serviço | Métodos |
|---|---|
| `kuaa.billing` | `balance`, `statement`, `statementIter` |
| `kuaa.caseCaptureSessions` | `create`, `list`, `revoke` |
| `kuaa.caseChipChallenges` | `create` |
| `kuaa.caseChipReads` | `create` |
| `kuaa.caseDocuments` | `list` |
| `kuaa.caseMedia` | `create` |
| `kuaa.caseOwnership` | `create`, `get` |
| `kuaa.caseParties` | `create` |
| `kuaa.caseTags` | `create`, `delete`, `list` |
| `kuaa.cases` | `create`, `decision`, `dossier`, `get`, `list`, `listIter`, `start`, `submit`, `update` |
| `kuaa.health` | `get` |
| `kuaa.lookups` | `business`, `get`, `person` |
| `kuaa.parties` | `get`, `list`, `listIter` |
| `kuaa.webhooks` | `create`, `delete`, `list` |
| `kuaa.workflows` | `list` |

Cada método aceita, por último, `{ idempotencyKey, apiKey, signal }`. As listas paginadas respondem `{ items, nextCursor, hasMore }`, e o `…Iter` percorre todas as páginas pelo cursor. O envio de imagens (`kuaa.caseMedia.create`) vai como `multipart/form-data`, com cada arquivo em `{ filename, contentType, data }`.

## Consultas de CPF e CNPJ

Uma consulta lê o cadastro de um CPF ou de um CNPJ fora de qualquer case: o que a Receita Federal guarda (pelo bureau Direct Data), cruzado com as listas do KUAA. A resposta abre com `summary`, o que um cadastro precisa já decidido: numa pessoa, `name`, `birth_date`, `adult`, `alive`, `sanctioned` e `valid`; numa empresa, `name`, `opened_at`, `active`, `sanctioned` e `valid`. `valid` só é verdadeiro quando o `status` é `regular`, e o `summary` vem nulo numa consulta além do limite diário lida de novo. Vem também `status` (`regular`, `irregular` ou `inconclusive`, a conclusão do KUAA sob `rule_version`; `failed` numa consulta lida cujo processamento não terminou), `reasons`, os dados (`person` ou `company`), `provenance` (de onde veio cada campo e quando), `screening`, `sources` e `cost` (`credits` são os créditos cobrados: um por consulta de cadastro respondida, mais um com `include: ["aml"]`, e zero numa repetição do mesmo dia, no limite diário e no sandbox). Acima do limite diário de consultas, ela responde `inconclusive` com `daily_limit_reached`, sem consultar o bureau; consultas demais num minuto, pela chave ou pela organização, recebem um 429 (`rate_limited`) com `Retry-After`. `purpose` é obrigatório e fica registrado com a sua base legal na LGPD. Com uma chave `kuaa_test_…`, o sandbox responde dados sintéticos pelos valores mágicos (o CPF `000.000.001-91` e o CNPJ `SA.NDB.OX0/0001-25` respondem `regular`) e nunca consulta o bureau.

```ts
const lookup = await kuaa.lookups.person({ cpf: "000.000.001-91", purpose: "onboarding" }, { idempotencyKey: "consulta-0001" });

// O cadastro de um usuário só abre a conta quando summary.valid é verdadeiro.
if (!lookup.summary?.valid) {
  throw new Error(`abertura de conta negada: ${lookup.status} (${lookup.reasons.join(", ")})`);
}
console.log(lookup.summary.name, lookup.summary.adult, lookup.provenance.situacao_cadastral?.source);

const company = await kuaa.lookups.business({ cnpj: "SA.NDB.OX0/0001-25", purpose: "onboarding" }, { idempotencyKey: "consulta-0002" });
const again = await kuaa.lookups.get(lookup.id);
```

## Erros

Uma recusa da API lança `KuaaError`, com `status`, `code` (`validation_failed`, `not_found`, `conflict`, `payment_required`…), `fields` (as mensagens de cada campo), `retryAfter` em segundos (num 429 ou 503) e `requestId`.

## Webhooks

```ts
import { verifyWebhook } from "@kuaa-io/sdk";

const event = await verifyWebhook(process.env.KUAA_WEBHOOK_SECRET!, request.headers, await request.text());
console.log(event.type, event.data.case_id, event.data.livemode);
```

Cada entrega leva `X-Arandu-Delivery-Id`, `X-Arandu-Timestamp` e `X-Arandu-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é recusado com `WebhookVerificationError`. Passe o corpo cru, antes de interpretar; o evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.2.1 · contrato da API: 1.0.0
