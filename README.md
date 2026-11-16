# SDKs do KUAA

Os SDKs oficiais da API do KUAA (verificação de identidade, KYC, KYB e idade para o Brasil), num monorepo no padrão do SDK da Peráta: um contrato, um gerador e um pacote por linguagem.

| Linguagem | Pasta | Pacote |
|---|---|---|
| Go | [`go/`](go) | `github.com/kuaa-io/sdk/go` |
| TypeScript / JavaScript | [`typescript/`](typescript) | `@kuaa-io/sdk` (npm) |
| Python | [`python/`](python) | `kuaa-io-sdk` (PyPI), `import kuaa` |
| PHP | [`php/`](php) | `kuaa-io/sdk` (Packagist) |
| Ruby | [`ruby/`](ruby) | `kuaa-io-sdk` (RubyGems), `require "kuaa"` |
| Java (e Kotlin) | [`java/`](java) | `io.kuaa:sdk` (Maven Central), pacote `io.kuaa.sdk` |
| C# / .NET | [`csharp/`](csharp) | `KuaaIo.Sdk` (NuGet) |
| Elixir | [`elixir/`](elixir) | `kuaa_io_sdk` (Hex), módulo `Kuaa` |
| Dart / Flutter | [`dart/`](dart) | `kuaa_io_sdk` (pub.dev) |
| Rust | [`rust/`](rust) | `kuaa-io-sdk` (crates.io), crate `kuaa_io_sdk` |
| Swift (iOS, macOS) | [`swift/`](swift) | Swift Package Manager: `https://github.com/kuaa-io/sdk`, produto `KuaaSDK` |

Todos fazem o mesmo, com a mesma versão (`VERSION`):
- a chave da API como `Bearer` (`kuaa_<prefixo>_<segredo>` em produção, `kuaa_test_<prefixo>_<segredo>` no sandbox), que define a organização e o ambiente; a última resposta traz o `Kuaa-Livemode`;
- todos os recursos de `/v1`: cases (abrir, listar, ler, alterar, iniciar, enviar, decisão, dossiê), partes, sociedade e beneficiários finais, documentos, links de captura, envio de imagens (`multipart/form-data`), tags, endpoints de webhook, workflows, perfis de parte, leitura do chip do documento, disponibilidade dos engines, créditos (saldo e extrato) e consultas de CPF e CNPJ fora de um case (`lookups`);
- listas paginadas por cursor, com iterador que percorre todas as páginas;
- `Idempotency-Key` nas escritas;
- erros tipados, com as mensagens de cada campo, o `Retry-After` e o `X-Request-ID`;
- verificação dos webhooks no esquema do KUAA (`X-KUAA-Delivery-Id`, `X-KUAA-Timestamp`, `X-KUAA-Signature: sha256=…`, uma linha por segredo na rotação, tolerância de 5 minutos) e leitura tipada do envelope CloudEvents 1.0.

Só usam a biblioteca padrão da linguagem, com duas exceções onde ela não tem HTTP, JSON ou HMAC: Dart (`http` e `crypto`, do próprio time do Dart) e Rust (`serde`, `ureq`, `hmac`, `sha2`).

## Consultas de CPF e CNPJ

`lookups.person` e `lookups.business` consultam o cadastro de um CPF ou de um CNPJ sem abrir um case, e `lookups.get` lê uma consulta de novo. A resposta abre com `summary`, o que um cadastro precisa já decidido (`name`, `adult`, `alive`, `sanctioned`, `valid`…), e traz a conclusão do KUAA em `status` (`regular`, `irregular` ou `inconclusive`; `failed` numa consulta que não terminou), as `reasons`, os dados, em `provenance` de onde veio cada campo e, em `cost.credits`, os créditos cobrados (um por consulta respondida; a repetição do mesmo documento no mesmo dia não cobra). `purpose` é obrigatório. No sandbox (`kuaa_test_…`), o CPF `000.000.001-91` e o CNPJ `SA.NDB.OX0/0001-25` respondem `regular` com dados sintéticos. Em TypeScript:

```ts
const lookup = await kuaa.lookups.person({ cpf, purpose: "onboarding" }, { idempotencyKey: `cadastro-${signupId}` });

switch (lookup.status) {
  case "regular":
    return createAccount(lookup.summary?.name);
  case "irregular": // deceased, cpf_suspended, sanctions_confirmed…
    return refuse(lookup.reasons);
  default: // "inconclusive" ou "failed": não bloqueie o cadastro
    return createAccountForReview(lookup.reasons);
}
```

`inconclusive` não é erro nem reprovação: o KUAA não conseguiu concluir (registro não lido, só o nome numa lista, limite diário), e o cadastro deve seguir, marcado para revisão. O README de cada linguagem traz o mesmo exemplo no seu idioma, e o [guia de integração](docs/INTEGRATION-GUIDE.md) conta o passo a passo (instalação, limites, webhooks, sandbox, erros).

## Como é feito

```
openapi.json      o contrato da API pública, servido pelo kuaa.io em /documentacao/openapi.json
generator/        OpenAPI → IR neutra → um emissor por linguagem (templates)
cmd/sdkgen        o comando que gera
testdata/         os vetores de teste dos webhooks, gerados em Go e copiados para os testes de cada SDK
<linguagem>/      saída do gerador, uma pasta por linguagem: nunca editada à mão
Package.swift     o manifesto do Swift na raiz, que o SwiftPM exige
```

```sh
go run ./cmd/sdkgen -sync http://127.0.0.1:8080/documentacao/openapi.json   # contrato novo (kuaa.io com API_DOCS_ENABLED=true)
go run ./cmd/sdkgen                                                  # regenerar
./check.sh                                                           # todos os gates
```

Licença MIT.
