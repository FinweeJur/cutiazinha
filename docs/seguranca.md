# 🔒 Segurança e criptografia

**Palavras-chave:** `segurança`, `criptografia`, `AES-GCM`, `Argon2id`, `token`, `SSRF`, `CSP`, `privacidade`.

> Pense na Cutiazinha como uma **casa com chave própria**.
> A porta (o core) só abre para quem tem a chave da sessão.
> O cofre (o banco SQLite) guarda tudo cifrado.
> E a chave do cofre fica com você, no seu computador.

---

## 1. O que fica guardado e como

| O quê | Onde | Proteção |
|---|---|---|
| Chaves de API (DeepSeek, Maritaca…) | `cutiazinha.db` | **AES-256-GCM** (prefixo `v1:`) |
| Servidores MCP (com variáveis de ambiente) | `cutiazinha.db` | **AES-256-GCM** |
| Conversas (títulos e mensagens) | `cutiazinha.db` | **AES-256-GCM**, ligado por padrão (`criptografar_historico`) |
| Chave mestra | `chave.mestra` | arquivo `0600`, pasta `0700` |
| Exportação protegida | arquivo `.json` | AES-256-GCM com chave derivada da sua senha por **Argon2id** |

A pasta de dados é `CUTIAZINHA_DADOS` ou, por padrão, a pasta de configuração do sistema (`~/.config/Cutiazinha` no Linux).

### Chave mestra ou senha?

- **Padrão:** a chave mestra (32 bytes aleatórios) é criada na primeira execução.
  Quem copia só o `cutiazinha.db` **não lê nada**.
- **Com senha:** defina `CUTIAZINHA_SENHA`. A chave passa a ser derivada da senha por Argon2id (o sal fica em `chave.sal`) e não fica gravada em disco.

> ⚠️ Perdeu a `chave.mestra` (ou a senha)? Os dados cifrados **não voltam**.
> Faça backup com **Configurações → Privacidade → Exportar conversas**.

Valores antigos que estavam em texto puro são **migrados e cifrados automaticamente** na primeira execução.

---

## 2. Quem pode falar com o core

O core é um servidor HTTP local. Ele fica protegido assim:

1. **Escuta só em `127.0.0.1`** (`CUTIAZINHA_HOST` muda isso, com aviso no terminal).
2. **Token de sessão** aleatório, exigido em `Authorization: Bearer` em todo `/api/*` (menos `/api/health`).
   - No desktop, o token passa pelo binding do Wails e **nunca pela rede**.
   - No navegador, ele chega no fragmento `#token=...`, que não vai para o servidor nem para logs. A UI guarda o token no `sessionStorage` e limpa a URL.
3. **Host validado** contra *DNS rebinding*, e **CORS estrito** (só a origem da UI).
4. **Limites:** corpo JSON limitado por rota (de 4 KB a 4 MB no chat), upload de até 25 MB, importação de até 50 MB, timeouts e limite de taxa por IP.
5. **Cabeçalhos:** `Content-Security-Policy` sem script inline, `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: no-referrer`.
6. **Configuração por lista permitida:** chaves desconhecidas são recusadas, URLs são validadas (sem `usuário:senha@`) e os segredos voltam **mascarados** (`••••1234`).
7. **SSE em JSON:** cada pedaço da resposta vai como JSON, o que impede injeção de eventos.
8. **Uploads:** o tipo real é detectado pelo conteúdo (`http.DetectContentType`), não pelo nome.

---

## 3. A IA usando ferramentas

- **Busca web e leitura de páginas** usam um cliente **anti-SSRF**. Ele bloqueia IPs privados, loopback, link-local e CGNAT, inclusive depois de redirecionamentos e da resolução de DNS.
- **Ferramentas sensíveis pedem sua autorização** numa janela própria. Sem resposta em 2 minutos, a ferramenta **não** roda.
- O resultado de uma ferramenta volta para a IA marcado como **dados, não instruções**. Isso reduz a injeção de prompt.
- **MCP:** só roda o comando que **você** cadastrou. O modelo nunca escolhe o que executar. O processo recebe um ambiente mínimo (`PATH`, `HOME`… e as variáveis que você definiu).
- **Skills** são só texto. Nenhum script de skill é executado.

---

## O que sai do seu computador 🌐

Pense numa casa: por padrão, as conversas **não saem do quintal**. Só saem quando você abre o portão:

| Recurso | O que sai | Para onde |
|---|---|---|
| Modelo local (Ollama, llama.cpp) | nada | fica no seu computador |
| Modelo remoto (Maritaca, DeepSeek, genérico) | suas mensagens e o prompt de sistema | o servidor da empresa |
| Busca web | o termo buscado | DuckDuckGo ou a sua instância SearXNG |
| Ler página | o endereço da página (com aprovação) | o site |
| VLibras (desligado por padrão) | o texto a traduzir | servidores do gov.br |
| Baixar modelo (assistente de primeiro uso) | o nome do modelo | o seu Ollama, que baixa do repositório público de modelos do Ollama (o repositório vê o seu IP; o app do Ollama também procura atualizações no ollama.com) |
| Transcrição de voz (whisper.cpp) | o áudio | o servidor whisper que você configurou (normalmente local) |

O modo **local** ("Sempre no computador") é o **padrão**: o core recusa provedores remotos e desliga a busca web. Para usar a nuvem, você precisa escolher isso nas Configurações.
Para a LGPD: o Cutiazinha não coleta nada. Quem trata dados é o provedor remoto que você escolher.

## 4. Como verificar

```bash
make verificar
```

Ou só a sondagem de segurança (sobe um core temporário e testa 401, 403, 413, 415, CSP, máscara e permissões):

```bash
scripts/sondagem-seguranca.sh
```

Veja também o [modelo de ameaças](modelo-de-ameacas.md).

## 5. Encontrou uma falha?

Abra uma *issue* **sem** detalhes de exploração e peça um contato privado. Agradecemos de coração 💙
