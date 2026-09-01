# Guia de Desenvolvimento — Cutiazinha

> Como configurar o ambiente, rodar, testar e contribuir com o projeto.

**Palavras-chave:** `dev`, `setup`, `go`, `node`, `wails`, `testes`, `contribuição`.

---

## Pré-requisitos

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [Git](https://git-scm.com/)
- (Opcional) [Wails CLI v2](https://wails.io/docs/gettingstarted/installation/)
- (Opcional) [Android Studio](https://developer.android.com/studio) + NDK — para Fase 5

---

## Clone e estrutura

```bash
git clone <repo>
cd cutiazinha-monorepo
```

Estrutura:

```
cutiazinha-monorepo/
 ┣ core/          # Go
 ┣ adapters/      # Go
 ┣ ui-shared/     # React + TS
 ┣ app-desktop/   # Wails
 ┣ app-android/   # Kotlin (Fase 5)
 ┗ docs/          # Documentação
```

---

## Rodar o backend

```bash
cd cutiazinha-monorepo

# Baixar dependências
go mod tidy

# Rodar testes
go test ./...

# Subir servidor
go run ./core
```

Servidor em `http://localhost:8080`.

Variáveis de ambiente:

- `CUTIAZINHA_PORT`: porta do servidor (padrão: 8080).
- `CUTIAZINHA_DB`: caminho do SQLite (padrão: `cutiazinha.db`).

---

## Rodar a UI web

```bash
cd cutiazinha-monorepo/ui-shared
npm install
npm run dev
```

Acesse `http://localhost:5173`.

O `vite.config.ts` já tem proxy para `/api` no backend Go.

---

## Rodar testes da UI

```bash
cd cutiazinha-monorepo/ui-shared
npm run build
```

Build deve completar sem erros.

---

## Build do desktop

```bash
cd cutiazinha-monorepo/app-desktop
wails build
```

Executável em `build/bin/`.

Para desenvolvimento com hot-reload:

```bash
wails dev
```

---

## Padrões de código

### Go

- Nomes em português brasileiro para conceitos de negócio (`Mensagem`, `Conversa`, `Roteador`).
- Interfaces em inglês (`ILLM`, `IStorage`) para compatibilidade com convenções Go.
- Sempre usar `io.Reader`/`io.Copy` para streams; nunca `os.ReadFile`/`ioutil.ReadAll` em arquivos grandes.
- Testes em pacotes `_test`.

### TypeScript/React

- Componentes funcionais com hooks.
- Tipos em `types/index.ts`.
- Estado global no Zustand.
- Requisições em `api/api.ts`.
- UI em português/español; nomes de variáveis de UI em pt-BR.

### Commits

- Mensagens em português.
- Formato: `<área>: <ação>` (ex: `core: adiciona roteador de tarefas`).

---

## Como contribuir

1. Faça um fork do repositório.
2. Crie uma branch: `git checkout -b minha-feature`.
3. Faça as alterações com testes.
4. Rode `go test ./...` e `npm run build`.
5. Abra um Pull Request descrevendo o que mudou.

---

## Adicionar um novo provider LLM

1. Crie um pacote em `adapters/llm/<nome>/`.
2. Implemente `interfaces.ILLM`.
3. Adicione a criação no `montarRoteador` de `core/main.go` e `app-desktop/app.go`.
4. Documente em [`providers.md`](providers.md).

---

## Adicionar um novo idioma

1. Edite `core/i18n/i18n.go`.
2. Adicione constante `Idioma`, system prompt e textos de UI.
3. Atualize `NormalizaIdioma`.
4. Adicione opção no `ConfigModal` da UI.
5. Atualize [`guia-iniciantes.md`](guia-iniciantes.md).

---

## Links úteis

- [Arquitetura](arquitetura.md)
- [Providers](providers.md)
- [Roadmap](roadmap.md)
- [README](../README.md)
