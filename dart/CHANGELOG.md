# Changelog

Todos os SDKs do KUAA saem com a mesma versão; as mudanças de cada uma também estão nas [releases de kuaa-io/sdk](https://github.com/kuaa-io/sdk/releases). Esta versão (0.3.0) foi gerada a partir do contrato da API 1.0.0.

## 0.3.0

- **Mudança de contrato nos webhooks**: a verificação lê só `X-KUAA-Delivery-Id`, `X-KUAA-Timestamp` e `X-KUAA-Signature`. Os nomes `X-Arandu-*` nunca foram publicados e não são mais aceitos; quem recebe webhooks passa a usar a função de verificação do SDK e não precisa mudar mais nada (a assinatura, a tolerância de 5 minutos e a rotação de segredos são as mesmas).
- Contrato sincronizado com a API final: título `API KUAA`, `servers` com `https://kuaa.io`, extensões `x-kuaa-*` no lugar de `x-arandu-*` e o status de documento `erased` (arquivo apagado a pedido do titular; `in_force` é falso). O contrato é servido em `/documentacao/openapi.json`.
- Os testes de todas as linguagens cobrem a consulta de CPF e de CNPJ (CPF só como texto, `Idempotency-Key`, `summary` e `status`), a resposta `inconclusive` (que não é erro e não deve bloquear o cadastro) e as recusas 401, 402 e 429 com `Retry-After`.
- Todos os pacotes levam o texto da licença MIT, e o arquivo do Composer deixa de levar `tests/`. O PHP gerado passa no PHPStan nível 8.

## 0.2.1

- As consultas de CPF e CNPJ abrem com o bloco `summary` (`LookupSummary`): numa pessoa, `name`, `birthDate`, `adult`, `alive`, `sanctioned` e `valid`; numa empresa, `name`, `openedAt`, `active`, `sanctioned` e `valid`. `valid` só é verdadeiro quando o `status` é `regular`.
- Cada consulta custa um crédito (`cost.credits`), mais um com `include: ['aml']`; a documentação do `product` do CNPJ diz que o padrão é `basic`.

## 0.2.0

- Consultas de CPF e CNPJ fora de um case: `lookups.person`, `lookups.business` e `lookups.get`, com `status` (`regular`, `irregular`, `inconclusive` ou `failed`), `reasons`, os dados, a origem de cada campo (`provenance`), a triagem nas listas do KUAA e o custo, com os créditos cobrados (`cost.credits`).
- Leitura do chip do documento (`caseChipChallenges.create`, `caseChipReads.create`) e disponibilidade dos engines (`health.get`).
- `handoff` nos links de captura.

## 0.1.0

- Primeira versão: cases, partes, sociedade e beneficiários finais, documentos, links de captura, envio de imagens, tags, webhooks, workflows, perfis de parte e créditos.
