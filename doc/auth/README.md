# Autenticação

Regras de login, sessão e logout do Flowtime.

## Login

- O login é feito com email e senha.
- Os dois campos são obrigatórios.
- Email inexistente e senha errada recebem a mesma mensagem, "Email ou senha incorreto", para não revelar quais emails estão cadastrados.
- Usuário inativo não entra e recebe "Usuário inativo". Essa mensagem só aparece quando a senha está correta.
- No login, o servidor cria uma sessão nova e a envia em um cookie.

## Sessão

- Cada usuário tem **uma sessão por vez**: um novo login, em outro navegador ou aparelho, encerra a sessão anterior.
- A sessão fica no cookie `session_id`:

| Atributo | Valor |
|---|---|
| `HttpOnly` | Sim. O JavaScript da página não consegue ler o cookie. |
| `SameSite` | `Lax` |
| `Path` | `/` |
| Validade | 24 horas |

- Toda rota protegida confere, nesta ordem:
  1. se o cookie existe e tem um ID de sessão válido;
  2. se a sessão existe no banco;
  3. se o usuário da sessão está ativo.

  Se qualquer etapa falhar, a resposta é 401.
- Nas telas, uma resposta 401 leva para a página de login.

A sessão também é encerrada quando o usuário altera o próprio perfil, quando tem a senha redefinida pelo MASTER, quando é inativado ou quando é excluído. Os detalhes estão em [doc/usuario](../usuario/README.md#sessão).

## Logout

- O logout encerra a sessão no banco e apaga o cookie.
- Depois do logout, o cookie antigo não vale mais e recebe 401.
- Sem cookie, o logout responde 401.

## Usuário logado

`GET /api/auth/me` valida a sessão e devolve os dados do usuário logado:

```json
{
  "id": "…",
  "nome": "Administrador",
  "email": "admin@admin.com",
  "perfil": "MASTER"
}
```

As telas usam essa rota para conferir se ainda há uma sessão válida.

## Rotas

| Método | Rota | Sessão | Descrição |
|---|---|---|---|
| `POST` | `/api/auth/login` | Não | Login: `{"email": "...", "password": "..."}` |
| `DELETE` | `/api/auth/logout` | Sim | Encerra a sessão |
| `GET` | `/api/auth/me` | Sim | Dados do usuário logado |

Há exemplos de requisição na coleção do Bruno, em [`doc/http/auth`](../http/auth).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/auth/service.go`](../../internal/auth/service.go) | Regras de login e logout |
| [`internal/auth/handler.go`](../../internal/auth/handler.go) | Rotas HTTP |
| [`internal/auth/repository.go`](../../internal/auth/repository.go) | Gravação e remoção da sessão |
| [`internal/middleware/validate_sessao.go`](../../internal/middleware/validate_sessao.go) | Validação da sessão em toda rota protegida |
| [`internal/webutil/cookie.go`](../../internal/webutil/cookie.go) | Cookie de sessão |
| [`web/pages/login.html`](../../web/pages/login.html) | Tela de login |
| [`web/assets/utils.js`](../../web/assets/utils.js) | `checkAuth`, `exigirAdmin` e o redirecionamento em caso de 401 |
