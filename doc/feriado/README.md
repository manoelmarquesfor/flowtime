# Feriado

Regras de negócio dos feriados do Flowtime: as datas que a empresa não trabalha.

## Permissões

| Ação | MASTER | ADMIN | USER |
|---|:---:|:---:|:---:|
| Listar feriados | ✅ | ✅ | ❌ |
| Cadastrar feriado | ✅ | ✅ | ❌ |
| Excluir feriado | ✅ | ✅ | ❌ |

Feriados é uma área só de administração. O USER não vê o card na tela inicial, e se abrir `/feriado` direto volta para a tela inicial.

## Regras

### Cadastro

- A data é obrigatória, no formato `AAAA-MM-DD`.
- Cada data tem no máximo um feriado. Cadastrar uma data repetida retorna "Feriado já cadastrado".
- A descrição é obrigatória, com até 50 caracteres.
- Não existe edição. Para mudar a descrição, exclua o feriado e cadastre de novo.

### Consulta

- A listagem é sempre por ano, informado no parâmetro `ano` (`AAAA`).
- O resultado traz todos os feriados de 1º de janeiro a 31 de dezembro desse ano, ordenados por data.

### Exclusão

- A exclusão é feita pela data e é definitiva.

### Feriados pré-cadastrados

A migration inicial cadastra os **feriados nacionais de data fixa** de 2026 a 2045:

| Data | Feriado |
|---|---|
| 01/01 | Ano Novo |
| 21/04 | Tiradentes |
| 01/05 | Dia do Trabalho |
| 07/09 | Independência do Brasil |
| 12/10 | Nossa Senhora Aparecida |
| 02/11 | Finados |
| 15/11 | Proclamação da República |
| 20/11 | Dia Nacional de Zumbi e da Consciência Negra |
| 25/12 | Natal |

Os feriados de data móvel (Carnaval, Sexta-feira Santa, Corpus Christi) e os estaduais e municipais não vêm cadastrados. Cadastre-os pela tela de Feriados.

## Rotas

Todas exigem sessão válida e perfil `MASTER` ou `ADMIN`. Um USER recebe 403.

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/feriado?ano=AAAA` | Lista os feriados do ano |
| `POST` | `/api/feriado` | Cadastra um feriado: `{"data": "AAAA-MM-DD", "descricao": "..."}` |
| `DELETE` | `/api/feriado/{AAAA-MM-DD}` | Exclui o feriado da data |

Há exemplos de requisição na coleção do Bruno, em [`doc/http/feriado`](../http/feriado).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/feriado/service.go`](../../internal/feriado/service.go) | Regras de negócio e permissões |
| [`internal/feriado/handler.go`](../../internal/feriado/handler.go) | Rotas HTTP |
| [`internal/feriado/repository.go`](../../internal/feriado/repository.go) | Acesso ao banco |
| [`internal/database/migrations/20260625182950_feriados.sql`](../../internal/database/migrations/20260625182950_feriados.sql) | Tabela e feriados pré-cadastrados |
| [`web/pages/feriado.html`](../../web/pages/feriado.html) | Tela de feriados |
