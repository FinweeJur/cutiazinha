# Guia para Iniciantes — Cutiazinha

> Este guia é para quem **não é programador** e quer instalar e usar o Cutiazinha no computador.

## O que é o Cutiazinha?

O **Cutiazinha** é um assistente de IA no seu computador. Ele funciona parecido com o ChatGPT ou o Google Gemini, mas com algumas diferenças importantes:

- **Mais privado**: suas conversas ficam no seu computador, não na nuvem de grandes empresas americanas.
- **Mais leve**: roda em computadores mais simples e até em celulares antigos.
- **Multimodal**: você pode mandar texto, falar pelo microfone, enviar fotos e PDFs.
- **Bilingue**: fala português brasileiro e espanhol nativamente.

## O que você precisa

### Para usar no computador (Windows)

1. Um computador com Windows 10 ou 11.
2. O arquivo `app-desktop.exe` (o instalador do Cutiazinha).

Se você não tiver o arquivo, peça para alguém da equipe gerar o build, ou siga as instruções técnicas em [`desenvolvimento.md`](desenvolvimento.md).

### Para usar pela internet (modo desenvolvedor)

1. O Cutiazinha rodando em segundo plano.
2. Um navegador (Chrome, Edge, Firefox).

---

## Como instalar no Windows

1. **Baixe o arquivo** `app-desktop.exe`.
2. **Clique duas vezes** no arquivo.
3. Se o Windows mostrar uma tela de segurança, clique em **"Mais informações"** e depois em **"Executar assim mesmo"**.
4. A janela do Cutiazinha vai abrir.

Pronto! Não precisa instalar nada mais.

---

## Tela inicial

Quando você abre o Cutiazinha, vê:

- **Barra lateral esquerda**: histórico das conversas.
- **Área central**: sugestões de tarefas (cards coloridos).
- **Barra inferior**: campo para digitar, botão de anexo `[+]` e botão de microfone `🎤`.

### Sugestões de tarefas

Na primeira tela, você verá cards como:

- 📄 Resumir um PDF
- ✍️ Revisar um texto
- 💻 Criar código
- 🌐 Traduzir
- 📚 Explicar como tutorial
- 📝 Organizar notas
- 💡 Gerar ideias
- ✉️ Responder e-mail

Clique em qualquer um desses cards e o Cutiazinha já preenche uma sugestão de mensagem para você.

---

## Como conversar

1. Clique na barra inferior onde diz **"Digite sua mensagem..."**.
2. Escreva sua pergunta ou tarefa.
3. Aperte **Enter** (ou clique em **Enviar**).
4. A resposta aparece letra por letra, em tempo real.

Exemplos de perguntas:

- "Resuma este PDF que vou enviar."
- "Escreva um e-mail pedindo licença médica."
- "Explique como se eu tivesse 10 anos o que é inteligência artificial."
- "Traduza este texto para o espanhol."

---

## Como enviar arquivos

1. Clique no botão **+** (anexo) na barra inferior.
2. Escolha uma imagem, um PDF ou um áudio.
3. Escreva o que você quer que o Cutiazinha faça com o arquivo.
4. Envie.

**Dica**: fotos de documentos e prints funcionam bem. PDFs grandes são lidos aos poucos, sem travar o computador.

---

## Como usar a voz

1. Clique no botão do **microfone** 🎤.
2. Fale perto do microfone.
3. Clique no microfone novamente para parar.
4. O Cutiazinha transcreve o que você falou e responde.

A resposta também pode ser lida em voz alta automaticamente, dependendo da configuração.

---

## Configurações

Clique no ícone de **engrenagem** ⚙️ no canto superior direito.

Você pode configurar:

- **Idioma**: português ou espanhol.
- **Modo de roteamento**:
  - **Automático**: o Cutiazinha decide sozinho se usa o computador ou a internet.
  - **Sempre local**: usa só o Ollama no seu computador.
  - **Sempre remoto**: usa só a internet (DeepSeek/Maritaca).
- **DeepSeek API Key**: chave da API DeepSeek (opcional).
- **Maritaca API Key**: chave da API Maritaca (opcional).
- **URL Ollama**: endereço do Ollama, geralmente `http://localhost:11434`.
- **Modelo remoto**: qual modelo usar na internet, ex: `deepseek-chat`.

---

## O que é cada provider?

- **Ollama**: roda modelos de IA no seu próprio computador. É gratuito, mas precisa instalar o Ollama separadamente.
- **DeepSeek**: IA chinesa pela internet. Rápida e barata.
- **Maritaca**: IA brasileira pela internet. Boa para português.

Se você não configurar nenhuma chave de API, o Cutiazinha tenta usar o Ollama local. Se o Ollama não estiver instalado, ele mostra uma mensagem de erro amigável.

---

## Dúvidas comuns

### O app não abre

- Verifique se você baixou o arquivo correto para Windows (`app-desktop.exe`).
- Tente executar como administrador (clique direito → Executar como administrador).

### As respostas estão muito lentas

- Se estiver usando Ollama local, o computador pode estar processando. Tente um modelo menor.
- Se estiver usando DeepSeek/Maritaca, a velocidade depende da sua internet.

### Quero mudar o idioma

- Vá em Configurações ⚙️ e escolha **Português** ou **Espanhol**.

### É seguro?

- Suas conversas ficam no banco de dados local do seu computador.
- Chaves de API são salvas localmente.
- Nada é enviado para servidores do Cutiazinha — só para os providers que você configurar.

---

## Próximos passos

- Explore as sugestões de tarefas.
- Configure uma chave de API se quiser respostas mais poderosas.
- Leia o [`README.md`](../README.md) para informações técnicas.
