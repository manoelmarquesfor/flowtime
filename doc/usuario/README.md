# Usuário

Regras de negócio dos usuários do Flowtime: quem pode acessar o sistema e o que cada perfil pode fazer.

Usuário é quem entra no sistema com email e senha. Colaborador, a pessoa que bate o ponto, é outra entidade.

## Perfis de acesso

| Perfil | Descrição |
|---|---|
| `MASTER` | Dono da instalação. Existe um só, criado pela migration inicial. Não pode ser criado pela API. |
| `ADMIN` | Administra o dia a dia: colaboradores, feriados e usuários comuns. |
| `USER` | Usuário comum. Só gerencia o próprio perfil. |

## Permissões

| Ação | MASTER | ADMIN | USER |
|---|:---:|:---:|:---:|
| Listar e consultar usuários | ✅ | ✅ | ❌ |
| Criar `USER` | ✅ | ✅ | ❌ |
| Criar `ADMIN` | ✅ | ❌ | ❌ |
| Inativar, ativar ou excluir `USER` | ✅ | ✅ | ❌ |
| Inativar, ativar ou excluir `ADMIN` | ✅ | ❌ | ❌ |
| Inativar ou excluir `MASTER` | ❌ | ❌ | ❌ |
| Redefinir a senha de outro usuário | ✅ | ❌ | ❌ |
| Alterar o próprio perfil (nome e senha) | ✅ | ✅ | ✅ |

Além da tabela, **ninguém inativa nem exclui o próprio usuário**.

## Regras

### Cadastro

| Campo | Regra |
|---|---|
| Nome | Obrigatório, até 255 caracteres |
| Email | Obrigatório, formato válido, até 255 caracteres, único no sistema |
| Senha | Obrigatória, de 6 a 40 caracteres, guardada como hash bcrypt |

- O perfil precisa ser `ADMIN` ou `USER`. Não existe cadastro de `MASTER`.
- O usuário é criado ativo.

### Situação: ativar e inativar

- A mesma ação alterna entre ativo e inativo.
- Usuário inativo não consegue fazer login.
- Inativar encerra a sessão do usuário na hora. Qualquer requisição feita com a sessão antiga recebe 401.
- O `MASTER` nunca é inativado. Como ele está sempre ativo, o sistema nunca fica sem um administrador.
- Exceção: se um banco de uma versão antiga tiver o `MASTER` inativo, ele pode ser **reativado**, mas nunca inativado de novo.

### Exclusão

- A exclusão é definitiva.
- O `MASTER` nunca é excluído.
- Usuário que já preencheu ou alterou algum dia no relatório de ponto não pode ser excluído, só inativado: a auditoria precisa saber quem fez cada ajuste. A tentativa retorna 422. Veja [doc/relatorio](../relatorio/README.md#auditoria).
- Para tirar o acesso de alguém sem perder o histórico, prefira inativar.

### Perfil (o próprio usuário)

- Qualquer usuário logado altera o próprio **nome** (até 255 caracteres) e a própria **senha** (de 6 a 40 caracteres).
- Email e perfil de acesso não podem ser alterados pelo próprio usuário.
- Para trocar a senha, é obrigatório informar a senha atual. Para trocar só o nome, não.
- Ao salvar, a sessão é encerrada e é preciso fazer login novamente.

### Redefinição de senha (por outro usuário)

- Só o `MASTER` redefine a senha de outro usuário, por exemplo quando alguém esquece a senha.
- A senha atual não é pedida. A nova senha segue a mesma regra: de 6 a 40 caracteres.
- O `MASTER` não usa essa ação para a própria senha. Ele usa o Perfil, que exige a senha atual.
- Ao redefinir, a sessão do usuário alvo é encerrada.

### Sessão

Login, cookie e validade da sessão estão em [doc/auth](../auth/README.md). A sessão é encerrada quando:

| Evento | Sessão encerrada |
|---|---|
| O usuário faz logout | A dele |
| O usuário faz login em outro navegador ou aparelho | A anterior dele |
| O usuário altera o próprio perfil | A dele |
| O `MASTER` redefine a senha de alguém | A do usuário alvo |
| Um usuário é inativado | A do usuário inativado |
| Um usuário é excluído | A do usuário excluído |

Toda requisição autenticada confere se o usuário da sessão ainda está ativo.

## Usuário MASTER padrão

Uma instalação nova sobe com um `MASTER` padrão. O email e a senha estão no [README principal](../../README.md#primeiro-acesso). Essa senha é pública: troque-a pelo **Perfil** logo no primeiro acesso.

## Rotas

Todas exigem sessão válida.

| Método | Rota | Quem pode |
|---|---|---|
| `GET` | `/api/usuario?ativo=true\|false` | MASTER, ADMIN |
| `GET` | `/api/usuario/{id}` | MASTER, ADMIN |
| `POST` | `/api/usuario` | MASTER, ADMIN (veja as regras de cadastro) |
| `PUT` | `/api/usuario/alterar-situacao/{id}` | MASTER, ADMIN (veja as permissões) |
| `DELETE` | `/api/usuario/{id}` | MASTER, ADMIN (veja as permissões) |
| `GET` | `/api/usuario/perfil` | Todos |
| `PUT` | `/api/usuario/perfil` | Todos |
| `PUT` | `/api/usuario/{id}/senha` | MASTER |

A listagem sem o parâmetro `ativo` retorna só os usuários ativos.

Há exemplos de requisição na coleção do Bruno, em [`doc/http/usuario`](../http/usuario).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/usuario/service.go`](../../internal/usuario/service.go) | Regras de negócio. As permissões de inativar e excluir estão em `validarGerenciamento`. |
| [`internal/usuario/handler.go`](../../internal/usuario/handler.go) | Rotas HTTP |
| [`internal/usuario/repository.go`](../../internal/usuario/repository.go) | Acesso ao banco |
| [`internal/middleware/validate_sessao.go`](../../internal/middleware/validate_sessao.go) | Validação da sessão e do usuário ativo |
| [`web/pages/usuario.html`](../../web/pages/usuario.html) | Tela de gestão de usuários |
| [`web/pages/menu.html`](../../web/pages/menu.html) | Menu, com o botão e o modal do Perfil |
