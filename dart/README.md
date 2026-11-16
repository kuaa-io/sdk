# KUAA SDK para Dart

SDK oficial da API do KUAA para Dart 3.8+ e Flutter (Android, iOS, desktop e web), só com `http` e `crypto`, os pacotes da equipe do Dart. É gerado a partir do contrato da API (`openapi.json`, na raiz de [kuaa-io/sdk](https://github.com/kuaa-io/sdk)) por `generator/`. Não edite os arquivos desta pasta: regenere.

```sh
dart pub add kuaa_io_sdk     # ou: flutter pub add kuaa_io_sdk
```

```dart
import 'dart:io';

import 'package:kuaa_io_sdk/kuaa_io_sdk.dart';

final kuaa = Kuaa(Platform.environment['KUAA_API_KEY']!); // kuaa_<prefixo>_<segredo> ou kuaa_test_<prefixo>_<segredo>

final kase = await kuaa.cases.create(
  const CaseRequest(
    externalReference: 'pedido-0001',
    kind: 'KYC',
    parties: [CaseRequestParty(kind: 'PERSON', primary: true, cpf: '123.456.789-09')],
  ),
  idempotencyKey: 'pedido-0001',
);
await kuaa.cases.start(kase.id, idempotencyKey: 'pedido-0001-start');

await for (final summary in kuaa.cases.listIter(status: 'in_review')) {
  print('${summary.id} ${summary.status}');
}

print(kuaa.lastResponse?.livemode); // false no sandbox (cabeçalho Kuaa-Livemode)
kuaa.close();
```

A chave decide a organização e o ambiente: `kuaa_test_…` só funciona no sandbox, e a chave sem `test` só em produção. A chave dá acesso à organização inteira: use o SDK no servidor. Num app Flutter, chame o seu backend em vez de embutir a chave. `kuaa.lastResponse` traz o `status`, o `livemode`, o `environment`, o `idempotentReplayed` e o `requestId` da última resposta.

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

Os objetos respondidos são classes imutáveis com campos em camelCase (`kase.externalReference`) e `fromJson`/`toJson` com os nomes da API; os corpos das escritas são classes (`CaseRequest`), e um campo opcional deixado nulo não é enviado. As listas devolvem uma `Page` (`items`, `nextCursor`, `hasMore`), e o `…Iter` devolve um `Stream` que percorre todas as páginas pelo cursor. O envio de imagens (`kuaa.caseMedia.create`) vai como `multipart/form-data`, com cada arquivo num `FilePart`. As escritas aceitam `idempotencyKey:`, e todas aceitam `apiKey:` para usar outra chave numa chamada. `Kuaa(…, baseUrl:, httpClient:, timeout:)` troca o endereço, o `http.Client` (por exemplo, um `MockClient` nos testes) e o limite de 30 segundos.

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

```dart
// cpf é texto, com ou sem pontuação: nunca um número.
final lookup = await kuaa.lookups.person(
  PersonLookupRequest(cpf: cpf, purpose: 'onboarding'),
  idempotencyKey: 'cadastro-$signupId',
);

switch (lookup.status) {
  case 'regular':
    createAccount(lookup.summary?.name);
  case 'irregular': // deceased, cpf_suspended, sanctions_confirmed…
    refuse(lookup.reasons);
  default: // 'inconclusive' ou 'failed': não bloqueie o cadastro
    createAccountForReview(lookup.reasons);
}

final company = await kuaa.lookups.business(
  const BusinessLookupRequest(cnpj: 'SA.NDB.OX0/0001-25', purpose: 'onboarding'),
  idempotencyKey: 'consulta-0002',
);
final again = await kuaa.lookups.get(lookup.id);
```

## Erros

Uma recusa da API lança `KuaaException`, com `status`, `code` (`validation_failed`, `not_found`, `conflict`, `payment_required`…), `message`, `fields` (as mensagens de cada campo), `retryAfter` em segundos (num 429 ou 503) e `requestId`.

## Webhooks

```dart
import 'package:kuaa_io_sdk/kuaa_io_sdk.dart';

final event = verifyWebhook(
  Platform.environment['KUAA_WEBHOOK_SECRET']!,
  request.headers, // Map<String, String> ou Map<String, List<String>>
  await request.readAsString(),
);
print('${event.type} ${event.data.caseId}');
```

Cada entrega leva `X-KUAA-Delivery-Id`, `X-KUAA-Timestamp` e `X-KUAA-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é recusado com `WebhookVerificationException`. Passe o corpo cru, `String` ou bytes, antes de interpretar; o evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.3.0 · contrato da API: 1.0.0
