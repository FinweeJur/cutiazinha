# Arquitetura do Cutiazinha

> Documentação técnica da arquitetura, padrões e decisões de design.

**Palavras-chave:** `arquitetura-hexagonal`, `go`, `react`, `wails`, `gomobile`, `sqlite`, `sse`, `multimodal`, `providers`.

---

## Visão geral

O Cutiazinha segue uma **arquitetura hexagonal** com separação clara entre:

1. **Core (regras de negócio)**: 100% Go, baixo consumo de RAM.
2. **Adapters**: implementações concretas de interfaces (LLMs, hardware).
3. **UI**: frontend web universal em React, reutilizado no desktop e Android.
4. **Empacotadores**: Wails (desktop) e gomobile + Kotlin (Android).

---

## Camadas

### 1. Core (`core/`)

#### Interfaces (`core/interfaces/`)

Contratos que desacoplam regras de negócio das implementações:

- `ILLM`: provedores de linguagem.
- `IStorage`: persistência local.
- `IAudio`, `ISTT`, `ITTS`: áudio, transcrição e texto-para-fala.

#### Brain (`core/brain/`)

- `storage.go`: persistência SQLite usando `modernc.org/sqlite` (pure Go, sem CGO).
- `roteador.go`: decide se a tarefa vai para modelo local ou remoto.
- `sugestoes.go`: sugestões de onboarding localizadas (pt-BR/es).
- `prompts.go`: system prompts parametrizáveis por idioma.

#### Multimodal (`core/multimodal/`)

- `imagem.go`: redimensiona imagens para ≤ 1024px usando stdlib.
- `pdf.go`: extrai texto de PDFs via streams.
- `audio.go`: valida e passa áudio em buffers.

#### Router (`core/router/`)

- `net/http` padrão.
- SSE para streaming de respostas.
- CRUD de configurações.
- Upload multipart.

### 2. Adapters (`adapters/`)

Implementações das interfaces:

- `adapters/llm/deepseek/`: DeepSeek API.
- `adapters/llm/maritaca/`: Maritaca AI API.
- `adapters/llm/ollama/`: Ollama local.
- `adapters/llm/llamacpp/`, `colibri/`, `airllm_proxy/`: stubs para futura integração.
- `adapters/llm/openai_client.go`: cliente genérico OpenAI-compatible reutilizável.

### 3. UI (`ui-shared/`)

- **Vite + React + TypeScript**.
- **Tailwind CSS v4** para estilos.
- **Zustand** para estado global.
- Fetch nativo para SSE/HTTP.

Componentes principais:

- `Layout`: estrutura sidebar + chat.
- `Sidebar`: histórico de conversas.
- `ChatArea`: exibição de mensagens.
- `InputBar`: entrada de texto, anexos e voz.
- `SugestoesIniciais`: cards de onboarding.
- `ConfigModal`: configurações de providers e idioma.

### 4. Empacotadores

#### Desktop (`app-desktop/`)

- Projeto Wails v2.
- Frontend é um symlink para `ui-shared/`.
- Core Go inicializado no `OnStartup` do Wails.
- UI embarcada se comunica com o core via HTTP localhost.

#### Android (`app-android/`)

- (Fase 5) Projeto Kotlin com WebView.
- Core Go compilado via gomobile bind em `.aar`.
- STT/TTS nativos do Android expostos via `@JavascriptInterface`.

---

## Decisões de design

### Por que Go no core?

- Baixo consumo de RAM (alinhado com PicoClaw).
- Binário único, fácil de empacotar.
- Wails e gomobile são nativos de Go.
- Stdlib robusta para HTTP, JSON, SQLite.

### Por que React na UI?

- Ecossistema maduro para componentes web.
- Fácil reutilização entre Wails e WebView Android.
- Tailwind e Zustand são leves.

### Por que SQLite?

- Banco de dados embutido, sem servidor separado.
- `modernc.org/sqlite` é pure Go (sem CGO).
- Ideal para persistência local de configurações e conversas.

### Por que SSE em vez de WebSocket?

- SSE é unidirecional e adequado para streaming de respostas do servidor.
- Menos complexo que WebSocket para este caso de uso.
- Funciona bem com proxies e Wails.

---

## Roteamento de tarefas

O `RoteadorTarefas` classifica tarefas em simples/complexas usando heurísticas:

**Simples** (vão para local/Ollama):
- resumir, traduzir, classificar, formatar, extrair, listar, definir, corrigir.
- mensagens curtas (< 120 caracteres).

**Complexas** (vão para remoto/DeepSeek/Maritaca):
- código, análise profunda, criatividade, raciocínio multi-etapas, multimodal.

O modo pode ser forçado via configuração: `auto`, `local`, `remoto`.

---

## i18n

Pacote `core/i18n/` centraliza:

- System prompts por idioma.
- Rótulos de UI por idioma.
- Normalização de códigos (`pt`, `pt-BR`, `es`, `es-ES`, `espanhol`).

A UI consulta `GET /api/sugestoes?idioma=pt-BR` e o core retorna sugestões localizadas.

---

## Segurança e privacidade

- Chaves de API salvas localmente no SQLite.
- Nenhum dado enviado para servidores do Cutiazinha.
- Formatos de arquivo processados via streams (não carregados inteiros na RAM).
- System prompts instruem o LLM a respeitar a privacidade do usuário.

---

## Referências

- [PicoClaw](https://github.com/sipeed/picoclaw)
- [Wails](https://wails.io/)
- [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile)
- [Ollama](https://ollama.com/)
- [DeepSeek API](https://platform.deepseek.com/)
- [Maritaca API](https://maritaca.ai/)
