# Prontidão de publicação dos SDKs (0.3.0)

Relatório de 14/11/2026, atualizado em 16/11/2026 na worktree `task/webhook-headers` (versão `0.3.0`, contrato sincronizado com o app `kuaa.io` final, `integrate/site` em `e913d9f`). Nada foi publicado: sem `npm publish`, `twine upload`, `cargo publish`, `gem push`, `mix hex.publish`, `nuget push`, `mvn deploy`, tag, push, e nenhuma conta, organização ou repositório foi criado em registry algum. O que tocou a rede foi só leitura (baixar dependências, instalar `mypy` e `phpstan` em pasta temporária, `gh run view`, `go list -m`, `pub publish --dry-run`).

A medição de 14/11 (empacotamento de cada registry, CI reproduzida) foi feita na versão 0.2.1 e **não foi repetida** em 16/11; o que foi repetido em 16/11, na 0.3.0, é o gate completo (`./check.sh` com `CHECK_DRIFT=1`), descrito no Resumo.

Este documento não substitui o `AGENTS.md`: ele registra o estado medido e o que falta para publicar.

## Resumo

- **Estado em 16/11/2026 (0.3.0).** `./check.sh` com `CHECK_DRIFT=1`, `MYPY` e `PHPSTAN` apontando para ferramentas em pasta temporária fora do repositório: **exit 0**, sem nenhum `SKIPPED`, nos 11 idiomas (inclui `mypy --strict` e PHPStan nível 8). A regeneração não produz nenhuma diferença (`git status` limpo depois do `check.sh`, e uma segunda `go run ./cmd/sdkgen` também).
- **Contrato sincronizado com o app final.** O `openapi.json` foi regenerado do app (`integrate/site`, `e913d9f`) por um teste temporário que sobe o app com `API_DOCS_ENABLED=true` e `APP_URL=https://kuaa.io` e lê `/documentacao/openapi.json`; o teste não foi commitado. O conjunto de 33 operações e os 26 caminhos são idênticos aos do SDK, e nenhum schema mudou de forma. Mudou só: `info.title` (`API KUAA`), `info.summary` e `info.description` (agora com um parágrafo em português na frente do texto em inglês), a descrição do esquema de chave, a lista `servers` (`https://kuaa.io`), as extensões (`x-kuaa-module` no lugar de `x-arandu-module` e `x-arandu-route-name`, que deixou de ser publicado) e as descrições de `Document.status` e `in_force`, que passaram a dizer `erased`. O `operationId` de cada operação, de que o gerador deriva os nomes, não mudou.
- **Os testes de todos os idiomas cobrem agora** as consultas de CPF e de CNPJ (CPF como texto, `Idempotency-Key`, `summary` e `status`), a resposta `inconclusive` com `summary` nulo, as recusas 401, 402 e 429 com `Retry-After`, além do que já cobriam: webhooks pelos cabeçalhos `X-KUAA-*` (todos os vetores), paginação por cursor, idempotência, recusa tipada e multipart.
- **A CI do GitHub estava vermelha desde o primeiro commit** (três execuções, todas `failure`), por causa do PHPStan nível 8 (38 erros). O emissor PHP foi corrigido (`f4644ab`). Só uma execução real no GitHub confirma o verde: ela ainda não aconteceu, porque nada foi enviado. Ruby, Java, C#, Elixir, Dart e Rust nunca foram exercitados pela CI; passam aqui com toolchains mais novos que os mínimos da CI (seção "CI reproduzida localmente").
- **O release depende da CI**: `release.yml` chama o `ci.yml` no commit da tag e os jobs `npm` e `pypi` têm `needs: ci` (`a31eb4d`).
- Todos os pacotes levam o texto da licença MIT, e o arquivo do Composer não leva `tests/`.
- **Conflito de nomes a decidir por Paulo**: o repositório (manifestos, READMEs, `AGENTS.md`, ADR-0008, decisão de 18/10/2026) usa `kuaa-io-sdk` e `kuaa_io_sdk`; os nomes propostos são `kuaa-sdk` e `kuaa_sdk`. Nenhum nome foi alterado.
- **Defeito do app encontrado, não corrigido aqui**: o texto do esquema de segurança do contrato diz que chaves `kuaa_live_` valem em produção, mas o app (`app/Services/ApiKeyService.go`) e a documentação do sandbox usam `kuaa_<prefixo>_<segredo>` em produção e `kuaa_test_<prefixo>_<segredo>` no sandbox. Os SDKs e o guia seguem o código. O conserto é uma linha em `routes/openapi.go` do app.
- Guia para quem integra: `docs/INTEGRATION-GUIDE.md`.

