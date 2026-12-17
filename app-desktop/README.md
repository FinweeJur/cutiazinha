# 🦝 Cutiazinha Desktop (Wails v2)

O app desktop junta o **core em Go** e a **interface `ui-shared/`** num executável só.

## Como funciona

- O core sobe em `127.0.0.1`, numa **porta aleatória** (ou em `CUTIAZINHA_PORT`).
- A interface descobre a URL e o **token de sessão** pelos bindings `CoreURL()` e `CoreToken()`. O token nunca passa pela rede.
- O `wails.json` usa `../ui-shared` como frontend. Não há cópia da interface aqui.
- Os dados ficam na pasta de configuração do sistema (`Cutiazinha/`), com o banco cifrado e a `chave.mestra`.

## Desenvolvimento

```bash
wails dev
```

## Build

```bash
wails build
```

O build roda `npm run build:desktop` em `ui-shared/`, que gera `frontend/dist`. O executável fica em `build/bin/`.
