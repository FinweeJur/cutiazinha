# Guia de Providers — Cutiazinha

> Como configurar cada provedor de IA suportado pela Cutiazinha.

**Palavras-chave:** `deepseek`, `maritaca`, `ollama`, `llamacpp`, `colibri`, `airllm`, `api-key`.

---

## Ollama (recomendado para privacidade)

O Ollama roda modelos de IA localmente no seu computador.

### Instalação

O jeito mais fácil é o **assistente de primeiro uso** 🧭. Ele abre sozinho na primeira vez e também fica em **Configurações → Provedores de IA → Assistente do modelo local**:

- procura o Ollama em `http://localhost:11434` (ou no endereço de outro computador da casa) e verifica de novo a cada 5 segundos;
- mostra como instalar no seu sistema;
- baixa um modelo recomendado com barra de progresso: `llama3.2:3b` (padrão, ~2 GB), `qwen3:4b` (~2,5 GB, bom em português) ou `gemma3:4b` (~3,3 GB, pede 8 GB de RAM).
- não lista os modelos `-cloud` do Ollama: eles rodam no ollama.com, e não no seu computador. Se você escolher um desses como modelo local, a Cutiazinha o trata como **remoto** (e o modo "Sempre no computador" não o usa).

> ⚖️ **Pesos abertos ≠ software livre.** O Qwen 3 usa a licença **Apache 2.0** (livre). O Llama 3.2 (Llama Community License) e o Gemma 3 (Termos Gemma) deixam baixar e usar os pesos, mas têm **regras de uso** que a empresa pode mudar. O assistente mostra a licença ao lado de cada modelo.

Quem prefere o terminal:

1. Acesse [ollama.com](https://ollama.com) e instale para o seu sistema.
2. Baixe um modelo:
   ```bash
   ollama pull llama3.2:3b
   ```

### Configuração na Cutiazinha

- **Endereço do Ollama**: `http://localhost:11434`
- **Modelo local**: `llama3.2:3b` (ou outro que você tenha baixado)
- **Onde a IA roda**: `Sempre no computador` (padrão) ou `Automático`

### Quando usar

- Quando você quer privacidade total.
- Quando não tem chave de API paga.
- Quando a tarefa é simples (resumir, traduzir, classificar).

---

## DeepSeek

DeepSeek é uma IA chinesa com API compatível com OpenAI.

### Como obter chave

1. Acesse [platform.deepseek.com](https://platform.deepseek.com).
2. Crie uma conta e gere uma API Key.

### Configuração na Cutiazinha

- **Provedor remoto**: `deepseek`
- **DeepSeek API Key**: sua chave
- **Modelo remoto**: `deepseek-chat`

### Quando usar

- Tarefas complexas, código, raciocínio.
- Quando você quer respostas poderosas e estável.

---

## Maritaca AI

Maritaca é uma IA brasileira, muito boa para português.

### Como obter chave

1. Acesse [maritaca.ai](https://maritaca.ai).
2. Crie uma conta e gere uma API Key.

### Configuração na Cutiazinha

- **Provedor remoto**: `maritaca`
- **Maritaca API Key**: sua chave
- **Modelo remoto**: `sabia-3`

### Quando usar

- Textos em português brasileiro.
- Quando você prefere apoiar uma empresa brasileira.

---

## llama.cpp

O llama.cpp (licença MIT) roda modelos no formato GGUF com muito pouca memória. É uma alternativa livre ao Ollama.

### Configuração na Cutiazinha

1. Rode o servidor: `llama-server -m seu-modelo.gguf --port 8081`.
2. Em **Configurações → Provedores de IA**, preencha o **endereço do llama.cpp** (ex.: `http://localhost:8081`).

Ele conta como **local** quando o endereço é deste computador ou da sua rede de casa. O assistente de primeiro uso também o reconhece: com o llama.cpp respondendo, a Cutiazinha já fica pronta.

---

## Colibri (futuro)

Colibri é um engine C puro para rodar modelos grandes em hardware modesto.

### Como será configurado

- Instalar binário `coli`.
- Configurar caminho na Cutiazinha.

Status: adapter criado, integração via subprocesso planejada.

---

## AirLLM Proxy (experimental)

AirLLM permite rodar modelos enormes (70B+) em GPUs pequenas via Python.

### Configuração

- Rodar o servidor AirLLM Python localmente.
- Configurar URL proxy na Cutiazinha.

Status: experimental, não priorizado.

---

## Provider genérico (OpenAI-compatible)

Você pode usar qualquer API que siga o formato OpenAI.

### Configuração

Atualmente requer adaptação no código. Veja `adapters/llm/generic/`.

---

## Roteamento automático

A Cutiazinha pode escolher sozinho qual provider usar:

- **Tarefas simples** → Ollama local.
- **Tarefas complexas** → DeepSeek/Maritaca remoto.

Para ativar, mude **Onde a IA roda** para `Automático`. O padrão é `Sempre no computador` (local-first): nada sai da sua máquina sem você escolher.

---

## Segurança das chaves

- As chaves são salvas no SQLite local do seu dispositivo.
- Nunca compartilhe seu arquivo de banco de dados.
- Não commitamos chaves no Git.

---

## 🔁 Cadeia de fallback

Se um provedor falhar **antes da primeira palavra**, a Cutiazinha tenta o próximo e avisa na tela.

- A ordem padrão começa pelos **locais** (soberania primeiro 🏠).
- Para definir a ordem, use `cadeia_fallback` (nomes separados por vírgula, por exemplo `Ollama,Maritaca`).
- Para desligar, use `fallback_ativo=0` (ou desmarque em **Configurações → Provedores de IA**).
- No modo **Sempre no computador**, a cadeia **nunca** inclui um provedor na nuvem.

## 🎙️ Transcrição de voz local (whisper.cpp)

1. Instale o [whisper.cpp](https://github.com/ggml-org/whisper.cpp) (livre, MIT) e baixe um modelo (por exemplo, `ggml-base.bin`, que entende português).
2. Rode o servidor: `whisper-server -m models/ggml-base.bin --port 8082`.
3. Em **Configurações → Ferramentas**, informe `http://localhost:8082`.

Sem esse servidor, o microfone avisa e explica como instalar. Nenhum áudio vai para a nuvem.

## 🔎 Busca web livre

- **DuckDuckGo (HTML):** funciona sem chave e sem cadastro.
- **SearXNG:** metabuscador livre (AGPL) que você mesmo pode hospedar. Por exemplo: `docker run -p 8888:8080 searxng/searxng`. Ative o formato `json` no `settings.yml` e informe a URL.

## 🧪 Modo demonstração

`CUTIAZINHA_MOCK=1` cria dois provedores falsos ("Demo local" e "Demo remoto"), que repetem a sua mensagem. É útil para testar a interface sem instalar nenhum modelo.