## Tabela por linguagem

A coluna do gate local traz as contagens de 16/11 (0.3.0). As colunas de empacotamento e de problemas são da medição de 14/11 (0.2.1): o conteúdo dos pacotes não mudou na estrutura, mas os comandos de empacotamento não foram repetidos na 0.3.0.

Versões das ferramentas nesta máquina: Go 1.26.6, Node 26.11.1 (npm 11.20.0), Python 3.14.6, PHP 8.5.8 (Composer 2.10.2), Ruby 4.0.6, JDK 17.0.18 (Maven 3.10.0), .NET 10.0.401, Elixir com OTP 29, Dart 3.13.5, Rust/cargo 1.98.1, Swift 6.3.3. Todas existem; nenhuma faltou. `mypy` e `phpstan` não estavam instalados: instalei em pasta temporária (`mypy` 2.4.1 em venv, `phpstan` 2.3.5 via Composer) fora do repositório.

| Linguagem | Gate local (exit) | Empacotamento local (sem enviar) | Problemas | Falta do Paulo |
|---|---|---|---|---|
| Go | `go vet` + `go test`: 0 (10 testes) | Tag anotada `go/v0.2.1` já existe em `7c462f2`, na origem. `go list -m github.com/kuaa-io/sdk/go@v0.2.1` resolve pelo proxy. O módulo publicado **não tem LICENSE** (corrigido nesta branch; vale só numa tag nova) | pkg.go.dev não exibe documentação de módulo sem licença reconhecida; a `go/v0.2.1` atual está nessa situação | Decidir: retag/nova versão `go/v0.2.2` com a licença (não se reescreve tag). Nenhuma conta necessária |
| TypeScript | `tsc --noEmit` + `node --test`: 0 (10 testes) | `npm run build` + `npm pack --dry-run`: 21 arquivos, 26,7 kB: `dist/`, `package.json`, `README.md`, `LICENSE`; sem `src`, testes ou lockfile | Sem problema de conteúdo. `homepage` é `https://kuaa.io` e `repository` aponta para `git+https://github.com/kuaa-io/sdk.git` com `directory: typescript`. Primeira publicação com trusted publishing: o npm só permite configurar o publicador confiável de um pacote que já existe, então a primeira versão normalmente sai à mão | Confirmar o nome `@kuaa-io/sdk`; criar a organização `kuaa-io` no npm; login e 2FA; decidir como sai a primeira versão e depois configurar o trusted publishing (workflow `release.yml`, job `npm`) |
| Python | `unittest`: 0 (10 testes); `mypy --strict --python-version 3.11`: sem erros (mypy 2.4.1, instalado em pasta temporária) | `python -m build` em cópia temporária: wheel e sdist; `twine check`: PASSED nos dois. Wheel: só `kuaa/` + `py.typed` + metadados + licença. sdist leva `tests/` e `webhook-vectors.json` (vetores sintéticos), `.gitignore` | Nome do repositório (`kuaa-io-sdk`) difere do proposto (`kuaa-sdk`). Metadados corretos (`Repository = https://github.com/kuaa-io/sdk`, `License-Expression: MIT`, versão 0.2.1) | Confirmar o nome (`kuaa-io-sdk` do repositório ou `kuaa-sdk` proposto); organização no PyPI; login e 2FA; trusted publishing: pode ser "pending publisher" (workflow `release.yml`, ambiente `pypi`, que o GitHub cria na primeira execução) |
| PHP | `php tests/run.php`: 0 (11 testes). PHPStan nível 8 (2.3.5): exit 0, sem erros (era exit 1 com 38; também verde com `phpVersion: 80100`, o 8.1 da CI) | `composer validate --strict`: válido. `composer archive`: 100 arquivos antes (levava `tests/`), agora só `src/`, `LICENSE`, `README.md`, `composer.json` | Pacote Packagist exige o repositório `kuaa-io/sdk-php`, que **não existe** (consultado no GitHub). `composer.json` não tem `version` (correto: vem da tag). O código usa `ctype_digit` sem declarar `ext-ctype` no `composer.json` (a extensão vem em toda instalação comum do PHP) | Autorizar a criação de `kuaa-io/sdk-php` (público) e o `scripts/split-php.sh`; conta e organização no Packagist; webhook de atualização do GitHub; confirmar `kuaa-io/sdk` |
| Ruby | `ruby -w` minitest: 0 (11 testes, 86 asserções, sem warnings) | `gem build`: gem `kuaa-io-sdk-0.2.1.gem` com `lib/**`, `README.md` e agora `LICENSE`. `spec.authors = ["KUAA"]`, `rubygems_mfa_required = true` | Nome do gem (`kuaa-io-sdk`) difere do proposto. Gate rodado no Ruby 4.0.6, mínimo declarado 3.1 | Confirmar o nome; conta no RubyGems; 2FA obrigatório (o gemspec exige MFA); trusted publishing do RubyGems exige o gem já existir (primeira versão à mão) |
| Java | `mvn -q -B verify`: 0 (11 testes JUnit, `-Xlint:all -Werror`) | `mvn -B -Prelease -Dgpg.skip=true package` em cópia temporária: `sdk-0.2.1.jar`, `-sources.jar`, `-javadoc.jar`; o jar só tem `io/kuaa/sdk/*.class` e `pom.xml`; sem testes. Perfil `release` usa GPG e `central-publishing-maven-plugin` | O jar não leva o texto da licença (o POM declara MIT; o Central aceita). Nada rodou com assinatura real | Conta no Central Portal; verificar o namespace `io.kuaa` (prova de posse do domínio `kuaa.io`, normalmente um registro TXT de DNS); chave GPG e token do Central em `settings.xml` (fora do repositório); confirmar `io.kuaa:sdk` |
| C# | `dotnet test`: 0 (11 testes, net10.0; warnings como erro) | `dotnet pack -c Release` em cópia temporária: `.nupkg` com `lib/net8.0` e `lib/net10.0` (dll + xml de documentação), `README.md`, nuspec `license=MIT`, `repository=https://github.com/kuaa-io/sdk`; mais `.snupkg`. Sem dependências | `projectUrl` é `https://kuaa.io` (o repositório está no campo `repository`). O pacote não leva o arquivo de licença (usa a expressão `MIT`, aceita pelo NuGet). O gate rodou só no net10.0 desta máquina; o net8.0 compilou no `pack` | Conta Microsoft/NuGet; reservar o prefixo `KuaaIo`; chave de API (ou trusted publishing do NuGet); confirmar `KuaaIo.Sdk` |
| Elixir | `mix compile --warnings-as-errors` + `mix test --warnings-as-errors`: 0 (11 testes) | `mix hex.build` em cópia temporária: `lib/`, `mix.exs`, `README.md`, `LICENSE`, `.formatter.exs`; licença MIT; link para o repositório | O app OTP é `:kuaa_io_sdk` e o módulo é `Kuaa`: se o nome mudar para `kuaa_sdk`, muda `app:` também. Rodado no OTP 29, a CI usa 1.18/OTP 27 | Confirmar o nome (`kuaa_io_sdk` ou `kuaa_sdk`); conta e organização no Hex; login e 2FA |
| Dart | `dart format` + `dart analyze --fatal-infos` + `dart test`: 0 (12 testes) | `dart pub publish --dry-run`: 0 avisos; 44 kB com `LICENSE`, `CHANGELOG.md`, `example/`, `lib/`, `test/` | O pacote publica `test/` (o pub.dev aceita). Nome do pacote e da biblioteca (`kuaa_io_sdk.dart`) seguem o repositório | Confirmar o nome (`kuaa_io_sdk` ou `kuaa_sdk`); publisher verificado no pub.dev (domínio `kuaa.io`) ou conta pessoal; login Google; pub.dev tem trusted publishing por GitHub Actions, a configurar depois da primeira versão |
| Rust | `cargo fmt --check` + `clippy -D warnings` + `cargo test`: 0 (12 testes de integração e 1 doctest) | `cargo package --allow-dirty` em cópia temporária: empacota e **compila o crate extraído** sem avisos; arquivos: `Cargo.toml`, `README.md`, `LICENSE`, `src/*`, `tests/*`. `rust-version = 1.88` | O crate leva `tests/` e os vetores de webhook (prática comum em crates; sem segredos). Nome (`kuaa-io-sdk`) difere do proposto. crates.io não tem organização: o dono é um time do GitHub da organização | Confirmar o nome (`kuaa-io-sdk` ou `kuaa-sdk`); conta crates.io via GitHub; token ou trusted publishing; criar o time `kuaa-io` no GitHub para ser dono do crate |
| Swift | `swift test` em `swift/`: 0 (12 testes); `swift build` na raiz: 0 | Não há empacotamento: o SwiftPM lê o `Package.swift` da raiz e a tag. Tag `v0.2.1` **ainda não existe** (existe só `go/v0.2.1`) | `Package.swift` da raiz é escrito à mão e precisa ficar igual ao `swift/Package.swift`, exceto pelos caminhos (conferido: igual). O Swift 6.3.3 desta máquina compila; CI do macOS usa `macos-latest` | Autorizar a tag `v0.3.0` (também dispara o `release.yml`: npm e PyPI) e o push; nenhuma conta é necessária. A tag deve vir depois do merge desta branch, para o SwiftPM já levar o `LICENSE` |

