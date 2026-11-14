# Prontidão de publicação dos SDKs (0.2.1)

Relatório de 14/11/2026, medido na worktree `task/publish-readiness` (parte de `develop` em `7c462f2`, versão `0.2.1`). Nada foi publicado: sem `npm publish`, `twine upload`, `cargo publish`, `gem push`, `mix hex.publish`, `nuget push`, `mvn deploy`, tag, push, e nenhuma conta, organização ou repositório foi criado em registry algum. O que tocou a rede foi só leitura (baixar dependências, `gh run view`, `go list -m`, `pub publish --dry-run`).

Este documento não substitui o `AGENTS.md`: ele registra o estado medido e o que falta para publicar.

## Resumo

- Os 11 SDKs passam no gate local da própria linguagem (exit 0), contra o dublê de HTTP e os vetores de webhook do repositório. O gerador regenera exatamente o que está commitado (deriva zero).
- O SDK está em dia com o contrato: as três rotas `POST /v1/lookups/person`, `POST /v1/lookups/business` e `GET /v1/lookups/{id}` estão no `openapi.json`, o bloco `summary` existe como `LookupSummary` e o conjunto de 33 operações do `openapi.json` é idêntico ao das rotas `api.*` do `kuaa.io` em `develop` (`add03ea`). O corpo exato do schema do app não foi comparado, porque exigiria subir o app; só as operações e os campos do `summary` foram conferidos contra o código de `routes/lookups.go`.
- **A CI do GitHub estava vermelha desde o primeiro commit** (três execuções, todas `failure`), por causa do PHPStan nível 8 (38 erros). O emissor PHP foi corrigido (`f4644ab`): o PHPStan nível 8 passa sem erros, e `./check.sh` com `CHECK_DRIFT=1` termina com exit 0 nos 11 idiomas, sem nenhum `SKIPPED`. Só uma execução real no GitHub confirma o verde: ela ainda não aconteceu, porque nada foi enviado. Ruby, Java, C#, Elixir, Dart e Rust nunca foram exercitados pela CI; passam aqui com toolchains mais novos que os mínimos da CI (seção "CI reproduzida localmente").
- **O release agora depende da CI**: `release.yml` chama o `ci.yml` no commit da tag e os jobs `npm` e `pypi` têm `needs: ci` (`a31eb4d`).
- Um defeito de empacotamento real foi corrigido em dois commits: nenhum pacote levava o texto da licença MIT (só o Dart), e o arquivo do Composer levava `tests/`.
- **Conflito de nomes a decidir por Paulo**: o repositório (manifestos, READMEs, `AGENTS.md`, ADR-0008, decisão de 18/10/2026) usa `kuaa-io-sdk` e `kuaa_io_sdk`; os nomes propostos para esta rodada são `kuaa-sdk` e `kuaa_sdk`. Nenhum nome foi alterado.

## Tabela por linguagem

Versões das ferramentas nesta máquina: Go 1.26.6, Node 26.11.1 (npm 11.20.0), Python 3.14.6, PHP 8.5.8 (Composer 2.10.2), Ruby 4.0.6, JDK 17.0.18 (Maven 3.10.0), .NET 10.0.401, Elixir com OTP 29, Dart 3.13.5, Rust/cargo 1.98.1, Swift 6.3.3. Todas existem; nenhuma faltou. `mypy` e `phpstan` não estavam instalados: instalei em pasta temporária (`mypy` 2.4.1 em venv, `phpstan` 2.3.5 via Composer) fora do repositório.

