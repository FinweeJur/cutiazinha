# Cutiazinha — comandos de verificação.
# `make verificar` roda tudo o que o CI roda (exceto govulncheck, que precisa de internet).

GO ?= go
UI := ui-shared

.PHONY: verificar go-teste go-fuzz go-estatica ui-teste ui-build e2e sondagem vuln demo

verificar: go-estatica go-teste go-fuzz ui-teste ui-build e2e sondagem
	@echo "🎉 Tudo verificado."

go-teste:
	$(GO) test -race -count=1 -cover ./...

go-fuzz:
	$(GO) test ./core/seguranca -run=^$$ -fuzz=FuzzDecifrar -fuzztime=8s
	$(GO) test ./adapters/llm -run=^$$ -fuzz=FuzzProcessarSSE -fuzztime=8s
	$(GO) test ./core/skills -run=^$$ -fuzz=FuzzInterpreta -fuzztime=8s

go-estatica:
	$(GO) vet ./...
	$(GO) run honnef.co/go/tools/cmd/staticcheck@latest ./...
	$(GO) run github.com/securego/gosec/v2/cmd/gosec@latest -quiet ./...

vuln:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

ui-teste:
	cd $(UI) && npx tsc -b && npm run lint && npm test

ui-build:
	cd $(UI) && npm run build

e2e: ui-build
	cd $(UI) && npm run test:e2e

sondagem:
	scripts/sondagem-seguranca.sh

# Interface + core com LLM falso, para experimentar sem instalar modelo.
demo: ui-build
	CUTIAZINHA_MOCK=1 CUTIAZINHA_UI_DIR=$(UI)/dist $(GO) run ./core