Resultado dos testes de cada gate: logs completos na sessão; exit codes acima são os reais da execução. O gate do gerador (`gofmt`, `go vet`, `go test`, `go run ./cmd/sdkgen`) teve exit 0 e a regeneração não produziu nenhuma diferença antes dos meus commits.

## Defeitos corrigidos nesta branch

1. `7f8b47c` Ship the MIT license text in every SDK package: só o Dart tinha `LICENSE`. Agora todos os templates do gerador levam o mesmo `LICENSE` da raiz, e o gemspec e o pacote Hex o listam. Verificado: aparece no `npm pack`, no wheel e no sdist, no `gem build`, no `mix hex.build` e na lista do `cargo package`; chega ao Go (módulo), ao Composer e ao SwiftPM por estar na pasta.
2. `8b3b3c7` Keep the PHP tests out of the Composer archive: `archive.exclude` em `composer.json` tira `tests/` e `.gitignore` do dist do Packagist.

3. `f4644ab` Make the generated PHP pass PHPStan level 8 (38 erros, três causas no emissor `generator/lang_php.go` e no template `__service__Service.php.tmpl`; nada do PHP gerado foi editado à mão):
   - 31 erros de `list<T>` recebendo `array<T>`: `phpConvert` gerava `array_map(...)`, que mantém as chaves. Uma lista agora sai em `array_values(array_map(...))`; um mapa (`map`) continua em `array_map`, porque as chaves dele são o significado.
   - 4 erros de `cursor`: o `listIter` repassa `?string`, e o shape dizia `cursor?: string`. O shape agora diz `cursor?: string|null` (o transporte já ignora `null` na query).
   - 3 erros `class.notFound`: o shape do corpo de `CasesService::create`, `CasePartiesService::create` e `CaseOwnershipService::create` citava modelos de entrada aninhados (`CaseRequestParty`, `AddPartyRequestRelationship`, `OwnershipRequestDeclaration`), que não são classes PHP. `phpShape` agora recebe o IR e escreve o modelo aninhado como shape; um modelo que contém a si mesmo cai em `array<string, mixed>`.
   Testes de unidade em `generator/lang_php_test.go`. A regeneração mexe só em 5 serviços PHP (os 3 acima, no shape do corpo; `BillingService`, `PartiesService` e `CasesService`, no cursor) e em 19 modelos PHP (`array_values`); as outras 10 pastas não mudam.
