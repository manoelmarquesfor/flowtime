# Flowtime

[![ci](https://github.com/manoelmarquesfor/flowtime/actions/workflows/ci.yml/badge.svg)](https://github.com/manoelmarquesfor/flowtime/actions/workflows/ci.yml)
[![licença: MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-blue.svg)](LICENSE)

Controle interno de jornada para empresas pequenas: o colaborador bate o ponto aproximando uma tag NFC de um leitor, e o administrador acompanha as batidas, ajusta os dias e exporta o relatório de horas para o Excel.

Tudo roda em um único binário em Go, com o banco SQLite em um arquivo e as telas web servidas pelo próprio servidor.

> O Flowtime é um controle interno. Ele não é um registrador de ponto eletrônico (REP) certificado e não foi avaliado contra a legislação de ponto eletrônico.

## O que faz

- **Batida por tag NFC:** cada leitor tem um token próprio. A tela de ponto mostra o nome e a foto de quem bateu, em tempo real.
- **Regras da batida no `config.toml`:** intervalo mínimo entre batidas, máximo de batidas por dia e fuso horário.
- **Relatório de ponto:** por período de até 32 dias, com ajuste de status e observação, preenchimento automático dos dias e auditoria de toda alteração.
- **Cálculo de horas:** jornada por dia da semana, horas extras de 50% e 100% (domingos e feriados), horas faltantes e tolerância.
- **Excel:** o relatório sai com fórmulas, então a planilha recalcula sozinha ao ser editada.
- **Usuários com perfis:** MASTER, ADMIN e USER, com sessão por cookie, uma sessão por usuário e limite de tentativas de login.
- **Cadastros:** colaboradores (com foto) e feriados.

## Como rodar

Com Docker:

```bash
make deploy
```

Sem Docker, com Go 1.27 ou mais novo:

```bash
make app
```

Depois, abra:

- <http://localhost:8000/>: tela de ponto, com o botão **Entrar** para a administração;
- <http://localhost:8000/menu>: administração (exige login).

### Primeiro acesso

O banco é criado na primeira execução com um usuário MASTER:

| E-mail | Senha |
|---|---|
| `admin@admin.com` | `ncy6rqy3APM@fxf4ryv` |

> **Importante:** essa senha é pública. Logo após subir o sistema, entre com esse usuário e troque a senha em **Perfil**, no menu.

### Configuração

Tudo fica no `config.toml`, na raiz do projeto: porta, sessão, limites de login, aparelhos de ponto, jornada e percentuais de hora extra. Os campos e as regras estão em [doc/config](doc/config/README.md).

> **Importante:** o token do aparelho de ponto no `config.toml` é um exemplo público. Troque por um valor aleatório antes de usar, como explicado em [doc/config](doc/config/README.md#pontoaparelhos).

### Outros comandos

| Comando | O que faz |
|---|---|
| `make help` | Lista os comandos |
| `make test` | Roda os testes |
| `make linter` | Roda o golangci-lint (v2) |
| `make vulncheck` | Procura vulnerabilidades conhecidas no código e nas dependências |
| `make build` | Gera o binário em `build/` |
| `make deploy-stop` | Para os containers |
| `make deploy-start` | Inicia os containers |
| `make deploy-logs` | Mostra os logs dos containers |

### Backup do banco

O SQLite roda em modo WAL: além de `data/flowtime.db`, existem `flowtime.db-wal` e `flowtime.db-shm`. Copiar só o `.db` com o sistema rodando pode gerar um backup incompleto. Pare o sistema antes de copiar a pasta `data`, ou gere uma cópia consistente com ele rodando:

```bash
sqlite3 data/flowtime.db "VACUUM INTO 'backup.db'"
```

## Arquitetura

```text
leitor NFC ──POST /api/ponto/registrar/tag/{tag}──┐
                                                  ▼
navegador ──── telas e /api ────────────▶  servidor Go (chi) ──▶ SQLite (data/flowtime.db)
                                                  │
tela de ponto ◀──── GET /api/ponto/eventos (SSE) ─┘
```

O código é organizado por domínio. Cada pasta de `internal` tem o seu `handler` (HTTP), `service` (regras) e `repository` (SQL):

| Pasta | Conteúdo |
|---|---|
| `cmd/server` | Inicialização: configuração, banco, rotas e desligamento |
| `internal/auth` | Login, logout e limite de tentativas |
| `internal/usuario` | Usuários e perfis |
| `internal/colaborador` | Colaboradores e fotos |
| `internal/feriado` | Feriados |
| `internal/ponto` | Batida por tag e eventos SSE |
| `internal/relatorio` | Relatório, cálculo de horas, ajustes, auditoria e Excel |
| `internal/config` | Leitura e validação do `config.toml` |
| `internal/database` | Conexão SQLite e migrations (goose) |
| `internal/middleware` | Validação da sessão |
| `web` | Telas HTML e arquivos estáticos, embutidos no binário |
| `doc/<feature>` | Regras de negócio de cada parte |
| `doc/http` | Coleção do [Bruno](https://www.usebruno.com/) com exemplos da API |

## Decisões técnicas

- **SQLite:** o sistema atende uma empresa em um servidor só. Um arquivo de banco dispensa um serviço a mais, e o backup é uma cópia. As escritas usam transação `IMMEDIATE`, o que serializa as batidas simultâneas sem perder nenhuma.
- **Sessão em cookie, não JWT:** a sessão fica no banco, então o servidor pode encerrá-la na hora: no logout, num novo login ou quando o usuário é inativado. O cookie é `HttpOnly`, e o JavaScript da página não o lê.
- **SSE, não WebSocket:** a tela de ponto só recebe dados. O SSE usa HTTP comum e o navegador reconecta sozinho.
- **Organização por domínio:** cada funcionalidade fica em uma pasta, com as suas regras e o seu SQL, e a documentação segue a mesma divisão em `doc/`.
- **Regras no `config.toml`:** jornada, tolerância, percentuais e limites mudam sem recompilar e são validados quando o servidor sobe.
- **Excel com fórmulas:** horas, extras e faltas são fórmulas, não valores fixos. Quem corrigir uma batida na planilha vê os totais recalculados.

## Limites conhecidos

- **Uma instância só:** o limite de tentativas de login e as conexões SSE ficam na memória do processo. Rodar mais de uma instância exige guardar isso fora dele.
- **HTTPS fica fora do sistema:** use um proxy reverso na frente e ligue `cookie_seguro` no `config.toml`.
- **Turno que passa da meia-noite:** fica dividido em dois dias. Veja [doc/ponto](doc/ponto/README.md#limite-conhecido-turno-depois-da-meia-noite).
- **Até 6 batidas por dia:** o relatório mostra até três pares de entrada e saída.
- **Sem adicional noturno e sem valores em dinheiro:** o relatório mostra só as horas e o percentual da hora extra.
- **Tela de ponto aberta:** qualquer tela na rede recebe as batidas, com nome e foto. Use o sistema numa rede interna. Veja [doc/ponto](doc/ponto/README.md#eventos-para-as-telas).

## Documentação

| Parte | Regras |
|---|---|
| Configuração | [doc/config](doc/config/README.md) |
| Login e sessão | [doc/auth](doc/auth/README.md) |
| Usuários | [doc/usuario](doc/usuario/README.md) |
| Colaboradores | [doc/colaborador](doc/colaborador/README.md) |
| Feriados | [doc/feriado](doc/feriado/README.md) |
| Batida de ponto | [doc/ponto](doc/ponto/README.md) |
| Relatório e Excel | [doc/relatorio](doc/relatorio/README.md) |

### Testando a API

As requisições de exemplo estão em `doc/http`, como uma coleção do [Bruno](https://www.usebruno.com/).

1. No Bruno, abra a coleção pela pasta `doc/http`.
2. Copie `doc/http/.env.example` para `doc/http/.env` e preencha as credenciais. O `.env` não vai para o Git.
3. Selecione o environment `local`.
4. Execute `auth/Login` primeiro. O Bruno guarda o cookie de sessão e o envia nas demais requisições.

## Segurança

Encontrou uma falha? Não abra uma issue pública. Veja como reportar em [SECURITY.md](SECURITY.md).

## Licença

[MIT](LICENSE)

## Contato

Para conversar sobre o projeto, sugerir melhorias ou tirar dúvidas: [github.com/manoelmarquesfor](https://github.com/manoelmarquesfor).
