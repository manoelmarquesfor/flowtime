# Autenticação

Regras de login, sessão e logout do Flowtime.

## Login

- O login é feito com email e senha.
- Os dois campos são obrigatórios.
- Email inexistente e senha errada recebem a mesma mensagem, "Email ou senha incorreto", para não revelar quais emails estão cadastrados.
- Usuário inativo não entra e recebe "Usuário inativo". Essa mensagem só aparece quando a senha está correta.
- No login, o servidor cria uma sessão nova e a envia em um cookie.

## Sessão

- Cada usuário tem **uma sessão por vez**: um novo login, em outro navegador ou aparelho, encerra a sessão anterior. Não há várias sessões simultâneas por decisão do projeto.
- O login grava a sessão e a data do login (`usuario.sessao_id` e `usuario.dt_login`).
- A sessão fica no cookie `session_id`:

| Atributo | Valor |
|---|---|
| `HttpOnly` | Sim. O JavaScript da página não consegue ler o cookie. |
| `SameSite` | `Lax` |
| `Path` | `/` |
| `Secure` | Vem de `cookie_seguro` da seção `[sessao]` do `config.toml` (padrão: desligado). Ligue quando o sistema estiver atrás de HTTPS. |
| Validade | `duracao_horas` da seção `[sessao]` do `config.toml` (padrão: 24 horas), conferida também no servidor. Veja [doc/config](../config/README.md). |

- Toda rota protegida confere, nesta ordem:
  1. se o cookie existe e tem um ID de sessão válido;
  2. se a sessão existe no banco;
  3. se o usuário da sessão está ativo;
  4. se a sessão ainda está na validade: `dt_login` + `duracao_horas` precisa ser maior que a hora atual.

  Se qualquer etapa falhar, a resposta é 401.
- A validade é conferida no servidor porque o navegador só apaga o cookie vencido: uma cópia do cookie continuaria valendo sem essa checagem. Passada a validade, é preciso entrar de novo, mesmo com a tela aberta.
- Nas telas, uma resposta 401 leva para a página de login.

### Duração da sessão

- Vem de `duracao_horas`, na seção `[sessao]` do `config.toml`: de 1 a 720 horas, padrão 24. Os detalhes do arquivo estão em [doc/config](../config/README.md).
- O mesmo valor vale para o cookie e para a checagem no servidor.
- Mudar o valor vale para as sessões já abertas: a conta usa o `dt_login` gravado e a duração atual.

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
| [`internal/config/config.go`](../../internal/config/config.go) | Leitura e validação de `duracao_horas` |
| [`internal/database/migrations/20261222140000_usuario_dt_login.sql`](../../internal/database/migrations/20261222140000_usuario_dt_login.sql) | Coluna `dt_login` |
| [`web/pages/login.html`](../../web/pages/login.html) | Tela de login |
| [`web/assets/utils.js`](../../web/assets/utils.js) | `checkAuth`, `exigirAdmin` e o redirecionamento em caso de 401 |