4. `a31eb4d` Publish only when the CI is green on the tag's commit: `ci.yml` ganhou `workflow_call`; `release.yml` ganhou o job `ci` (`uses: ./.github/workflows/ci.yml`) e `needs: ci` em `npm` e `pypi`. Nenhum nome de pacote, registry ou etapa de publicação mudou. Validado com `actionlint` (exit 0); o comportamento no GitHub só se prova com uma tag, que não foi criada.

Não corrigidos de propósito: Java e C# declaram a licença no manifesto (válido nos dois registries), sem copiar o arquivo para o pacote; Python, Rust e Dart levam testes (convenção do ecossistema).

## Defeitos encontrados e não corrigidos

1. **Ruby, Java, C#, Elixir, Dart e Rust ainda não rodaram na CI do GitHub.** Aqui passam, mas não nas versões mínimas (seção abaixo). Se um deles falhar na primeira execução real, será por diferença de versão que não pude reproduzir.
2. O texto do esquema de segurança do contrato (`kuaa_live_`) diverge do formato real das chaves de produção (`kuaa_<prefixo>_<segredo>`); defeito do app, não do SDK (veja o Resumo).
3. O `info.description` que o app serve junta um parágrafo novo em português ao texto antigo em inglês (a seção de autenticação, idempotência, erros e sandbox continua em inglês): o contrato fica em dois idiomas até o app unificar o texto.

