# 🦝 Cutiazinha

> Hub central de IA multimodal (texto, voz, anexos) cross-platform: **Desktop** (Windows/Linux/macOS via Wails) e **Android** (via gomobile + Kotlin).

[![Licença: AGPL-3.0](https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0-blue.svg)](LICENSE)

**Palavras-chave:** `ia-local`, `llm`, `multimodal`, `deepseek`, `maritaca`, `ollama`, `go`, `react`, `wails`, `android`, `pt-BR`, `español`, `open-source`, `low-ram`.

---

## 📑 Índice Rápido

- [O que é?](#o-que-é)
- [Status do projeto](#status-do-projeto)
- [Principais funcionalidades](#principais-funcionalidades)
- [Arquitetura](#arquitetura)
- [Providers suportados](#providers-suportados)
- [Como começar](#como-começar)
- [Estrutura de pastas](#estrutura-de-pastas)
- [Documentação](#documentação)
- [Roadmap](#roadmap)
- [Licença](#licença)

---

## O que é?

**Cutiazinha** é uma interface de IA leve e privada, inspirada no Google Gemini, mas focada em:

- **Privacidade**: **local por padrão** (Ollama, llama.cpp): o modo "Sempre no computador" vem ligado. APIs remotas (Maritaca, DeepSeek) são opcionais e proprietárias: o texto sai do seu computador quando você as usa.
- **Leveza**: core em Go, consumindo pouca RAM (ideal para PCs básicos e celulares antigos).
- **Multimodalidade**: texto, voz, imagens e PDFs.
- **Independência**: não depende de OpenAI/GPT nem Groq.
- **i18n**: português brasileiro e espanhol nativos.

É também uma evolução conceitual do [PicoClaw](https://github.com/sipeed/picoclaw) (skills, MCP, fallback), com ideias do [Odysseus](https://github.com/odysseus-dev/odysseus) (comparação anônima entre modelos, presets, modelo de ameaças; **só ideias, nenhum código AGPL copiado**) e glossário do [odysseus-ptbr](https://github.com/FinweeJur/odysseus-ptbr).

---

## Status do projeto

| Fase | Status | Descrição |
|------|--------|-----------|
| 1 — Fundação em Go | ✅ Concluída | Interfaces, SQLite, router HTTP/SSE, i18n |
| 2 — Multimodalidade e LLMs | ✅ Concluída | Adapters DeepSeek/Maritaca/Ollama, roteador, sugestões |
| 3 — UI Web Universal | ✅ Concluída | React + Tailwind + Zustand |
| 4 — Desktop (Wails) | ✅ Concluída | App Windows/Linux/macOS |
| 4.5 — Segurança, histórico, ferramentas e acessibilidade | ✅ Concluída | Criptografia, token, fallback, skills, MCP, comparar, WCAG 2.2 AA |
| 5 — Android (gomobile + Kotlin) | ⬜ Em planejamento | APK com WebView + core Go |

---

## Principais funcionalidades

- 💬 **Chat em streaming** com **histórico salvo e cifrado** (renomear, apagar, exportar e importar).
- 🏠 **Local primeiro**: Ollama ou llama.cpp no seu computador; nuvem só se você quiser (Maritaca/Sabiá 🇧🇷, DeepSeek ou qualquer servidor compatível com OpenAI).
- 🧭 **Assistente de primeiro uso**: procura o Ollama, ensina a instalar (Windows, macOS, Linux) e **baixa um modelo leve pela própria interface**, com barra de progresso. No Windows e no macOS, sem terminal.
- 🔁 **Fallback automático**: se um provedor cai, tenta o próximo. No modo local, **nunca** vai para a nuvem.
- 📊 **Uso de tokens** por conversa.
- 🧩 **Skills** (`SKILL.md`), **MCP** e **busca web livre** (DuckDuckGo ou SearXNG), com **aprovação humana** para ferramentas sensíveis.
- ⚖️ **Comparar modelos sem ver os nomes** e votar, com placar local.
- 🎛️ **Presets**: Linguagem simples, Revisão, Estudos (Paulo Freire), Programação e Acessibilidade.
- 🎙️ **Voz**: transcrição local com whisper.cpp e botão **Ouvir** em cada resposta.
- 📎 **Anexos**: imagens, PDFs (texto extraído) e áudio.
- 🔒 **Segurança**: AES-256-GCM, Argon2id, token de sessão, anti-SSRF, CSP. Veja [`docs/seguranca.md`](docs/seguranca.md).
- ♿ **Acessibilidade**: alto contraste, fonte até 200%, Atkinson Hyperlegible, leitor de tela, teclado, VLibras opcional. Veja [`docs/acessibilidade.md`](docs/acessibilidade.md).
- 🌐 **pt-BR e espanhol**, com linguagem simples e neutra.

![Conversa no tema alto contraste](docs/capturas/conversa-alto-contraste.png)

---

## Arquitetura

```text
cutiazinha-monorepo/
 ┣ 📂 core/             (Go — regras de negócio)
 ┃ ┣ 📂 interfaces/     (Contratos: IAudio, ISTT, ITTS, ILLM, IStorage)
 ┃ ┣ 📂 brain/          (SQLite, prompts pt-BR, roteador de tarefas, sugestões)
 ┃ ┣ 📂 multimodal/     (Processadores io.Reader: imagens, PDFs, áudio)
 ┃ ┣ 📂 seguranca/      (AES-GCM, Argon2id, token, máscara de segredos, anti-SSRF)
 ┃ ┣ 📂 agente/         (laço de ferramentas com aprovação humana)
 ┃ ┣ 📂 ferramentas/    (busca_web, ler_pagina, ler_skill)
 ┃ ┣ 📂 skills/         (SKILL.md embutidas e da pessoa usuária)
 ┃ ┣ 📂 mcp/            (cliente MCP: stdio e Streamable HTTP)
 ┃ ┗ 📂 router/         (HTTP + SSE, autenticação, conversas, comparar, config)
 ┣ 📂 adapters/         (Implementações das interfaces)
 ┃ ┣ 📂 llm/            (deepseek, maritaca, ollama, llamacpp, colibri, airllm_proxy, generic)
 ┃ ┗ 📂 hardware/       (acesso a arquivos, microfone no desktop)
 ┣ 📂 ui-shared/        (React + Tailwind + Zustand — Frontend Universal)
 ┃ ┣ 📂 src/components/ (Layout, Sidebar, ChatArea, InputBar, ConfigModal, Comparar, Modal…)
 ┃ ┣ 📂 src/i18n/       (pt-BR e es)
 ┃ ┗ 📂 src/hooks/      (useChat, useConfig, useAudio, useA11y, useFala)
 ┣ 📂 app-desktop/      (Wails — Desktop)
 ┗ 📂 app-android/      (Kotlin + WebView + gomobile bind)
```

### Fluxo de dados

1. A pessoa digita, fala ou anexa na UI.
2. UI envia para o servidor Go via HTTP/SSE.
3. Core decide se a tarefa é simples (local) ou complexa (remoto).
4. Adapter LLM envia para o provedor escolhido.
5. Resposta volta em streaming e é exibida letra por letra.

---

## Providers suportados

| Provedor | Origem | Tipo | Observação |
|----------|--------|------|------------|
| [DeepSeek](https://deepseek.com) | China | API remota | Compatível com OpenAI |
| [Maritaca AI](https://maritaca.ai) | Brasil | API remota | Sabiá, compatível com OpenAI |
| [Ollama](https://ollama.com) | Local | Local | Modelos locais pequenos (padrão `llama3.2:3b`) |
| llama.cpp | Local | Local | `llama-server` (compatível com OpenAI) |
| Colibri | Local | Local | Engine C puro (em breve) |
| AirLLM Proxy | Local | Local/Experimental | Serviço Python opcional |

---

## Como começar

### Pré-requisitos

- [Go 1.25+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- (Opcional) [Wails CLI v2](https://wails.io/docs/gettingstarted/installation/) — para o app desktop
- (Opcional) [Ollama](https://ollama.com) — para modelos locais

### Experimentar sem instalar modelo (modo demonstração)

```bash
make demo
```

O terminal mostra um endereço com `#token=...`. Abra esse endereço no navegador.

### Rodar o backend de verdade

```bash
go run ./core
```

O core escuta só em `127.0.0.1:8080` e imprime o **token de sessão**.

### Rodar a UI em modo desenvolvimento

```bash
cd ui-shared
npm install
npm run dev
```

Abra `http://localhost:5173/#token=<token mostrado pelo core>`.

### Build do desktop

```bash
cd app-desktop
wails build
```

O Wails usa o `ui-shared/` diretamente (não há cópia) e entrega o token pela ponte interna.

### Verificar tudo (testes, fuzz, análise estática, E2E com axe, sondagem de segurança)

```bash
make verificar
```

---

## Estrutura de pastas

```
cutiazinha-monorepo/
 ┣ 📂 adapters/         # Implementações de adapters
 ┣ 📂 app-android/      # Projeto Android (Fase 5)
 ┣ 📂 app-desktop/      # Projeto Wails (Fase 4)
 ┣ 📂 core/             # Núcleo Go
 ┣ 📂 docs/             # Documentação
 ┣ 📂 scripts/          # Sondagem de segurança
 ┣ 📂 .claude/agents/   # Subagentes revisores (segurança, a11y, PT-BR, testes, soberania)
 ┣ 📂 ui-shared/        # Frontend web universal
 ┣ 📜 go.mod            # Módulo Go raiz
 ┗ 📜 README.md         # Este arquivo
```

---

## Documentação

- [`docs/guia-iniciantes.md`](docs/guia-iniciantes.md) — Guia passo a passo para quem nunca programou.
- [`docs/arquitetura.md`](docs/arquitetura.md) — Arquitetura técnica detalhada.
- [`docs/desenvolvimento.md`](docs/desenvolvimento.md) — Guia para desenvolvedores.
- [`docs/providers.md`](docs/providers.md) — Como configurar cada provider.
- [`docs/seguranca.md`](docs/seguranca.md) — Segurança e criptografia.
- [`docs/modelo-de-ameacas.md`](docs/modelo-de-ameacas.md) — Modelo de ameaças.
- [`docs/acessibilidade.md`](docs/acessibilidade.md) — Recursos de acessibilidade e como testamos.
- [`docs/skills-e-mcp.md`](docs/skills-e-mcp.md) — Skills, ferramentas, MCP e presets.
- [`docs/roadmap.md`](docs/roadmap.md) — Roadmap e fases do projeto.
- [`docs/indice.md`](docs/indice.md) — Índice geral de todos os documentos.

---

## Roadmap

Veja o arquivo [`docs/roadmap.md`](docs/roadmap.md) para o roadmap completo.

Resumo:
- ✅ Fase 1 — Fundação em Go
- ✅ Fase 2 — Multimodalidade e LLMs
- ✅ Fase 3 — UI Web Universal
- ✅ Fase 4 — Desktop via Wails
- ✅ Fase 4.5 — Segurança, histórico, ferramentas e acessibilidade
- ⬜ Fase 5 — Android via gomobile + Kotlin

---

## Licença

**GNU AGPL-3.0** (ou versão posterior). Veja [`LICENSE`](LICENSE).

Em palavras simples 🌱: você pode **usar, estudar, mudar e compartilhar** o Cutiazinha. Se oferecer uma versão modificada a outras pessoas, **inclusive como serviço pela internet**, precisa abrir o código também. É como uma receita de bolo comunitária: quem melhora a receita devolve a melhoria para a comunidade.

Os avisos de terceiros (PicoClaw MIT, fonte OFL) estão em [`NOTICE.md`](NOTICE.md).

---

## Comunidade e contribuição

Contribuições são bem-vindas! Leia [`docs/desenvolvimento.md`](docs/desenvolvimento.md) para entender como colaborar.

---

**Feito com 💙 no Brasil, com software livre, para o mundo.**
