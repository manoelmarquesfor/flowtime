# Flowtime

Aplicacao simples e funcional de controle de ponto para registrar e acompanhar batidas de jornada no dia a dia.

Construida em Go, com API HTTP e interface web integradas, a solucao combina organizacao por dominio, autenticacao por sessao e regras de negocio objetivas para manter clareza tecnica sem perder foco no uso real.

Como projeto de portfolio, evolui de forma incremental com proximos passos voltados a batida por tag NFC e geracao de relatorios em Excel.

## O que o projeto ja faz

- Login e logout com sessao por cookie
- Gestao de usuarios com perfil de acesso
- Gestao de colaboradores, com foto
- Cadastro e consulta de feriados
- Interface web integrada ao backend
- Batida de ponto por tag NFC, com token por aparelho e regras no `config.toml`
- Tela de ponto atualizada em tempo real por SSE
- Relatorio de ponto em tela, com ajuste de status e observacao, preenchimento automatico e auditoria
- Calculo de horas trabalhadas, extras (50% e 100%) e faltantes pela jornada do `config.toml`
- Exportacao do relatorio para Excel, com formulas que recalculam ao editar a planilha

## Stack

- Go
- SQLite
- Chi Router
- Docker + Compose

## Como executar

### Local

```bash
make download
make app
```

Aplicacao disponivel em:
- http://localhost:8000/: tela de ponto, com o botao **Entrar** para a administracao
- http://localhost:8000/menu: menu da administracao (exige login)
- http://localhost:8000/api/health

### Com container

```bash
make deploy
```

Para parar:

```bash
make deploy-stop
```

Para iniciar novamente:

```bash
make deploy-start
```

Para acompanhar logs:

```bash
make deploy-logs
```

### Primeiro acesso

Na primeira execucao, o banco e criado com um usuario MASTER padrao:

| E-mail | Senha |
|---|---|
| `admin@admin.com` | `ncy6rqy3APM@fxf4ryv` |

> **Importante:** essa senha e publica. Logo apos subir o projeto, entre com esse usuario e troque a senha em **Perfil**, no menu.

### Configuracao

As configuracoes ficam no `config.toml`, na raiz do projeto. Os campos, as regras e como alterar no container estao em [doc/config](doc/config/README.md).

> **Importante:** o token do aparelho de ponto no `config.toml` e um exemplo publico. Troque por um valor aleatorio antes de usar, como explicado em [doc/config](doc/config/README.md#pontoaparelhos).

### Backup do banco

O SQLite roda em modo WAL: alem de `data/flowtime.db`, existem `flowtime.db-wal` e `flowtime.db-shm`. Copiar so o `.db` com a aplicacao rodando pode gerar um backup incompleto. Pare a aplicacao antes de copiar a pasta `data`, ou gere uma copia consistente com ela rodando:

```bash
sqlite3 data/flowtime.db "VACUUM INTO 'backup.db'"
```

## Comandos uteis

- `make help`: lista todos os comandos disponiveis
- `make app`: roda a aplicacao local
- `make build`: gera o binario da aplicacao

## Endpoints principais

- Auth: /api/auth/*
- Usuario: /api/usuario/*
- Colaborador: /api/colaborador/*
- Feriado: /api/feriado/*
- Ponto: /api/ponto/*
- Relatorio: /api/relatorios/*
- Health: /api/health

## Testando a API

As requisicoes de exemplo estao em `doc/http`, como uma colecao do [Bruno](https://www.usebruno.com/).

1. No Bruno, abra a colecao pela pasta `doc/http`.
2. Copie `doc/http/.env.example` para `doc/http/.env` e preencha as credenciais. O `.env` nao vai para o Git.
3. Selecione o environment `local`.
4. Execute `auth/Login` primeiro. O Bruno guarda o cookie de sessao e envia nas demais requisicoes.

## Estrutura resumida

- cmd/server: inicializacao da aplicacao
- internal: regra de negocio e acesso a dados
- web: paginas e assets
- doc/http: colecao do Bruno com exemplos de uso da API
- doc/<feature>: regras de negocio de cada feature (ex.: [doc/usuario](doc/usuario/README.md))

## Sobre o portfolio

Este projeto foi construido para demonstrar:
- modelagem de uma aplicacao simples de controle de ponto
- organizacao de backend em Go por dominios
- integracao entre API e frontend com deploy simples
- evolucao incremental de funcionalidades (registro e relatorios)

## Contato

Para conversar sobre o projeto, sugerir melhorias ou tirar duvidas:
- GitHub: github.com/manoelmarquesfor