## CI reproduzida localmente

Reproduzi, em ordem, o que `ci.yml` roda: `./check.sh` com `CHECK_DRIFT=1`, `SKIP_SWIFT=1` no job do Ubuntu, `mypy` e `phpstan` em pastas temporárias fora do repositório, e depois o job do macOS (`swift test` em `swift/` e `swift build` na raiz, que o `check.sh` faz sem `SKIP_SWIFT`). Resultado: exit 0, nenhum `SKIPPED`, `git status` limpo depois (o SDK regenerado é idêntico ao commitado, também numa segunda regeneração).

| Passo da CI | Versão da CI | Versão aqui | Provado? |
|---|---|---|---|
| Go | 1.26.6 | 1.26.6 | Sim, a mesma |
| Dart | 3.13.5 (fixa, por causa do `dart format`) | 3.13.5 | Sim, a mesma |
| Java | Temurin 17 | OpenJDK 17.0.18 (Maven 3.10.0; a CI usa o Maven do Ubuntu) | Sim; o POM compila com `release 11`, que o javac 17 impõe |
| Node | 24 | 26.11.1 | Quase: o mesmo mecanismo (Node roda `.ts`), versão mais nova |
| Python | 3.11 | 3.14.6 e 3.12.x para o `unittest` (7 testes, ok) | `mypy --strict --python-version 3.11` limpo e a gramática 3.11 aceita `src` e `tests` (`ast.parse(feature_version=(3, 11))`); o interpretador 3.11 não existe aqui |
| PHP | 8.1 | 8.5.8 | PHPStan nível 8 verde também com `phpVersion: 80100`; nenhum recurso de PHP 8.2+ no código (busca por `readonly class`, `json_validate`, `array_find` etc.); o `tests/run.php` só rodou no 8.5 |
| Ruby | 3.1 | 4.0.6 | **Não.** `required_ruby_version >= 3.1`; só há `net/http`, `openssl`, `json`, `uri`, `socket`, `securerandom` e `&.then`, nada que eu saiba ser posterior ao 3.1, mas não rodei |
| C# | SDK 8 e 10 | SDK 10.0.401 | Parcial: a biblioteca compila para `net8.0` e `net10.0` (no `pack` e no `test`); os testes só rodam no `net10.0` (runtime 8 ausente) |
| Elixir | 1.18 / OTP 27 | 1.20.4 / OTP 29 | **Não.** O código usa `JSON` (existe desde o Elixir 1.18, sobre o `:json` do OTP 27) e `mix.exs` pede `~> 1.18`; avisos de compilação (`--warnings-as-errors`) podem diferir entre 1.18 e 1.20 |
| Rust | `stable` | 1.98.1 | Parcial: `rust-version = 1.88` **não** foi provado (não há `rustup` com a 1.88); a CI usa o `stable` do momento, que pode trazer lints novos do clippy |
| Swift (macOS) | `macos-latest` (Xcode da imagem) | 6.3.3 | **Não** na versão do runner: `swift-tools-version: 6.0` exige Swift 6.0 ou mais; um Xcode mais velho pode rejeitar o que o 6.3.3 aceita |