| Linguagem | Gate local (exit) | Empacotamento local (sem enviar) | Problemas | Falta do Paulo |
|---|---|---|---|---|
| Go | `go vet` + `go test`: 0 (1 pacote ok) | Tag anotada `go/v0.2.1` já existe em `7c462f2`, na origem. `go list -m github.com/kuaa-io/sdk/go@v0.2.1` resolve pelo proxy. O módulo publicado **não tem LICENSE** (corrigido nesta branch; vale só numa tag nova) | pkg.go.dev não exibe documentação de módulo sem licença reconhecida; a `go/v0.2.1` atual está nessa situação | Decidir: retag/nova versão `go/v0.2.2` com a licença (não se reescreve tag). Nenhuma conta necessária |
| TypeScript | `tsc --noEmit` + `node --test`: 0 (7 testes) | `npm run build` + `npm pack --dry-run`: 21 arquivos, 26,7 kB: `dist/`, `package.json`, `README.md`, `LICENSE`; sem `src`, testes ou lockfile | Sem problema de conteúdo. `homepage` é `https://kuaa.io` e `repository` aponta para `git+https://github.com/kuaa-io/sdk.git` com `directory: typescript`. Primeira publicação com trusted publishing: o npm só permite configurar o publicador confiável de um pacote que já existe, então a primeira versão normalmente sai à mão | Confirmar o nome `@kuaa-io/sdk`; criar a organização `kuaa-io` no npm; login e 2FA; decidir como sai a primeira versão e depois configurar o trusted publishing (workflow `release.yml`, job `npm`) |
| Python | `unittest`: 0 (7 testes); `mypy --strict --python-version 3.11`: sem erros (mypy 2.4.1, instalado em pasta temporária) | `python -m build` em cópia temporária: wheel e sdist; `twine check`: PASSED nos dois. Wheel: só `kuaa/` + `py.typed` + metadados + licença. sdist leva `tests/` e `webhook-vectors.json` (vetores sintéticos), `.gitignore` | Nome do repositório (`kuaa-io-sdk`) difere do proposto (`kuaa-sdk`). Metadados corretos (`Repository = https://github.com/kuaa-io/sdk`, `License-Expression: MIT`, versão 0.2.1) | Confirmar o nome (`kuaa-io-sdk` do repositório ou `kuaa-sdk` proposto); organização no PyPI; login e 2FA; trusted publishing: pode ser "pending publisher" (workflow `release.yml`, ambiente `pypi`, que o GitHub cria na primeira execução) |
| PHP | `php tests/run.php`: 0 (8 testes). PHPStan nível 8 (2.3.5): exit 0, sem erros (era exit 1 com 38; também verde com `phpVersion: 80100`, o 8.1 da CI) | `composer validate --strict`: válido. `composer archive`: 100 arquivos antes (levava `tests/`), agora só `src/`, `LICENSE`, `README.md`, `composer.json` | Pacote Packagist exige o repositório `kuaa-io/sdk-php`, que **não existe** (consultado no GitHub). `composer.json` não tem `version` (correto: vem da tag). O código usa `ctype_digit` sem declarar `ext-ctype` no `composer.json` (a extensão vem em toda instalação comum do PHP) | Autorizar a criação de `kuaa-io/sdk-php` (público) e o `scripts/split-php.sh`; conta e organização no Packagist; webhook de atualização do GitHub; confirmar `kuaa-io/sdk` |
| Ruby | `ruby -w` minitest: 0 (8 testes, 67 asserções, sem warnings) | `gem build`: gem `kuaa-io-sdk-0.2.1.gem` com `lib/**`, `README.md` e agora `LICENSE`. `spec.authors = ["KUAA"]`, `rubygems_mfa_required = true` | Nome do gem (`kuaa-io-sdk`) difere do proposto. Gate rodado no Ruby 4.0.6, mínimo declarado 3.1 | Confirmar o nome; conta no RubyGems; 2FA obrigatório (o gemspec exige MFA); trusted publishing do RubyGems exige o gem já existir (primeira versão à mão) |
| Java | `mvn -q -B verify`: 0 (8 testes JUnit, `-Xlint:all -Werror`) | `mvn -B -Prelease -Dgpg.skip=true package` em cópia temporária: `sdk-0.2.1.jar`, `-sources.jar`, `-javadoc.jar`; o jar só tem `io/kuaa/sdk/*.class` e `pom.xml`; sem testes. Perfil `release` usa GPG e `central-publishing-maven-plugin` | O jar não leva o texto da licença (o POM declara MIT; o Central aceita). Nada rodou com assinatura real | Conta no Central Portal; verificar o namespace `io.kuaa` (prova de posse do domínio `kuaa.io`, normalmente um registro TXT de DNS); chave GPG e token do Central em `settings.xml` (fora do repositório); confirmar `io.kuaa:sdk` |
| C# | `dotnet test`: 0 (8 testes, net10.0; warnings como erro) | `dotnet pack -c Release` em cópia temporária: `.nupkg` com `lib/net8.0` e `lib/net10.0` (dll + xml de documentação), `README.md`, nuspec `license=MIT`, `repository=https://github.com/kuaa-io/sdk`; mais `.snupkg`. Sem dependências | `projectUrl` é `https://kuaa.io` (o repositório está no campo `repository`). O pacote não leva o arquivo de licença (usa a expressão `MIT`, aceita pelo NuGet). O gate rodou só no net10.0 desta máquina; o net8.0 compilou no `pack` | Conta Microsoft/NuGet; reservar o prefixo `KuaaIo`; chave de API (ou trusted publishing do NuGet); confirmar `KuaaIo.Sdk` |
| Elixir | `mix compile --warnings-as-errors` + `mix test --warnings-as-errors`: 0 (8 testes) | `mix hex.build` em cópia temporária: `lib/`, `mix.exs`, `README.md`, `LICENSE`, `.formatter.exs`; licença MIT; link para o repositório | O app OTP é `:kuaa_io_sdk` e o módulo é `Kuaa`: se o nome mudar para `kuaa_sdk`, muda `app:` também. Rodado no OTP 29, a CI usa 1.18/OTP 27 | Confirmar o nome (`kuaa_io_sdk` ou `kuaa_sdk`); conta e organização no Hex; login e 2FA |
| Dart | `dart format` + `dart analyze --fatal-infos` + `dart test`: 0 (9 testes) | `dart pub publish --dry-run`: 0 avisos; 44 kB com `LICENSE`, `CHANGELOG.md`, `example/`, `lib/`, `test/` | O pacote publica `test/` (o pub.dev aceita). Nome do pacote e da biblioteca (`kuaa_io_sdk.dart`) seguem o repositório | Confirmar o nome (`kuaa_io_sdk` ou `kuaa_sdk`); publisher verificado no pub.dev (domínio `kuaa.io`) ou conta pessoal; login Google; pub.dev tem trusted publishing por GitHub Actions, a configurar depois da primeira versão |
| Rust | `cargo fmt --check` + `clippy -D warnings` + `cargo test`: 0 (testes de integração e doctest ok) | `cargo package --allow-dirty` em cópia temporária: empacota e **compila o crate extraído** sem avisos; arquivos: `Cargo.toml`, `README.md`, `LICENSE`, `src/*`, `tests/*`. `rust-version = 1.88` | O crate leva `tests/` e os vetores de webhook (prática comum em crates; sem segredos). Nome (`kuaa-io-sdk`) difere do proposto. crates.io não tem organização: o dono é um time do GitHub da organização | Confirmar o nome (`kuaa-io-sdk` ou `kuaa-sdk`); conta crates.io via GitHub; token ou trusted publishing; criar o time `kuaa-io` no GitHub para ser dono do crate |
| Swift | `swift test` em `swift/`: 0 (9 testes); `swift build` na raiz: 0 | Não há empacotamento: o SwiftPM lê o `Package.swift` da raiz e a tag. Tag `v0.2.1` **ainda não existe** (existe só `go/v0.2.1`) | `Package.swift` da raiz é escrito à mão e precisa ficar igual ao `swift/Package.swift`, exceto pelos caminhos (conferido: igual). O Swift 6.3.3 desta máquina compila; CI do macOS usa `macos-latest` | Autorizar a tag `v0.2.1` (também dispara o `release.yml`: npm e PyPI) e o push; nenhuma conta é necessária. A tag deve vir depois do merge desta branch, para o SwiftPM já levar o `LICENSE` |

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
2. A constante `APIVersion = "1.0.0"` do SDK e o `info.version` do `openapi.json` são `1.0.0`. Se o swagger do app passa a ser `0.9.0`, o SDK precisa ser regenerado (`go run ./cmd/sdkgen -sync <url>`) e a versão do contrato conferida: isso é responsabilidade do relatório do outro agente; aqui só está registrado que o repositório hoje diz `1.0.0`.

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

