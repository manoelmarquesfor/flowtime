# Configuração

O Flowtime lê as configurações do arquivo `config.toml`.

## Onde fica

- **Local:** na raiz do projeto. O servidor procura o arquivo na pasta de onde é executado, então rode `make app` (ou o binário) a partir da raiz.
- **Container:** o `Dockerfile` copia o arquivo para `/app/config.toml` ao montar a imagem. Depois de alterar o arquivo, monte a imagem de novo (`make deploy`) para a mudança valer no container.

Sem o arquivo, ou com o arquivo mal formatado, o servidor não sobe e mostra `falha ao carregar o arquivo de configuração`.

## Exemplo

```toml
[database]
name="flowtime.db"

[server]
port=8000
shutdown_timeout=2
login_tentativas_por_minuto_email=5
login_tentativas_por_minuto_ip=20

[sessao]
duracao_horas=24
cookie_seguro=false

[ponto]
fuso="America/Fortaleza"
intervalo_minimo_minutos=1
max_batidas_dia=6

[[ponto.aparelhos]]
nome="Leitor da entrada"
token="troque-este-token-do-aparelho"

[ponto.jornada]
tolerancia_minutos=10
percentual_extra=50
percentual_extra_domingo_feriado=100

[ponto.jornada.seg]
inicio="08:00"
fim="17:00"

[ponto.jornada.ter]
inicio="08:00"
fim="17:00"

[ponto.jornada.qua]
inicio="08:00"
fim="17:00"

[ponto.jornada.qui]
inicio="08:00"
fim="17:00"

[ponto.jornada.sex]
inicio="08:00"
fim="17:00"
```

## Campos

### `[database]`

| Campo | Tipo | O que faz |
|---|---|---|
| `name` | texto | Nome do arquivo do banco SQLite, criado dentro da pasta `data/`. Trocar o nome faz o servidor criar um banco novo, vazio. |

### `[server]`

| Campo | Tipo | O que faz |
|---|---|---|
| `port` | número | Porta HTTP do servidor. O healthcheck do container lê a mesma porta. No container, ajuste também o mapeamento `ports` do `compose.yml`, que hoje é `8000:8000`. |
| `shutdown_timeout` | número | Segundos que o servidor espera, no máximo, as requisições em andamento terminarem ao ser desligado. Sem requisições em andamento, ele desliga na hora. As conexões das telas de ponto (SSE) são fechadas logo no início, para não segurar o desligamento. |
| `login_tentativas_por_minuto_email` | número | Obrigatório, no mínimo 1. Tentativas de login por minuto para o mesmo email, vindas de qualquer IP. Veja [doc/auth](../auth/README.md#limite-de-tentativas). |
| `login_tentativas_por_minuto_ip` | número | Obrigatório, no mínimo 1. Tentativas de login por minuto vindas do mesmo IP, com qualquer email. |

Com `login_tentativas_por_minuto_email` ou `login_tentativas_por_minuto_ip` ausente ou menor que 1, o servidor não sobe e informa o erro, por exemplo `config.toml [server]: login_tentativas_por_minuto_email deve ser no mínimo 1`.

### `[sessao]`

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `duracao_horas` | número | Obrigatório, de 1 a 720 | Horas que o login vale. O mesmo valor define a validade do cookie e a checagem no servidor. Veja [doc/auth](../auth/README.md#sessão). |
| `cookie_seguro` | `true` ou `false` | Opcional, padrão `false` | Liga o atributo `Secure` do cookie de sessão: o navegador só envia o cookie por HTTPS. Ligue quando o sistema estiver atrás de HTTPS. Com `true` e acesso por HTTP, o login não funciona, porque o navegador não guarda o cookie. |

Com `duracao_horas` ausente ou fora do intervalo, o servidor não sobe e informa o erro, por exemplo `config.toml [sessao]: duracao_horas deve estar entre 1 e 720`.

### `[ponto]`

Regras da batida de ponto. Veja [doc/ponto](../ponto/README.md).

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `fuso` | texto | Obrigatório, um fuso que existe, como `America/Fortaleza` | Fuso usado para a data e a hora da batida. A hora vem sempre do servidor, nunca do aparelho. |
| `intervalo_minimo_minutos` | número | Obrigatório, no mínimo 1 | Tempo mínimo entre duas batidas do mesmo colaborador. Não dá para desligar a regra. |
| `max_batidas_dia` | número | Obrigatório, de 1 a 6 | Quantas batidas o colaborador pode fazer por dia. O máximo é 6 porque o relatório mostra até três pares de entrada e saída. |

### `[[ponto.aparelhos]]`

Leitores de tag autorizados a registrar ponto. Repita o bloco para cada aparelho; precisa haver pelo menos um.

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `nome` | texto | Obrigatório, até 50 caracteres, sem repetir | Nome do aparelho, gravado em cada batida que ele registrar |
| `token` | texto | Obrigatório, no mínimo 16 caracteres, sem repetir | Senha do aparelho. Ele a envia no cabeçalho `Authorization: Bearer <token>` |

> **Importante:** o token do `config.toml` versionado é um exemplo público. Antes de usar, troque por um valor aleatório em cada aparelho, por exemplo com `openssl rand -hex 24`, e não suba o arquivo com os tokens reais para um repositório público. Enquanto o token de exemplo estiver em uso, o servidor avisa no log.

Os espaços no início e no fim de `nome` e `token` são removidos antes da validação. Com qualquer campo de `[ponto]` inválido, o servidor não sobe e informa o erro, por exemplo `config.toml [ponto]: max_batidas_dia deve estar entre 1 e 6`.

### `[ponto.jornada]`

Regras do cálculo de horas do relatório. Veja [doc/relatorio](../relatorio/README.md#horas).

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `tolerancia_minutos` | número | Obrigatório, de 0 a 10 | Diferença do dia, para mais ou para menos, que não conta como hora extra nem como falta. O máximo é o da CLT (art. 58, §1º). |
| `percentual_extra` | número | Obrigatório, no mínimo 50 | Adicional da hora extra nos dias que não são domingo nem feriado. 50% é o mínimo da Constituição; convenções coletivas podem pedir mais. |
| `percentual_extra_domingo_feriado` | número | Obrigatório, no mínimo 100 | Adicional da hora extra no domingo e no feriado, que a CLT paga em dobro. |

### `[ponto.jornada.<dia>]`

Turno de cada dia da semana. Os dias são `seg`, `ter`, `qua`, `qui`, `sex`, `sab` e `dom`. Cadastre só os dias que têm jornada, com pelo menos um.

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `inicio` | texto | Obrigatório, `hh:mm` | Hora em que o turno começa |
| `fim` | texto | Obrigatório, `hh:mm`, depois do `inicio` | Hora em que o turno termina |

- A jornada esperada no dia é `fim` menos `inicio`, sem desconto de intervalo. De 08:00 às 17:00 são 9 horas: um almoço batido no ponto conta como hora a menos.
- O turno não pode passar da meia-noite, porque a batida pertence ao dia em que foi feita.
- Dia sem bloco não tem jornada: tudo que for trabalhado nele é hora extra.
- Sem `[ponto.jornada]` ou com algum campo inválido, o servidor não sobe e informa o erro, por exemplo `config.toml [ponto]: jornada: seg: fim deve ser depois do inicio, no mesmo dia`.

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`config.toml`](../../config.toml) | Configuração usada pelo projeto |
| [`internal/config/model.go`](../../internal/config/model.go) | Estrutura das seções e campos |
| [`internal/config/config.go`](../../internal/config/config.go) | Leitura e validação do arquivo |
