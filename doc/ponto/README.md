# Ponto

Regras da batida de ponto do Flowtime.

O colaborador aproxima a tag NFC de um leitor. O leitor (aparelho) envia a tag para a API, recebe o resultado e o mostra. Ao mesmo tempo, as telas de ponto abertas em `/` recebem o mesmo resultado por SSE. O aparelho que lê a tag nem sempre é o que mostra a tela, por isso as duas saídas levam os mesmos dados.

## Fluxo

1. O aparelho chama `POST /api/ponto/registrar/tag/{tag}` com o token dele.
2. A API confere o token, busca o colaborador pela tag e aplica as regras.
3. Se a batida for aceita, ela é gravada, o aparelho recebe 201 e as telas recebem o evento `entidade`, com os mesmos dados.
4. Se for recusada, nada é gravado, o aparelho recebe o erro e as telas recebem o evento `detail`, com a mesma mensagem.

## Aparelhos

- Os aparelhos ficam em `[[ponto.aparelhos]]` no `config.toml`, cada um com `nome` e `token`. Veja [doc/config](../config/README.md#pontoaparelhos).
- O aparelho envia o token no cabeçalho `Authorization: Bearer <token>`.
- Sem o cabeçalho, ou com um token que não está no `config.toml`, a resposta é 401 e as telas não recebem nada.
- O nome do aparelho é gravado em cada batida.

## Regras da batida

| Regra | Comportamento |
|---|---|
| Tag | Precisa estar cadastrada. Os espaços no início e no fim são removidos. Tag desconhecida: 404 "Tag não cadastrada". |
| Colaborador | Precisa estar ativo. Inativo: 400 "Colaborador inativo". |
| Data e hora | Sempre do servidor, no fuso de `[ponto] fuso`. O aparelho não envia horário. |
| Intervalo mínimo | Entre duas batidas do mesmo colaborador no mesmo dia, pelo menos `intervalo_minimo_minutos`. Antes disso: 400 "Aguarde N minuto(s) entre as batidas". Uma batida exatamente no limite é aceita. |
| Limite do dia | No máximo `max_batidas_dia` batidas por dia (até 6). Acima disso: 400 "Limite de N batidas no dia atingido". |
| Entrada e saída | As batidas do dia alternam entrada e saída, começando pela entrada: 1ª entrada, 2ª saída, 3ª entrada e assim por diante. |

- Duas batidas ao mesmo tempo do mesmo colaborador ficam em fila no banco: a segunda já vê a primeira e segue as regras acima.
- Uma batida gravada não é alterada. Ajustes do dia (status e observação) ficam no [relatório](../relatorio/README.md).

### Limite conhecido: turno depois da meia-noite

A batida pertence ao dia em que foi feita, no fuso do `config.toml`. Um turno que começa às 22h e termina às 6h fica dividido em dois dias: a entrada em um, a saída no outro. Na versão atual não há suporte a turno que passa da meia-noite.

## Resposta e eventos

### Batida aceita

O aparelho recebe 201 e as telas recebem o evento `entidade` com o mesmo JSON:

```json
{
  "nome": "Maria",
  "imagem": "data:image/jpeg;base64,/9j/4AAQ...",
  "tipo": "entrada",
  "data_hora": "22/12/2026 08:00:12"
}
```

| Campo | Conteúdo |
|---|---|
| `nome` | Nome do colaborador |
| `imagem` | Foto do colaborador em base64 (`data:image/jpeg;base64,...`), ou `/assets/default.svg` se ele não tiver foto |
| `tipo` | `entrada` ou `saida` |
| `data_hora` | Data e hora da batida, em `dd/mm/aaaa hh:mm:ss`, no fuso do `config.toml` |

### Batida recusada

O aparelho recebe o status do erro (400, 404 ou 500) e as telas recebem o evento `detail` com o mesmo JSON:

```json
{ "detail": "Aguarde 1 minuto(s) entre as batidas" }
```

Em erro interno, a mensagem é genérica ("Erro interno do servidor") e o detalhe vai só para o log do servidor.

### Eventos para as telas

- As telas se conectam em `GET /api/ponto/eventos` (SSE). A rota não exige login nem token: qualquer tela na rede recebe as batidas de todos os aparelhos, com nome e foto.
- Eventos: `entidade` (batida aceita), `detail` (batida recusada) e `clear` (limpa a tela).
- O servidor envia um ping a cada 30 segundos, e o navegador reconecta sozinho se a conexão cair.
- Ao desligar, o servidor fecha essas conexões na hora. Quando ele volta, as telas reconectam sozinhas.

## Rotas

| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `POST` | `/api/ponto/registrar/tag/{tag}` | Token do aparelho | Registra a batida |
| `GET` | `/api/ponto/eventos` | Aberta | Eventos das telas (SSE) |

Há um exemplo de requisição na coleção do Bruno, em [`doc/http/ponto`](../http/ponto).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/ponto/ponto.go`](../../internal/ponto/ponto.go) | Regra da próxima batida (intervalo e limite) |
| [`internal/ponto/service.go`](../../internal/ponto/service.go) | Registro da batida, na transação |
| [`internal/ponto/handler.go`](../../internal/ponto/handler.go) | Rotas HTTP e aviso às telas |
| [`internal/ponto/aparelho.go`](../../internal/ponto/aparelho.go) | Validação do token do aparelho |
| [`internal/ponto/eventos.go`](../../internal/ponto/eventos.go) | Envio dos eventos SSE |
| [`internal/ponto/repository.go`](../../internal/ponto/repository.go) | Acesso ao banco |
| [`internal/database/migrations/20261222150000_batida.sql`](../../internal/database/migrations/20261222150000_batida.sql) | Tabela de batidas |
| [`web/pages/ponto-tag.html`](../../web/pages/ponto-tag.html) | Tela de ponto |
| [`web/assets/ponto-sse.js`](../../web/assets/ponto-sse.js) | Recebimento dos eventos na tela |