- Gerador em pasta limpa (`go run ./cmd/sdkgen` sobre o `openapi.json` do repositório): saída idêntica ao commitado; sem diferença em nenhuma das 11 pastas, em `testdata/` ou em `Package.swift`.
- `openapi.json` do repositório: OpenAPI 3.1.0, `info.version` 1.0.0, 26 caminhos, 33 operações, incluindo `POST /v1/lookups/person`, `POST /v1/lookups/business` e `GET /v1/lookups/{id}`.
- Rotas `api.*` do `kuaa.io` em `develop` (`routes/*.go`, 33 chamadas `api.Action`): o mesmo conjunto de método e caminho, sem sobra de nenhum dos lados.
- Bloco `summary`: o SDK Go tem `Lookup.Summary *LookupSummary` com `name`, `birth_date`, `adult`, `alive`, `opened_at`, `active`, `sanctioned`, `valid`, os mesmos campos que `routes/lookups.go` descreve para pessoa e empresa.
- Limite: não subi o app para comparar o JSON servido; se o contrato do OpenAPI mudar (swagger v0.9.0), o relatório do outro agente diz.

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
6. **Autorizações de git**: merge desta branch em `develop` e `main`; push; tag `v0.2.1` (ou nova versão: `0.2.2` leva a licença; a tag `go/v0.2.1` existente não tem LICENSE e tags não se reescrevem). Sem a licença no Go, pkg.go.dev não mostra a documentação.
7. **Depois do merge e do push**, conferir no GitHub que a CI fica verde de verdade (é a primeira execução que alcança Ruby, Java, C#, Elixir, Dart e Rust) antes de criar a tag; se um deles falhar, o conserto sai no gerador, como o do PHP. Com a dependência já no `release.yml`, uma tag com a CI vermelha não publica npm nem PyPI.
