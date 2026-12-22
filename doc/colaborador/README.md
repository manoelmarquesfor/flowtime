# Colaborador

Regras de negócio dos colaboradores do Flowtime.

Colaborador é a pessoa que bate o ponto, pela tag NFC. Ele não entra no sistema: quem entra é o [usuário](../usuario/README.md).

## Permissões

| Ação | MASTER | ADMIN | USER |
|---|:---:|:---:|:---:|
| Listar e consultar colaboradores | ✅ | ✅ | ❌ |
| Cadastrar colaborador | ✅ | ✅ | ❌ |
| Editar nome, tag e setor | ✅ | ✅ | ❌ |
| Ativar ou inativar colaborador | ✅ | ✅ | ❌ |
| Ver e trocar a foto | ✅ | ✅ | ❌ |

Colaboradores é uma área só de administração. O USER não vê o card no menu, e se abrir `/colaboradores` direto volta para o menu.

## Regras

### Cadastro

| Campo | Regra |
|---|---|
| Nome | Obrigatório, até 255 caracteres |
| Tag | Obrigatória, até 15 caracteres, **única**. É o código da tag NFC: aproxime a tag do leitor ou digite. |
| Setor | Obrigatório, até 30 caracteres |
| Foto | Obrigatória. Veja [Foto](#foto). |

- Os espaços no início e no fim de cada campo são removidos antes da validação. Um campo só com espaços é recusado como vazio.
- A tag não pode repetir a de nenhum outro colaborador, ativo ou inativo.
- O colaborador é criado ativo.

### Edição

- Na lista, o botão **Editar** abre os dados do colaborador para corrigir nome, tag ou setor, por exemplo quando a tag foi trocada.
- Valem as mesmas regras do cadastro: obrigatórios, limites, espaços removidos antes da validação e tag única. A tag do próprio colaborador pode ser mantida.
- A edição não altera a situação nem a foto. A foto tem o próprio botão.

### Foto

A foto serve para mostrar o rosto de quem bateu o ponto, então não precisa de qualidade alta.

- **Na tela:** aceita JPEG ou PNG de até 10 MB. Antes de enviar, o navegador corta o centro em quadrado e reduz para 256×256 em JPEG, o que deixa a foto com poucos KB. A prévia aparece antes de salvar.
- **Na API:** a foto vai em base64 no campo `foto`, com ou sem o prefixo `data:image/...;base64,`. O servidor não confia no navegador e confere:
  - no máximo 100 KB depois de decodificada;
  - o tipo real pelo conteúdo do arquivo: só JPEG ou PNG;
  - no máximo 512×512 pixels, lido do cabeçalho antes de decodificar a imagem.
- O servidor recodifica a foto em JPEG antes de gravar. Isso padroniza o formato e apaga metadados como a localização GPS do EXIF. Áreas transparentes de um PNG ficam brancas.
- A foto fica na coluna `foto` (BLOB) da tabela `colaboradores`. As listagens não carregam a foto: devolvem só `tem_foto`.
- Na lista da tela, o botão **Foto** abre a foto do colaborador e permite trocar por outra. A troca só é gravada ao clicar em **Salvar foto**.
- Colaboradores cadastrados antes da foto ser obrigatória ficam com `tem_foto: false` e aparecem com a imagem padrão até receberem uma.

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
| `POST` | `/api/colaborador` | Cadastra: `{"nome": "...", "tag": "...", "setor": "...", "foto": "<base64>"}` |
| `PUT` | `/api/colaborador/{id}` | Edita: `{"nome": "...", "tag": "...", "setor": "..."}` |
| `PUT` | `/api/colaborador/alterar-situacao/{id}` | Ativa ou inativa |
| `GET` | `/api/colaborador/{id}/foto` | Devolve a foto em JPEG; 404 se o colaborador não tiver foto |
| `PUT` | `/api/colaborador/{id}/foto` | Troca a foto: `{"foto": "<base64>"}` |

O corpo do cadastro e da troca de foto tem limite de ~150 KB; acima disso a API responde 422 "corpo da requisição muito grande".

Há exemplos de requisição na coleção do Bruno, em [`doc/http/colaborador`](../http/colaborador).

## Onde fica no código

| Arquivo | Conteúdo |
|---|---|
| [`internal/colaborador/service.go`](../../internal/colaborador/service.go) | Regras de negócio e permissões |
| [`internal/colaborador/handler.go`](../../internal/colaborador/handler.go) | Rotas HTTP |
| [`internal/colaborador/repository.go`](../../internal/colaborador/repository.go) | Acesso ao banco |
| [`internal/colaborador/foto.go`](../../internal/colaborador/foto.go) | Validação e recodificação da foto |
| [`internal/database/migrations/20260628023840_colaboradores.sql`](../../internal/database/migrations/20260628023840_colaboradores.sql) | Tabela de colaboradores |
| [`internal/database/migrations/20261222130000_colaborador_foto.sql`](../../internal/database/migrations/20261222130000_colaborador_foto.sql) | Coluna da foto |
| [`web/pages/colaboradores.html`](../../web/pages/colaboradores.html) | Tela de colaboradores |
