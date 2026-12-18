# ♿ Acessibilidade

**Palavras-chave:** `acessibilidade`, `WCAG 2.2`, `eMAG`, `LBI`, `leitor de tela`, `Libras`, `alto contraste`.

> Acessibilidade não é favor. É **direito** (Lei Brasileira de Inclusão, 13.146/2015).
> Se você encontrou uma barreira, a falha é da ferramenta, **não sua**.

Seguimos a **WCAG 2.2 nível AA** e o **eMAG 3.1**.

## O que já existe

### 🖥️ Digital e de interface
- Link **"Pular para a conversa"** (o primeiro Tab).
- Áreas marcadas (`header`, `nav`, `main`) e títulos em ordem.
- **Todos os botões de ícone têm nome** para leitores de tela.
- Diálogos com **foco preso**: Esc fecha e o foco volta para onde estava.
- Abas navegáveis com as **setas**, Home e End.
- Alvos de toque de pelo menos **44 × 44 px**.
- Funciona em telas de **320 px** e com o texto a **200%**, sem rolagem lateral.

### ⌨️ Atalhos
| Tecla | Ação |
|---|---|
| `Ctrl + K` | Nova conversa |
| `Ctrl + /` | Ir para o campo de mensagem |
| `Ctrl + ,` | Configurações |
| `Esc` | Parar a resposta ou fechar a janela |
| `?` | Ver os atalhos |

### 🔊 Leitores de tela
- Região `aria-live` que avisa "Cutiazinha está respondendo…" e lê a resposta pronta **uma vez** (não palavra por palavra).
- Cada mensagem é um `article` com o nome de quem falou.
- Erros com `role="alert"`.
- **Assistente de primeiro uso**: diálogo com foco contido; o foco começa no texto de introdução (não no ×); passos com títulos, escolhas em `fieldset` com `legend`, barra `<progress>` com rótulo, e anúncios do download **a cada 25%** (sem inundar o leitor de tela). A verificação automática do Ollama a cada 5 s só é anunciada quando ele aparece. "Começar a conversar" usa `aria-disabled` e explica o que falta (continua no Tab). Fechar pelo × ou Esc fecha só por agora. Ele só abre sozinho se ninguém começou a usar a página. Ao terminar, o foco vai direto para o campo de mensagem.

### 👁️ Visual (Configurações → Acessibilidade)
- Temas **claro**, **escuro**, **alto contraste** (preto, branco e amarelo) e **seguir o sistema**.
- **Tamanho do texto** de 100% a 200%.
- Fonte de alta legibilidade **Atkinson Hyperlegible** (livre, OFL, servida localmente).
- **Espaçamento entre linhas** normal, amplo ou muito amplo.
- **Reduzir animações** (também respeita a preferência do sistema).
- A informação nunca depende só de cor ou emoji: sempre há texto junto.

### 💬 Comunicacional
- **Linguagem Simples** (opção, preset e skill).
- Botão **Ouvir** em cada resposta, com velocidade ajustável e leitura automática opcional. Usa a voz do próprio sistema, sem nuvem.
- **Voz para texto** com o whisper.cpp local.
- **VLibras** (gov.br, código aberto), desligado por padrão porque carrega um script externo.
- Skill **descricao-imagem** para gerar texto alternativo.

### 🤝 Atitudinal
- Textos com **linguagem neutra** ("pessoa usuária", "boas-vindas") e **anticapacitista**.
- Mensagens de erro que **não culpam** e dizem o que fazer.

## Como testamos

- **axe-core** em cada tema e em cada aba das Configurações. Falha com qualquer violação séria ou crítica.
- Navegação **só por teclado** e celular de 320 px com fonte em 200%, via Playwright.
- Testes de unidade do diálogo (foco preso, Esc, retorno do foco).

```bash
cd ui-shared && npm run build && npm run test:e2e
```

## Conte para a gente 💬

Abra uma *issue* com o título **"Acessibilidade: …"**.
Pode escrever do seu jeito, em texto, áudio ou vídeo em Libras.
