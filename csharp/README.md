# KUAA SDK para .NET

SDK oficial da API do KUAA para C# e .NET 8+ (LTS), sem dependências: `HttpClient`, `System.Text.Json` com serialização gerada em compilação (compatível com trimming e Native AOT) e `HMACSHA256`. É gerado a partir do contrato da API (`openapi.json`, na raiz de [kuaa-io/sdk](https://github.com/kuaa-io/sdk)) por `generator/`. Não edite os arquivos desta pasta: regenere.

```sh
dotnet add package KuaaIo.Sdk
```

```csharp
using KuaaIo.Sdk;

var kuaa = new KuaaClient(Environment.GetEnvironmentVariable("KUAA_API_KEY")!); // kuaa_<prefixo>_<segredo> ou kuaa_test_<prefixo>_<segredo>

var kase = await kuaa.Cases.CreateAsync(
    new CaseRequest
    {
        ExternalReference = "pedido-0001",
        Kind = CaseRequest.KindKYC,
        Parties = [new CaseRequestParty { Kind = "PERSON", Primary = true, Cpf = "123.456.789-09" }],
    },
    new RequestOptions { IdempotencyKey = "pedido-0001" });
await kuaa.Cases.StartAsync(kase.Id, new RequestOptions { IdempotencyKey = "pedido-0001-start" });

await foreach (var summary in kuaa.Cases.ListIterAsync(new CasesListParams { Status = "in_review" }))
{
    Console.WriteLine($"{summary.Id} {summary.Status}");
}

Console.WriteLine(kuaa.LastResponse?.Livemode); // False no sandbox (cabeçalho Kuaa-Livemode)
```

A chave decide a organização e o ambiente: `kuaa_test_…` só funciona no sandbox, e a chave sem `test` só em produção. `kuaa.LastResponse` traz o `Status`, o `Livemode`, o `Environment`, o `IdempotentReplayed` e o `RequestId` da última resposta. `new KuaaClient(apiKey, new KuaaClientOptions { BaseUrl = …, Timeout = …, HttpClient = … })` troca o endereço, o tempo de espera (30 s por padrão) ou o HTTP. O cliente pode ser compartilhado entre threads.

## Recursos

| Serviço | Métodos |
|---|---|
| `kuaa.Billing` | `BalanceAsync`, `StatementAsync`, `StatementIterAsync` |
| `kuaa.CaseCaptureSessions` | `CreateAsync`, `ListAsync`, `RevokeAsync` |
| `kuaa.CaseChipChallenges` | `CreateAsync` |
| `kuaa.CaseChipReads` | `CreateAsync` |
| `kuaa.CaseDocuments` | `ListAsync` |
| `kuaa.CaseMedia` | `CreateAsync` |
| `kuaa.CaseOwnership` | `CreateAsync`, `GetAsync` |
| `kuaa.CaseParties` | `CreateAsync` |
| `kuaa.CaseTags` | `CreateAsync`, `DeleteAsync`, `ListAsync` |
| `kuaa.Cases` | `CreateAsync`, `DecisionAsync`, `DossierAsync`, `GetAsync`, `ListAsync`, `ListIterAsync`, `StartAsync`, `SubmitAsync`, `UpdateAsync` |
| `kuaa.Health` | `GetAsync` |
| `kuaa.Lookups` | `BusinessAsync`, `GetAsync`, `PersonAsync` |
| `kuaa.Parties` | `GetAsync`, `ListAsync`, `ListIterAsync` |
| `kuaa.Webhooks` | `CreateAsync`, `DeleteAsync`, `ListAsync` |
| `kuaa.Workflows` | `ListAsync` |

Os objetos respondidos são `record`s imutáveis em PascalCase (`kase.ExternalReference`), com os valores enumerados como constantes (`Case.StatusApproved`). O corpo de cada escrita é um `record` com membros `required` (`CaseRequest`); um campo opcional nulo fica fora da requisição. As listas aceitam `…ListParams` (`Limit`, `Cursor` e os filtros), respondem uma `Page<T>` (`Items`, `NextCursor`, `HasMore`), e o `…IterAsync` devolve um `IAsyncEnumerable` que percorre todas as páginas pelo cursor. O envio de imagens (`kuaa.CaseMedia.CreateAsync`) vai como `multipart/form-data`, com cada arquivo num `FilePart` (ou `FilePart.FromPath`). Todo método aceita, por último, `RequestOptions` (`IdempotencyKey` nas escritas, `ApiKey` para usar outra chave numa chamada) e um `CancellationToken`.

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

```csharp
// cpf é texto, com ou sem pontuação: nunca um número.
var lookup = await kuaa.Lookups.PersonAsync(
    new PersonLookupRequest { Cpf = cpf, Purpose = PersonLookupRequest.PurposeOnboarding },
    new RequestOptions { IdempotencyKey = $"cadastro-{signupId}" });

switch (lookup.Status)
{
    case "regular":
        CreateAccount(lookup.Summary?.Name);
        break;
    case "irregular": // deceased, cpf_suspended, sanctions_confirmed…
        Refuse(lookup.Reasons);
        break;
    default: // "inconclusive" ou "failed": não bloqueie o cadastro
        CreateAccountForReview(lookup.Reasons);
        break;
}

var company = await kuaa.Lookups.BusinessAsync(
    new BusinessLookupRequest { Cnpj = "SA.NDB.OX0/0001-25", Purpose = BusinessLookupRequest.PurposeOnboarding },
    new RequestOptions { IdempotencyKey = "consulta-0002" });
var again = await kuaa.Lookups.GetAsync(lookup.Id);
```

## Erros

Uma recusa da API lança `KuaaException`, com `Status`, `Code` (`validation_failed`, `not_found`, `conflict`, `payment_required`…), `ApiMessage`, `Fields` (as mensagens de cada campo), `RetryAfter` em segundos (num 429 ou 503) e `RequestId`. Uma falha de rede lança `HttpRequestException`; o tempo esgotado, `TimeoutException`.

## Webhooks

```csharp
using var reader = new StreamReader(Request.Body);
var body = await reader.ReadToEndAsync();
var webhook = WebhookSignature.Verify(Environment.GetEnvironmentVariable("KUAA_WEBHOOK_SECRET")!, Request.Headers, body);
Console.WriteLine($"{webhook.Type} {webhook.Data.CaseId}");
```

Cada entrega leva `X-KUAA-Delivery-Id`, `X-KUAA-Timestamp` e `X-KUAA-Signature: sha256=hex(HMAC-SHA256(segredo, timestamp + "." + delivery_id + "." + corpo))`. Durante uma rotação vem uma linha de assinatura por segredo ativo, e basta uma conferir. Um timestamp a mais de 5 minutos do relógio é recusado com `WebhookVerificationException`. Passe o corpo cru, antes de interpretar; os cabeçalhos podem ser os do ASP.NET, de um `HttpHeaders` ou um dicionário. O evento é um envelope CloudEvents 1.0 e deve ser deduplicado pelo `Id`, porque a entrega é pelo menos uma vez.

Versão do SDK: 0.3.0 · contrato da API: 1.0.0
