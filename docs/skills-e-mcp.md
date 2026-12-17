# 🧩 Skills, ferramentas e MCP

**Palavras-chave:** `skills`, `SKILL.md`, `MCP`, `ferramentas`, `busca web`, `SearXNG`, `agente`.

> **Skill** é como uma **receita** que a IA lê antes de cozinhar.
> **Ferramenta** é como uma **panela**: serve para fazer algo de verdade.
> **MCP** é uma **tomada padrão** para ligar panelas de outros fabricantes.

## Skills

Uma skill é uma pasta com um arquivo `SKILL.md` (mesmo formato do PicoClaw):

```markdown
---
name: minha-skill
description: Uma frase dizendo quando usar.
---
Instruções em texto para a IA.
```

- **Embutidas:** `linguagem-simples`, `revisao-texto`, `resumo-acessivel`, `descricao-imagem` e `educacao-popular`.
- **Suas:** crie em `<pasta de dados>/skills/<nome>/SKILL.md`. O nome usa só minúsculas, números e hífen.
- Ative em **Configurações → Ferramentas → Skills**.
- As skills ativas entram no prompt do sistema. A ferramenta `ler_skill` carrega o texto completo quando for preciso.
- Skills são **só texto**: nenhum script é executado.

## Ferramentas embutidas

| Ferramenta | O que faz | Precisa de chave? |
|---|---|---|
| `busca_web` | Pesquisa na internet | Não (DuckDuckGo HTML ou **SearXNG**) |
| `ler_pagina` | Lê o texto de uma página pública | Não |
| `ler_skill` | Lê uma skill ativa | Não |

Ligue em **Configurações → Ferramentas → Permitir pesquisa na internet**.
Para mais privacidade, rode o seu próprio **SearXNG** (livre) e informe a URL.

O agente faz no máximo **5 voltas** de ferramenta por resposta.

## MCP (Model Context Protocol)

Cadastre em **Configurações → Ferramentas → Servidores MCP**:

- **stdio:** um programa local. Exemplo: comando `npx`, argumentos `-y @modelcontextprotocol/server-filesystem /home/voce/Documentos`.
- **HTTP:** a URL de um servidor *Streamable HTTP*.

Regras de segurança:
- Ferramentas MCP **pedem sua autorização** a cada uso, a não ser que você marque o servidor como **confiável**.
- Só roda o que **você** cadastrou. O modelo nunca escolhe o comando.
- As variáveis de ambiente ficam **cifradas** e aparecem mascaradas na tela.
- O botão **Testar** lista as ferramentas do servidor.

As ferramentas aparecem para a IA com o nome `mcp_<servidor>_<ferramenta>`.

## Presets

Presets são "jeitos de conversar" prontos, escolhidos na barra do chat: **Linguagem simples**, **Revisão de texto**, **Estudos (Paulo Freire)**, **Programação** e **Acessibilidade**.
Cada preset pode ter o seu prompt, a sua temperatura, o seu provedor e as suas skills.
