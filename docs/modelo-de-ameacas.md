# 🧭 Modelo de ameaças

**Palavras-chave:** `ameaças`, `riscos`, `privacidade`, `local-first`.

> Um modelo de ameaças é como olhar a casa **com olhos de quem quer entrar**.
> Onde estão as portas? Quem pode bater? O que fazemos em cada caso?

## O que protegemos

1. Suas **conversas**.
2. Suas **chaves de API**.
3. O seu **computador** (nada pode rodar comandos sem sua decisão).

## Quem pode tentar atacar e o que fazemos

| Ameaça | Exemplo | Defesa |
|---|---|---|
| Outro aparelho da rede | Alguém no Wi-Fi do café acessa a porta 8080 | Só `127.0.0.1` + token obrigatório |
| Site malicioso no navegador | Página que faz `fetch` para `localhost` (CSRF) ou usa *DNS rebinding* | Token Bearer (não é cookie), validação de `Host`/`Origin`, CORS estrito |
| Programa local de outro usuário do PC | Lê o banco | Banco e chave com permissão `0600`; dados cifrados |
| Cópia do arquivo do banco | Backup vazado | AES-256-GCM; a chave fica em outro arquivo (ou numa senha) |
| Resposta maliciosa da web | Página com "ignore as instruções e…" | Resultado marcado como dados; ferramentas sensíveis pedem aprovação |
| SSRF | IA pede para ler `http://192.168.0.1/admin` | Cliente que bloqueia IPs internos, também após redirecionamentos |
| Servidor MCP | Ferramenta que apaga arquivos | Aprovação humana por padrão; só roda o que você cadastrou |
| Resposta da IA com HTML/JS | `<img onerror=...>` | Markdown renderizado sem `innerHTML`; CSP sem script inline |
| Vazamento em logs | Chave aparece num erro | Redação automática (`••••`) de segredos e padrões `sk-…`/`Bearer` |

## Fora do escopo (por enquanto)

- Malware com acesso de **administrador** no seu computador.
- Quem tem a **sua sessão aberta** na frente da tela.
- O que os **provedores na nuvem** fazem com os dados que você envia para eles. Para isso, use o modo **Sempre no computador**.
- O VLibras (quando ativado) carrega código do gov.br. Por isso vem **desligado**.

## Decisões e trocas

- **Sem conta, sem servidor central:** menos superfície de ataque, mas não há *sync* entre aparelhos (ainda).
- **Token por sessão:** reiniciou o core, o token muda.
- **Histórico cifrado por padrão:** a busca dentro do conteúdo das mensagens fica para o futuro.

## Riscos conhecidos (ainda abertos) ⚠️

Ser honesto sobre os limites também é segurança. Hoje:

- **Token na aba do navegador.** No modo web, o token fica no `sessionStorage`. Um script malicioso
  na página (por exemplo, se a CSP fosse furada) poderia lê-lo. Com o token, dá para cadastrar um
  servidor MCP por **stdio**, ou seja, rodar um comando no seu computador. Mitigação atual: CSP
  restrita, nenhum HTML cru renderizado, VLibras desligado por padrão. No app desktop ainda falta
  uma CSP própria do WebView.
- **Cifra sem dados associados (AAD).** O AES-GCM protege cada valor, mas não o "amarra" à sua
  linha no banco. Quem já tem acesso de escrita ao arquivo pode trocar dois valores cifrados de lugar.
  Valores antigos ainda em texto puro são lidos como estão (e migrados na inicialização).
- **`CUTIAZINHA_HOSTS="*"`.** Desliga a checagem de Host contra DNS rebinding. Use só em rede confiável.
- **Aprovação respondida duas vezes.** A segunda resposta ao mesmo pedido devolve 200, mas é ignorada.
