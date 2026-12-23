# Política de segurança

## Versões suportadas

| Versão | Recebe correções de segurança |
|---|---|
| `main` | Sim |

Enquanto não houver versão publicada, só a branch `main` recebe correções. Depois da primeira versão, só a última versão publicada recebe correções.

## Como reportar uma falha

**Não abra uma issue pública** para falhas de segurança: ela fica visível para todos antes da correção.

Use o reporte privado do GitHub:

1. Abra a aba **Security** do repositório.
2. Clique em **Report a vulnerability**.

Ou acesse direto: <https://github.com/manoelmarquesfor/flowtime/security/advisories/new>

Ajuda muito informar:

- o que a falha permite fazer;
- os passos para reproduzir;
- a versão ou o commit testado;
- se possível, uma sugestão de correção.

## O que esperar

- Você recebe uma confirmação de recebimento em até 15 dias.
- A conversa continua no próprio reporte, que fica privado até a correção.
- Confirmada a falha, a correção é publicada e o reporte vira um aviso de segurança público, com crédito a quem reportou, se você quiser.
- Se a falha não for confirmada, você recebe a explicação no reporte.

## Ao instalar

Algumas configurações vêm com valores de exemplo, que são públicos. Antes de usar o Flowtime de verdade:

- troque a senha do usuário administrador inicial, em **Perfil**, logo após subir o sistema;
- troque o `token` de cada aparelho em `[[ponto.aparelhos]]` no `config.toml`;
- com o sistema atrás de HTTPS, ligue `cookie_seguro` em `[sessao]` no `config.toml`.

Os detalhes de cada campo estão em [doc/config](doc/config/README.md).
