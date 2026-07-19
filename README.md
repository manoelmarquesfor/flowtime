# Flowtime

Aplicacao simples e funcional de controle de ponto para registrar e acompanhar batidas de jornada no dia a dia.

Construida em Go, com API HTTP e interface web integradas, a solucao combina organizacao por dominio, autenticacao por sessao e regras de negocio objetivas para manter clareza tecnica sem perder foco no uso real.

Como projeto de portfolio, evolui de forma incremental com proximos passos voltados a batida por matricula/tag e geracao de relatorios em Excel.

## O que o projeto ja faz

- Login e logout com sessao por cookie
- Gestao de usuarios com perfil de acesso
- Gestao de colaboradores
- Cadastro e consulta de feriados
- Interface web integrada ao backend
- Estrutura pronta para fluxo de batida por matricula e tag

## Proximas evolucoes

- Batida de ponto
- Relatorio em Excel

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
- http://localhost:8000/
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

## Comandos uteis

- `make help`: lista todos os comandos disponiveis
- `make app`: roda a aplicacao local
- `make build`: gera o binario da aplicacao

## Endpoints principais

- Auth: /api/auth/*
- Usuario: /api/usuario/*
- Colaborador: /api/colaborador/*
- Feriado: /api/feriado/*
- Health: /api/health

Exemplos de requisicao estao em doc/http.

## Estrutura resumida

- cmd/server: inicializacao da aplicacao
- internal: regra de negocio e acesso a dados
- web: paginas e assets
- doc/http: exemplos de uso da API

## Sobre o portfolio

Este projeto foi construido para demonstrar:
- modelagem de uma aplicacao simples de controle de ponto
- organizacao de backend em Go por dominios
- integracao entre API e frontend com deploy simples
- evolucao incremental de funcionalidades (registro e relatorios)

## Contato

Para conversar sobre o projeto, sugerir melhorias ou tirar duvidas:
- GitHub: github.com/manoelmarquesfor

