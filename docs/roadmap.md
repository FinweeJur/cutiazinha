# Roadmap — Cutiazinha

> Fases de desenvolvimento e próximos passos do projeto.

**Palavras-chave:** `roadmap`, `fases`, `mvp`, `desktop`, `android`, `multimodal`.

---

## Fases concluídas

### ✅ Fase 1 — Fundação em Go (O Cérebro)

- Módulo Go inicializado.
- Interfaces `IAudio`, `ISTT`, `ITTS`, `ILLM`, `IStorage`.
- Roteador HTTP com SSE e CRUD de configurações.
- Persistência SQLite com `modernc.org/sqlite`.
- System prompt em pt-BR.
- Testes básicos.

### ✅ Fase 2 — Multimodalidade e LLMs (O Motor)

- Cliente OpenAI genérico com streaming SSE.
- Adapters DeepSeek, Maritaca, Ollama.
- Roteador de tarefas simples/complexas.
- Processamento de imagens, PDFs e áudio via streams.
- Endpoint de sugestões de onboarding.
- Stubs para llama.cpp, Colibri e AirLLM Proxy.

### ✅ Fase 3 — UI Web Universal (A Face)

- Vite + React + TypeScript.
- Tailwind CSS v4.
- Zustand para estado global.
- Componentes: Layout, Sidebar, ChatArea, InputBar, SugestoesIniciais, ConfigModal.
- Hooks: useChat, useConfig, useAudio.
- Build estático gerado em `ui-shared/dist/`.

### ✅ Fase 4 — Empacotamento Desktop (Wails)

- Projeto Wails v2 criado.
- Frontend substituído por symlink para `ui-shared/`.
- Core Go inicializado no `OnStartup`.
- Binding `CoreURL()` para UI embarcada.
- Build de `app-desktop.exe` funcionando.

---

## Fases em andamento / futuras

### ⬜ Fase 5 — Empacotamento Android (Gomobile + Kotlin)

- Criar projeto Android Studio em `app-android/`.
- Compilar core Go em `.aar` via `gomobile bind`.
- WebView carregando build estático do `ui-shared/`.
- STT/TTS nativos via `SpeechRecognizer` e `TextToSpeech`.
- Expor funções nativas via `@JavascriptInterface`.

---

## Melhorias planejadas

### Curto prazo

- [ ] Implementar adapter llama.cpp completo.
- [ ] Implementar adapter Colibri via subprocesso.
- [ ] Salvar histórico de conversas no SQLite.
- [ ] Editar/excluir conversas na sidebar.
- [ ] Preview de imagens no chat.

### Médio prazo

- [ ] Suporte a modelos de visão (enviar imagem para LLM multimodal).
- [ ] Roteador de tarefas com modelo de classificação local.
- [ ] Modo assistente contínuo (wake word opcional).
- [ ] Exportar/importar conversas.

### Longo prazo

- [ ] Sync de conversas entre dispositivos (p2p ou servidor opcional).
- [ ] Plugins/skills estilo PicoClaw.
- [ ] Suporte a mais idiomas.

---

## Como acompanhar

- Veja o [`README.md`](../README.md) para status geral.
- Veja [`desenvolvimento.md`](desenvolvimento.md) para contribuir.