Não deu para provar: Ruby 3.1, Elixir 1.18/OTP 27, PHP 8.1 em execução (só análise estática), Python 3.11 em execução, .NET 8 em execução, Rust 1.88, e o Swift do runner. O Colima/Docker desta máquina estava parado e não o liguei; com ele daria para rodar as imagens `ruby:3.1`, `elixir:1.18-otp-27`, `php:8.1-cli` e `python:3.11`. Nenhuma ação do GitHub foi executada, e `npm`/`pip` das etapas da CI (`npm install -g npm@latest`, `pip install mypy`) pegam o que o registry tiver no dia.

## Conferência do SDK contra a API atual

- Contrato real: gerado em 16/11/2026 do app `integrate/site` (`e913d9f`), por `tests.BootedWith` com `API_DOCS_ENABLED=true`, `APP_URL=https://kuaa.io` e `APP_NAME=KUAA`, lendo `/documentacao/openapi.json`, num teste temporário que não foi commitado, numa worktree própria do app (`task/oapi-sdk`). `aru view:build` rodou antes, porque os views gerados não estão no git.
- Comparação campo a campo (`openapi.json` do SDK em `1626347` contra o do app): sem caminho, operação, schema, propriedade, enum ou `required` acrescentado ou removido. Diferenças: título, resumo e descrição de `info`, descrição de `securitySchemes.apiKey`, `servers`, `x-kuaa-module` (sem `x-arandu-route-name`) e as descrições de `status` e `in_force` dos documentos (`erased`). Isso é tudo: nenhuma mudança de contrato inesperada.
- `party_id` das evidências: o contrato público não tem schema de evidência nem `party_id` em evidência; `party_id` aparece em documentos, sessões de captura e pedidos de captura, como antes. O campo das evidências é interno, como esperado.
- Consultas: o contrato já trazia `LookupSummary`, o `status` `regular`/`irregular`/`inconclusive`/`failed`, os motivos (inclusive `daily_limit_reached`), as respostas 402 e 429 (com `Retry-After`) e o corpo de erro `Problem`. Os erros do contrato são `{"error": {"code", "message", "fields"}}` em `application/json`, e não `application/problem+json`; os SDKs leem exatamente isso.
- Versão do contrato: o app serve `info.version` `1.0.0` (a constante `APIVersion`). O SDK segue `1.0.0`.
- Gerador em pasta limpa depois do sync e da regeneração: saída idêntica ao commitado, em `check.sh` e numa segunda execução.

