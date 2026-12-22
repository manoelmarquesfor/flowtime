# Colaborador

Regras de negócio dos colaboradores do Flowtime.

Colaborador é a pessoa que bate o ponto, por matrícula ou por tag NFC. Ele não entra no sistema: quem entra é o [usuário](../usuario/README.md).

## Permissões

| Ação | MASTER | ADMIN | USER |
|---|:---:|:---:|:---:|
| Listar e consultar colaboradores | ✅ | ✅ | ❌ |
| Cadastrar colaborador | ✅ | ✅ | ❌ |
| Ativar ou inativar colaborador | ✅ | ✅ | ❌ |

Colaboradores é uma área só de administração. O USER não vê o card na tela inicial, e se abrir `/colaboradores` direto volta para a tela inicial.

## Regras

### Cadastro

| Campo | Regra |
|---|---|
| Nome | Obrigatório, até 255 caracteres |
| Matrícula | Obrigatória, até 15 caracteres, **única** |
| Tag | Obrigatória, até 15 caracteres, **única**. É o código da tag NFC: aproxime a tag do leitor ou digite. |
| Setor | Obrigatório, até 30 caracteres |

- Os espaços no início e no fim de cada campo são removidos antes da validação. Um campo só com espaços é recusado como vazio.
- A matrícula e a tag não podem repetir as de nenhum outro colaborador, ativo ou inativo.
- O colaborador é criado ativo.

### Situação: ativar e inativar

- A mesma ação alterna entre ativo e inativo.
- Não existe exclusão de colaborador. Para tirar alguém de uso, inative.

### Consulta

- A listagem sem o parâmetro `ativo` retorna só os colaboradores ativos.
- Use `ativo=false` para ver os inativos.

## Rotas

Todas exigem sessão válida e perfil `MASTER` ou `ADMIN`. Um USER recebe 403.

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/colaborador?ativo=true\|false` | Lista os colaboradores |
| `GET` | `/api/colaborador/{id}` | Consulta um colaborador |
| `POST` | `/api/colaborador` | Cadastra: `{"nome": "...", "matricula": "...", "tag": "...", "setor": "..."}` |
| `PUT` | `/api/colaborador/alterar-situacao/{id}` | Ativa ou inativa |

Há exemplos de requisição na coleção do Bruno, em [`doc/http/colaborador`](../http/colaborador).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/colaborador/service.go`](../../internal/colaborador/service.go) | Regras de negócio e permissões |
| [`internal/colaborador/handler.go`](../../internal/colaborador/handler.go) | Rotas HTTP |
| [`internal/colaborador/repository.go`](../../internal/colaborador/repository.go) | Acesso ao banco |
| [`internal/database/migrations/20260628023840_colaboradores.sql`](../../internal/database/migrations/20260628023840_colaboradores.sql) | Tabela de colaboradores |
| [`web/pages/colaboradores.html`](../../web/pages/colaboradores.html) | Tela de colaboradores |
