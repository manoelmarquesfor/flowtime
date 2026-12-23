# Relatório

Regras do relatório de ponto do Flowtime: a consulta das batidas por período e o ajuste de cada dia (status e observação).

## Permissões

| Ação | MASTER | ADMIN | USER |
|---|:---:|:---:|:---:|
| Consultar o relatório | ✅ | ✅ | ✅ |
| Ajustar status e observação de um dia | ✅ ¹ | ✅ ¹ | ❌ |
| Gerar preenchimento | ✅ | ✅ | ❌ |
| Exportar para Excel | ✅ | ✅ | ✅ |

¹ Só no dia que ainda não tem responsável ou de que ele mesmo é o responsável. Veja [Responsável pelo dia](#responsável-pelo-dia).

Na tela, o USER vê status e observação só para leitura, e o botão **Gerar Preenchimento** não aparece. A API recusa as ações dele com 403.

## Período

- Data inicial e final no formato `dd/mm/aaaa`. As duas entram no relatório.
- A data final não pode ser anterior à inicial.
- O período tem no máximo **32 dias**. Acima disso: 400 "O período pode ter no máximo 32 dias".
- Na tela, o calendário da data final não deixa passar desse limite.

## Linhas do relatório

- Cada dia do período gera uma linha para cada colaborador do filtro: um colaborador específico ou todos, ativos ou inativos.
- Os dias anteriores ao cadastro do colaborador não entram.
- As batidas do dia preenchem, na ordem, Entrada 1, Saída 1, Entrada 2, Saída 2, Entrada 3 e Saída 3, em `hh:mm:ss` e no fuso de `[ponto] fuso` do [`config.toml`](../config/README.md#ponto).
- Status e observação começam vazios e só mudam por um ajuste ou pelo **Gerar Preenchimento**.

### Status

| Status | Uso |
|---|---|
| `Normal` | Dia trabalhado normalmente |
| `Fim de semana` | Sábado ou domingo |
| `Feriado` | Data cadastrada em [Feriados](../feriado/README.md) |
| `Folga` | Folga combinada |
| `Falta` | Ausência sem justificativa |
| `Atestado` | Ausência com atestado |
| `Ferias` | Férias |

Qualquer outro valor é recusado com 400 "Status inválido".

## Horas

O relatório compara o tempo trabalhado em cada dia com a jornada do [`config.toml`](../config/README.md#pontojornada).

| Coluna | Conteúdo |
|---|---|
| Início turno e Fim turno | Turno do dia da semana. Vazio no dia sem jornada. |
| Trabalhadas | Soma dos pares de entrada e saída do dia |
| Extras | Tempo trabalhado além da jornada, com o percentual: `01:30 (50%)` |
| Faltantes | Tempo que faltou para completar a jornada |

### Regras

- **Jornada esperada:** fim menos início do turno, sem desconto de intervalo. Um almoço batido no ponto conta como hora a menos.
- **Segundos:** cada batida conta só até o minuto. Uma batida às 08:00:59 vale 08:00.
- **Tolerância:** uma diferença do dia de até `tolerancia_minutos`, para mais ou para menos, não conta. Passou da tolerância, conta a diferença inteira, como manda a Súmula 366 do TST: com tolerância de 10 minutos, 12 minutos a mais viram 12 minutos de extra.
- **Percentual:** domingo e feriado usam `percentual_extra_domingo_feriado`; os outros dias, inclusive o sábado, usam `percentual_extra`.
- **Dia sem jornada:** feriado (cadastrado ou com status `Feriado`) e dia da semana sem turno não têm jornada esperada. Tudo que for trabalhado é extra e nada é faltante.
- **Dia abonado:** com status `Folga`, `Ferias` ou `Atestado`, a jornada esperada é zero. O que for trabalhado é extra, com o percentual do dia.
- **Batida sem saída:** com número ímpar de batidas, o dia aparece como **Pendente** e nada é calculado.
- **Hoje e futuro:** dia futuro e hoje sem batidas mostram só o turno. Hoje com batidas já é calculado com o que foi batido até agora.
- Na tela, mudar o status de um dia recalcula as horas daquela linha.

O cálculo não inclui adicional noturno nem limite de horas extras por dia. Valores em dinheiro ficam fora: o relatório mostra só as horas e o percentual.

## Ajuste do dia

- O ajuste grava o status e a observação de um colaborador em um dia.
- O dia não pode ser anterior ao cadastro do colaborador: 400 "Data anterior ao cadastro do colaborador".
- A observação tem até 500 caracteres. Os espaços no início e no fim são removidos.
- Texto vazio vale como "sem valor": limpar o campo apaga o valor.
- Na tela, o status salva ao mudar, e a observação salva ao parar de digitar ou ao sair do campo.

### Responsável pelo dia

- Quem preenche o dia primeiro, por um ajuste ou pelo **Gerar Preenchimento**, vira o responsável por ele.
- **Só o responsável altera o dia**, e isso vale também para o MASTER. Os outros recebem 422 "Dia preenchido por Fulano: somente esse usuário pode alterar".
- Exceção: se o responsável estiver **inativo**, o MASTER pode alterar o dia, para ele não ficar travado. O responsável continua o mesmo, e a auditoria registra que a alteração foi do MASTER. Se o responsável for reativado, volta a ser o único que altera. Essa exceção vale só para o ajuste, não para o **Gerar Preenchimento**.
- Limpar status e observação não libera o dia: a linha continua com o mesmo responsável.
- Na tela, o dia de outro responsável aparece travado, e a dica da célula mostra "Preenchido por Fulano", ou "Preenchido por Fulano (inativo)".

### Alterado

- Um dia está **alterado** quando, depois de preenchido, teve o status ou a observação mudados.
- A API devolve o campo `alterado` em cada linha do relatório e na resposta do ajuste.
- Na tela, o dia alterado mostra o ícone ✎ ao lado do status, com o tooltip "Alterado".

## Gerar preenchimento

Grava o status dos dias do período que ainda não têm responsável:

| Situação do dia | Status gravado |
|---|---|
| Feriado cadastrado | `Feriado` |
| Sábado ou domingo | `Fim de semana` |
| Dia útil que já passou, sem batida | `Falta` |
| Hoje ou dia útil futuro, sem batida | Nada |
| Dia com batida | Nada |

- A ordem de prioridade é a da tabela: um feriado no sábado fica como `Feriado`.
- Dia que já tem responsável não muda, nem mesmo se estiver com o status vazio.
- Só os colaboradores **ativos** entram. Pedir o preenchimento de um colaborador inativo retorna 400 "Colaborador inativo".
- Os dias anteriores ao cadastro do colaborador ficam de fora.
- Quem gerou o preenchimento é o responsável pelos dias gravados.
- Rodar de novo no mesmo período não muda nada. A resposta diz quantos dias foram gravados: `{"detail": "5 dia(s) preenchido(s)", "preenchidos": 5}`.

## Auditoria

Cada mudança em um dia fica registrada na tabela `ponto_ajuste`:

| Campo | Conteúdo |
|---|---|
| `colaborador_id` e `data` | O dia alterado |
| `usuario_id` | Quem fez a mudança |
| `acao` | `ajuste` (pela tela ou pela API) ou `preenchimento` (pelo Gerar Preenchimento) |
| `status_anterior` e `observacao_anterior` | Valores antes da mudança. Vazios no primeiro preenchimento. |
| `status_novo` e `observacao_novo` | Valores depois da mudança |
| `dt_alteracao` | Data e hora da mudança, no fuso do `config.toml` |

- Salvar os mesmos valores que já estavam gravados não gera registro.
- Ajustes recusados não entram na auditoria.
- O histórico ainda não aparece na tela.
- Usuário que aparece como responsável ou na auditoria não pode ser excluído, só inativado. Veja [doc/usuario](../usuario/README.md#exclusão).

## Excel

O botão **Baixar Excel** exporta o que está no filtro (período, colaborador e ativos) num arquivo `relatorio_ponto_AAAAMMDD_HHMMSS.xlsx`. O botão só fica clicável depois de uma consulta com registros.

### Layout

A aba `Relatório` tem um bloco por colaborador, com duas linhas em branco entre um bloco e outro:

1. **Cabeçalho:** nome, setor e a tolerância em minutos, que vem do `config.toml`.
2. **Totais:** `TOTAL CH` (soma da jornada esperada) e a soma de cada coluna de horas.
3. **Títulos** em três linhas: DATA, SEMANA, STATUS, CH/DIA, os três pares de entrada e saída, TOTAL HORA/DIA, Rendimentos (HE com os dois percentuais do config), Descontos (ATRASO e FALTA) e OBS.
4. **Um dia por linha.**

| Coluna | Conteúdo |
|---|---|
| CH/DIA | Jornada esperada do dia |
| TOTAL HORA/DIA | Soma dos pares de entrada e saída, ou `Pendente` quando falta uma saída |
| HE `percentual_extra`% | Hora extra fora do domingo e do feriado |
| HE `percentual_extra_domingo_feriado`% | Hora extra no domingo e no feriado |
| ATRASO | Horas faltantes num dia em que houve trabalho |
| FALTA | Horas faltantes num dia sem nenhuma batida |
| OBS | Observação do dia, ou o nome do feriado quando não há observação |

Na planilha, as horas faltantes da tela aparecem separadas em ATRASO e FALTA.

### Fórmulas

- As colunas calculadas (CH/DIA, TOTAL HORA/DIA, HE, ATRASO, FALTA e os totais) são **fórmulas**, com as mesmas regras da seção [Horas](#horas). Corrigir uma batida, o status ou a tolerância na planilha refaz as contas.
- O status tem uma lista de opções. Trocar para `Folga`, `Ferias`, `Atestado` ou `Feriado` zera a jornada do dia.
- Hoje e os dias futuros seguem `TODAY()`: a mesma planilha aberta dias depois calcula os dias que já passaram.
- Nome, setor e observação são gravados como **texto**. Uma observação que começa com `=`, `+`, `-` ou `@` não vira fórmula.
- Valores em zero ficam em branco, para destacar o que tem valor.
- Na impressão, a folha fica deitada e as colunas cabem na largura da página.

Período sem nenhum registro retorna 400 "Nenhum registro no período para exportar".

## Resposta

Cada linha do relatório:

```json
{
  "colaborador": { "id": "9e0ec4e5-b64e-478f-87d6-27a2a1e8c6c5", "nome": "Maria" },
  "data": "2026-12-21",
  "dia_semana": "segunda-feira",
  "status": "Atestado",
  "observacao": "Consulta médica",
  "responsavel": { "id": "439b7929-1906-44bb-b8af-158a7dd5d6de", "nome": "Administrador", "ativo": true },
  "alterado": true,
  "entrada1": "08:00:12",
  "saida1": "12:00:00",
  "entrada2": "13:00:00",
  "saida2": "17:30:45",
  "entrada3": null,
  "saida3": null,
  "turno_inicio": null,
  "turno_fim": null,
  "horas_trabalhadas": "08:30",
  "horas_extras": "08:30",
  "percentual_extra": 50,
  "horas_faltantes": null,
  "pendente": false
}
```

- `status`, `observacao` e `responsavel` vêm `null` no dia que ninguém preencheu.
- Os campos de horas vêm `null` quando não se aplicam ao dia; `percentual_extra` só vem com `horas_extras`.
- No exemplo, o dia tem `Atestado`: a jornada esperada é zero, e as 8h30 trabalhadas são extras.
- Período sem nenhuma linha retorna `[]`.

## Rotas

Todas exigem login.

| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/relatorios/colaboradores?ativo=` | Todos | Id e nome dos colaboradores, para o filtro da tela |
| `GET` | `/api/relatorios/periodo?data_inicio=&data_fim=&ativo=` | Todos | Relatório de todos os colaboradores ativos ou inativos |
| `GET` | `/api/relatorios/periodo/colaborador/{id}?data_inicio=&data_fim=` | Todos | Relatório de um colaborador |
| `GET` | as duas rotas acima com `&output=excel` | Todos | A mesma consulta em planilha `.xlsx` |
| `PUT` | `/api/relatorios/dia/{colaboradorId}/{data}` | ADMIN e MASTER | Ajusta status e observação do dia (`data` em `AAAA-MM-DD`) |
| `PUT` | `/api/relatorios/gerar-preenchimento?data_inicio=&data_fim=&colaborador=` | ADMIN e MASTER | Gera o preenchimento. `colaborador` é opcional. |

- `ativo` aceita `true` ou `false`. Sem ele, vale `true`.
- Corpo do ajuste: `{"status": "Atestado", "observacao": "Consulta médica"}`.

Há exemplos de requisição na coleção do Bruno, em [`doc/http/relatorio`](../http/relatorio).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/relatorio/relatorio.go`](../../internal/relatorio/relatorio.go) | Período, dias, status e regra do preenchimento |
| [`internal/relatorio/horas.go`](../../internal/relatorio/horas.go) | Cálculo das horas trabalhadas, extras e faltantes |
| [`internal/relatorio/excel.go`](../../internal/relatorio/excel.go) | Planilha do Excel, com as fórmulas |
| [`internal/relatorio/service.go`](../../internal/relatorio/service.go) | Montagem do relatório, ajuste com a regra do responsável e preenchimento |
| [`internal/relatorio/handler.go`](../../internal/relatorio/handler.go) | Rotas HTTP |
| [`internal/relatorio/repository.go`](../../internal/relatorio/repository.go) | Acesso ao banco e gravação da auditoria |
| [`internal/database/migrations/20261222160000_ponto_dia.sql`](../../internal/database/migrations/20261222160000_ponto_dia.sql) | Tabelas `ponto_dia` e `ponto_ajuste` |
| [`web/pages/relatorio.html`](../../web/pages/relatorio.html) | Tela do relatório |
