#!/usr/bin/env bash
# Sondagem de segurança do core da Cutiazinha (só localhost, só leitura).
# Sobe um core temporário com LLM falso e confere respostas esperadas.
# Uso: scripts/sondagem-seguranca.sh
set -euo pipefail

RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
TMP="$(mktemp -d)"
PORTA=$((19000 + RANDOM % 900))
TOKEN="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
BASE="http://127.0.0.1:${PORTA}"
FALHAS=0

limpa() { [[ -n "${PID:-}" ]] && kill "$PID" 2>/dev/null || true; rm -rf "$TMP"; }
trap limpa EXIT

go build -o "$TMP/core" "$RAIZ/core"
CUTIAZINHA_MOCK=1 CUTIAZINHA_DADOS="$TMP" CUTIAZINHA_TOKEN="$TOKEN" CUTIAZINHA_PORT="$PORTA" \
  "$TMP/core" >"$TMP/log" 2>&1 &
PID=$!
for _ in $(seq 1 50); do curl -fs "$BASE/api/health" >/dev/null 2>&1 && break; sleep 0.1; done

espera() { # nome, status esperado, curl args...
  local nome="$1" esperado="$2"; shift 2
  local obtido
  obtido="$(curl -s -o /dev/null -w '%{http_code}' "$@")"
  if [[ "$obtido" == "$esperado" ]]; then
    echo "✅ $nome ($obtido)"
  else
    echo "❌ $nome: esperado $esperado, veio $obtido"; FALHAS=$((FALHAS + 1))
  fi
}

AUT=(-H "Authorization: Bearer $TOKEN")
espera "health é público"                      200 "$BASE/api/health"
espera "config sem token"                      401 "$BASE/api/config"
espera "token errado"                          401 -H "Authorization: Bearer errado" "$BASE/api/config"
espera "token na query não vale"               401 "$BASE/api/config?token=$TOKEN"
espera "Host forjado (DNS rebinding)"          403 "${AUT[@]}" -H "Host: malicioso.exemplo" "$BASE/api/config"
espera "Origin de outro site"                  403 "${AUT[@]}" -H "Origin: https://malicioso.exemplo" "$BASE/api/config"
espera "CSRF com text/plain"                   401 -X POST -H "Content-Type: text/plain" -d '{"idioma":"es"}' "$BASE/api/config"
espera "chave de config desconhecida"          400 "${AUT[@]}" -X POST -H "Content-Type: application/json" -d '{"mcp_servidores":"[]"}' "$BASE/api/config"
espera "URL com usuário:senha"                 400 "${AUT[@]}" -X POST -H "Content-Type: application/json" -d '{"ollama_base_url":"http://a:b@localhost"}' "$BASE/api/config"
head -c 2000000 /dev/zero | tr '\0' 'a' | sed 's/^/{"idioma":"/; s/$/"}/' >"$TMP/grande.json"
espera "corpo gigante"                         413 "${AUT[@]}" -X POST -H "Content-Type: application/json" --data-binary "@$TMP/grande.json" "$BASE/api/config"
printf 'MZ\x90\x00binario' >"$TMP/falso.png"
espera "upload disfarçado de imagem"           415 "${AUT[@]}" -F "arquivo=@$TMP/falso.png;type=image/png" "$BASE/api/upload"
TRAV="$(curl -s -o "$TMP/trav" -w '%{http_code}' --path-as-is "$BASE/../../etc/passwd")"
if [[ "$TRAV" != "200" ]] && ! grep -q "root:" "$TMP/trav"; then echo "✅ caminho fora da UI bloqueado ($TRAV)"; else echo "❌ path traversal"; FALHAS=$((FALHAS + 1)); fi

CAB="$(curl -s -D - -o /dev/null "${AUT[@]}" "$BASE/api/health")"
for h in "X-Content-Type-Options: nosniff" "X-Frame-Options: DENY" "Referrer-Policy: no-referrer"; do
  if grep -qi "$h" <<<"$CAB"; then echo "✅ cabeçalho $h"; else echo "❌ falta $h"; FALHAS=$((FALHAS + 1)); fi
done

curl -s "${AUT[@]}" -X POST -H "Content-Type: application/json" -d '{"deepseek_api_key":"sk-sondagem-1234567890"}' "$BASE/api/config" >/dev/null
if curl -s "${AUT[@]}" "$BASE/api/config" | grep -q "sk-sondagem"; then
  echo "❌ chave de API apareceu em texto puro"; FALHAS=$((FALHAS + 1))
else
  echo "✅ chave de API mascarada"
fi

MODO="$(stat -c '%a' "$TMP/chave.mestra" 2>/dev/null || stat -f '%Lp' "$TMP/chave.mestra")"
if [[ "$MODO" == "600" ]]; then echo "✅ chave.mestra com permissão 600"; else echo "❌ chave.mestra com permissão $MODO"; FALHAS=$((FALHAS + 1)); fi

echo
if [[ $FALHAS -eq 0 ]]; then echo "🛡️  Tudo certo."; else echo "💥 $FALHAS problema(s)."; exit 1; fi
