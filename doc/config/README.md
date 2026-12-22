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

[sessao]
duracao_horas=24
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
| `shutdown_timeout` | número | Segundos que o servidor espera as requisições em andamento terminarem ao ser desligado. |

### `[sessao]`

| Campo | Tipo | Regra | O que faz |
|---|---|---|---|
| `duracao_horas` | número | Obrigatório, de 1 a 720 | Horas que o login vale. O mesmo valor define a validade do cookie e a checagem no servidor. Veja [doc/auth](../auth/README.md#sessão). |

Com `duracao_horas` ausente ou fora do intervalo, o servidor não sobe e informa o erro, por exemplo `config.toml [sessao]: duracao_horas deve estar entre 1 e 720`.

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`config.toml`](../../config.toml) | Configuração usada pelo projeto |
| [`internal/config/model.go`](../../internal/config/model.go) | Estrutura das seções e campos |
| [`internal/config/config.go`](../../internal/config/config.go) | Leitura e validação do arquivo |
