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
- Frontend do Wails aponta para `ui-shared/` via `wails.json` (cópia duplicada removida).
- Core Go inicializado no `OnStartup`.
- Binding `CoreURL()` para UI embarcada.
- Build de `app-desktop.exe` funcionando.

### ✅ Fase 4.5 — Segurança, histórico, ferramentas e acessibilidade

- Criptografia AES-256-GCM em repouso (chaves, MCP e histórico) e chave mestra local (ou senha com Argon2id).
- Core só em `127.0.0.1`, token de sessão, validação de Host/Origin, CSP, limites e rate limit.
- Histórico de conversas no SQLite (renomear, apagar, exportar e importar com senha).
- Cadeia de fallback (local primeiro) e uso de tokens por conversa.
- Tool calling com aprovação humana: busca web livre (DuckDuckGo/SearXNG), ler página, skills `SKILL.md` e MCP.
- Comparação anônima entre modelos com placar, e presets em PT-BR.
- Transcrição local com whisper.cpp; adapters llama.cpp e Ollama sobre o cliente compatível com OpenAI.
- UI acessível (WCAG 2.2 AA): temas, alto contraste, fonte até 200%, leitor de tela, teclado, VLibras opcional.
- Testes: Go (race, fuzz, integração), vitest, Playwright + axe, sondagem de segurança e CI.
- Subagentes revisores em `.claude/agents/`.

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

- [x] Implementar adapter llama.cpp completo.
- [ ] Implementar adapter Colibri via subprocesso.
- [x] Salvar histórico de conversas no SQLite.
- [x] Editar/excluir conversas na sidebar.
- [ ] Preview de imagens no chat.

### Médio prazo

- [ ] Suporte a modelos de visão (enviar imagem para LLM multimodal).
- [ ] Roteador de tarefas com modelo de classificação local.
- [ ] Modo assistente contínuo (wake word opcional).
- [x] Exportar/importar conversas.

### Longo prazo

- [ ] Sync de conversas entre dispositivos (p2p ou servidor opcional).
- [x] Plugins/skills estilo PicoClaw (skills + MCP).
- [ ] Suporte a mais idiomas.
- [ ] Busca no conteúdo do histórico cifrado.
- [ ] Mensagens de erro do core traduzidas (hoje só em PT-BR).

---

## Como acompanhar

- Veja o [`README.md`](../README.md) para status geral.
- Veja [`desenvolvimento.md`](desenvolvimento.md) para contribuir.