## O que depende do Paulo

1. **Confirmar os nomes públicos** (regra `public-names-ask-first`). Hoje há dois conjuntos:

   | Registry | No repositório hoje (decisão de 18/10/2026, ADR-0008) | Proposto nesta rodada |
   |---|---|---|
   | npm | `@kuaa-io/sdk` | `@kuaa-io/sdk` |
   | PyPI | `kuaa-io-sdk` | `kuaa-sdk` |
   | crates.io | `kuaa-io-sdk` | `kuaa-sdk` |
   | RubyGems | `kuaa-io-sdk` | `kuaa-sdk` |
   | Hex | `kuaa_io_sdk` | `kuaa_sdk` |
   | pub.dev | `kuaa_io_sdk` | `kuaa_sdk` |
   | NuGet | `KuaaIo.Sdk` | `KuaaIo.Sdk` |
   | Packagist | `kuaa-io/sdk` | `kuaa-io/sdk` |
   | Maven | `io.kuaa:sdk` | `io.kuaa:sdk` |
   | Go / Swift | `github.com/kuaa-io/sdk/go` / `kuaa-io/sdk` | iguais |

   Se ele escolher `kuaa-sdk` e `kuaa_sdk`, a troca passa por: `pyproject_dot_toml.tmpl`, `Cargo_dot_toml.tmpl` (e o nome do crate em `use`/testes, hoje `kuaa_io_sdk`), `kuaa-io-sdk_dot_gemspec.tmpl` (nome do arquivo e do gem), `mix.exs.tmpl` (`app:`), `pubspec_dot_yaml.tmpl` e o arquivo `lib/kuaa_io_sdk.dart`, os READMEs (comandos de instalação), o `AGENTS.md` e a ADR-0008 do vault. Nada disso foi feito.
2. **Organizações e contas**: npm (`kuaa-io`), PyPI (organização `kuaa-io`), RubyGems, crates.io (time do GitHub dono do crate), Hex, NuGet (prefixo `KuaaIo`), Packagist, pub.dev (publisher verificado), Central Portal (namespace `io.kuaa` com DNS de `kuaa.io`).
3. **Login e 2FA**: tudo é digitado por ele; nenhuma credencial entra no repositório. Chave GPG para o Maven Central.
4. **Trusted publishing**: configurável para npm e PyPI no `release.yml` atual (hoje só esses dois). Para os demais, o `release.yml` diz que a publicação é à mão até configurar. Em vários registries a configuração exige que o pacote já exista: a primeira versão sai com login dele. O repositório `kuaa-io/sdk` não tem nenhum ambiente do GitHub configurado (o `release.yml` pede o ambiente `pypi`, que o GitHub cria na primeira execução).
5. **Criar `kuaa-io/sdk-php`** (público) para o Packagist, e autorizar `scripts/split-php.sh`.
6. **Autorizações de git**: merge desta branch em `develop` e `main`; push; tag `v0.3.0` e `go/v0.3.0` (a `0.3.0` leva a licença e o contrato final; a tag `go/v0.2.1` existente não tem LICENSE e tags não se reescrevem). Sem a licença no Go, pkg.go.dev não mostra a documentação.
7. **Decidir o conserto do texto `kuaa_live_`** no app (`routes/openapi.go`) e, se for o caso, ressincronizar o contrato (`go run ./cmd/sdkgen -sync <arquivo ou URL>`): só mudam descrições.
8. **Depois do merge e do push**, conferir no GitHub que a CI fica verde de verdade (é a primeira execução que alcança Ruby, Java, C#, Elixir, Dart e Rust) antes de criar a tag; se um deles falhar, o conserto sai no gerador, como o do PHP. Com a dependência já no `release.yml`, uma tag com a CI vermelha não publica npm nem PyPI.
