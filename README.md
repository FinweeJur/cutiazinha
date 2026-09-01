# 🦝 Cutiazinha

> Hub central de IA multimodal (texto, voz, anexos) cross-platform: **Desktop** (Windows/Linux/macOS via Wails) e **Android** (via gomobile + Kotlin).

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

- **Privacidade**: preferência por modelos locais (Ollama) e APIs abertas (DeepSeek, Maritaca).
- **Leveza**: core em Go, consumindo pouca RAM (ideal para PCs básicos e celulares antigos).
- **Multimodalidade**: texto, voz, imagens e PDFs.
- **Independência**: não depende de OpenAI/GPT nem Groq.
- **i18n**: português brasileiro e espanhol nativos.

É também uma evolução/ fork conceitual do [PicoClaw](https://github.com/sipeed/picoclaw) e do projeto `cutia` (FinweeJur).

---

## Status do projeto

| Fase | Status | Descrição |
|------|--------|-----------|
| 1 — Fundação em Go | ✅ Concluída | Interfaces, SQLite, router HTTP/SSE, i18n |
| 2 — Multimodalidade e LLMs | ✅ Concluída | Adapters DeepSeek/Maritaca/Ollama, roteador, sugestões |
| 3 — UI Web Universal | ✅ Concluída | React + Tailwind + Zustand |
| 4 — Desktop (Wails) | ✅ Concluída | App Windows/Linux/macOS |
| 5 — Android (gomobile + Kotlin) | ⬜ Em planejamento | APK com WebView + core Go |

---

## Principais funcionalidades

- 💬 **Chat multimodal** com respostas em streaming (letra por letra).
- 🎙️ **Voz**: gravação de áudio e leitura de respostas (TTS).
- 📎 **Anexos**: imagens (redimensionadas), PDFs (extração de texto), áudios.
- 🧠 **Roteamento inteligente**: tarefas simples vão para Ollama local; complexas para DeepSeek/Maritaca.
- 🔒 **Configuração frictionless**: chaves de API e preferências salvas localmente no SQLite.
- 🌐 **Bilingue**: pt-BR e espanhol.
- 💡 **Onboarding**: sugestões de tarefas na tela inicial.

---

## Arquitetura

```text
cutiazinha-monorepo/
 ┣ 📂 core/             (Go — regras de negócio)
 ┃ ┣ 📂 interfaces/     (Contratos: IAudio, ISTT, ITTS, ILLM, IStorage)
 ┃ ┣ 📂 brain/          (SQLite, prompts pt-BR, roteador de tarefas, sugestões)
 ┃ ┣ 📂 multimodal/     (Processadores io.Reader: imagens, PDFs, áudio)
 ┃ ┗ 📂 router/         (HTTP + SSE + CRUD de configurações)
 ┣ 📂 adapters/         (Implementações das interfaces)
 ┃ ┣ 📂 llm/            (deepseek, maritaca, ollama, llamacpp, colibri, airllm_proxy, generic)
 ┃ ┗ 📂 hardware/       (acesso a arquivos, microfone no desktop)
 ┣ 📂 ui-shared/        (React + Tailwind + Zustand — Frontend Universal)
 ┃ ┣ 📂 src/components/ (Layout, Sidebar, ChatArea, InputBar, SugestoesIniciais, ConfigModal)
 ┃ ┗ 📂 src/hooks/      (useChat, useConfig, useAudio)
 ┣ 📂 app-desktop/      (Wails — Desktop)
 ┗ 📂 app-android/      (Kotlin + WebView + gomobile bind)
```

### Fluxo de dados

1. Usuário digita/fala/anexa na UI.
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
| [Ollama](https://ollama.com) | Local | Local | Modelos locais pequenos |
| llama.cpp | Local | Local | Servidor local (em breve) |
| Colibri | Local | Local | Engine C puro (em breve) |
| AirLLM Proxy | Local | Local/Experimental | Serviço Python opcional |

---

## Como começar

### Pré-requisitos

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- (Opcional) [Wails CLI v2](https://wails.io/docs/gettingstarted/installation/) — para build desktop
- (Opcional) [Ollama](https://ollama.com) — para modelos locais

### Rodar o backend

```bash
cd cutiazinha-monorepo
go run ./core
```

O servidor inicia em `http://localhost:8080`.

### Rodar a UI web

```bash
cd cutiazinha-monorepo/ui-shared
npm install
npm run dev
```

Acesse `http://localhost:5173`.

### Build do desktop

```bash
cd cutiazinha-monorepo/app-desktop
wails build
```

O executável fica em `build/bin/`.

---

## Estrutura de pastas

```
cutiazinha-monorepo/
 ┣ 📂 adapters/         # Implementações de adapters
 ┣ 📂 app-android/      # Projeto Android (Fase 5)
 ┣ 📂 app-desktop/      # Projeto Wails (Fase 4)
 ┣ 📂 core/             # Núcleo Go
 ┣ 📂 docs/             # Documentação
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
- ⬜ Fase 5 — Android via gomobile + Kotlin

---

## Licença

A definir. Todo o código produzido é open source.

---

## Comunidade e contribuição

Contribuições são bem-vindas! Leia [`docs/desenvolvimento.md`](docs/desenvolvimento.md) para entender como colaborar.

---

**Feito com 💙 no Brasil, com olhos na China, para o mundo.**
