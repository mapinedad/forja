# Forja — tareas de desarrollo. Requiere Go (versión en go.mod) y Node LTS.
# Sin inlining (-l): el WASM ocupa un 12 % menos (2522 → 2215 KB gzip, medido el 2026-12-27);
# el emulador no es sensible a esa pérdida de velocidad. Decisión D16 en docs/ESTADO.md.
GOFLAGS_WASM := -trimpath -gcflags=all=-l -ldflags="-s -w"
GOROOT := $(shell go env GOROOT)
# Módulos del motor WASM (D22): uno por grupo de rutas. Deben coincidir con mission.Modulos.
MODULOS := prereq contenedores
FUZZTIME ?= 30s

.PHONY: all build wasm web test test-modulos test-race fuzz vet matriz matriz-check budgets e2e test-real licencias clean

all: build web

build:
	go build -trimpath -o bin/forja ./cmd/forja

wasm:
	mkdir -p web/gen
	rm -f web/gen/forja*.wasm
	for m in $(MODULOS); do GOOS=js GOARCH=wasm go build $(GOFLAGS_WASM) -tags forja_$$m -o web/gen/forja-$$m.wasm ./cmd/forja-wasm || exit 1; done
	cp "$(GOROOT)/lib/wasm/wasm_exec.js" web/gen/wasm_exec.js
	go run ./cmd/forja-catalogo -paquetes web/gen > web/gen/misiones.json

web: wasm
	cd web && npm ci --no-audit --no-fund
	bash scripts/licencias-terceros.sh > web/gen/LICENCIAS-TERCEROS.txt
	cd web && npm run typecheck && npm run build
	rm -rf cmd/forja/webdist/* && cp -r web/dist/. cmd/forja/webdist/ && git checkout -- cmd/forja/webdist/LEEME.txt 2>/dev/null || true

vet:
	@test -z "$$(gofmt -l .)" || (echo "gofmt pendiente:"; gofmt -l .; exit 1)
	go vet ./...
	@echo "Ningún módulo WASM debe depender de os/exec ni net:"
	@for m in $(MODULOS); do ! GOOS=js GOARCH=wasm go list -tags forja_$$m -deps ./cmd/forja-wasm | grep -E '^(os/exec|net|net/http)$$' || exit 1; done
	@echo "El módulo prereq no debe incluir Docker ni Kubernetes, ni el de contenedores Git ni jq:"
	@! GOOS=js GOARCH=wasm go list -tags forja_prereq -deps ./cmd/forja-wasm | grep -E '/internal/emu/(docker|kube)$$'
	@! GOOS=js GOARCH=wasm go list -tags forja_contenedores -deps ./cmd/forja-wasm | grep -E '/internal/emu/(git|jq)$$'

test: test-modulos
	go test ./...

# Cada módulo se prueba por separado: sus misiones pasan con solo sus emuladores.
test-modulos:
	for m in $(MODULOS); do go test -count=1 -tags forja_$$m ./internal/emu/ ./internal/api/ ./internal/golden/ || exit 1; done

test-race:
	go test -race -short ./...

fuzz:
	go test -run='^$$' -fuzz=FuzzShell -fuzztime=$(FUZZTIME) ./internal/emu/shell
	go test -run='^$$' -fuzz=FuzzParsePath -fuzztime=$(FUZZTIME) ./internal/check
	go test -run='^$$' -fuzz=FuzzEval -fuzztime=$(FUZZTIME) ./internal/check
	go test -run='^$$' -fuzz=FuzzParse -fuzztime=$(FUZZTIME) ./internal/mission
	go test -run='^$$' -fuzz=FuzzImportar -fuzztime=$(FUZZTIME) ./internal/progress
	go test -run='^$$' -fuzz=FuzzExec -fuzztime=$(FUZZTIME) ./internal/emu
	go test -run='^$$' -fuzz=FuzzServidor -fuzztime=$(FUZZTIME) ./internal/server
	go test -run='^$$' -fuzz=FuzzRingBuffer -fuzztime=$(FUZZTIME) ./internal/limits
	go test -run='^$$' -fuzz=FuzzValidar -fuzztime=$(FUZZTIME) ./internal/yamlseguro
	go test -run='^$$' -fuzz=FuzzJq -fuzztime=$(FUZZTIME) ./internal/emu/jq

matriz:
	go run ./cmd/forja-matriz

matriz-check:
	go run ./cmd/forja-matriz --check

budgets:
	cd web && npm run presupuesto

e2e:
	cd web && npx playwright test

test-real: build
	bash test/real/misiones.sh test/golden-capturado
	bash test/real/seguridad.sh
	bash test/real/docker-comandos.sh test/golden-capturado
	FORJA_GOLDEN_DIR=$(CURDIR)/test/golden-capturado go test ./internal/golden/ -run 'TestEmuladorIgualQueReal|TestDockerComandosIgualQueReal' -v

licencias:
	cd web && npm run licencias

clean:
	rm -rf bin web/dist web/gen web/dist-test test/golden-capturado
