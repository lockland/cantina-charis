.ONESHELL:
.PHONY: help deps dev run server client test tests build build-windows clean clean-go-cache

# cgo (SQLite) link needs a lot of free space on the filesystem that holds $TMPDIR (often /tmp) and the output binary.
# If `go run` / `go build` fails with "collect2: error: ld returned 1", check `df -h` — free space on /
# (e.g. `go clean -cache`, remove old images, journal vacuum). This Makefile forces TMPDIR/GOTMPDIR to .gotmp/
# so a full /tmp alone is not the only failure mode.
GOTMPDIR := $(abspath .gotmp)
GO_LDFLAGS := -ldflags="-s -w"
GO_ENV := TMPDIR="$(GOTMPDIR)" GOTMPDIR="$(GOTMPDIR)"

help:
	@echo "Alvos disponíveis:"
	@echo "  make deps         - Instala as dependências do Node (client) e do Go"
	@echo "  make dev          - Sobe backend (nodemon + Go) e frontend (yarn dev) juntos"
	@echo "  make run          - Sobe apenas o backend com nodemon"
	@echo "  make client       - Sobe apenas o frontend (yarn dev)"
	@echo "  make test         - Roda os testes do Go"
	@echo "  make build        - Gera build Linux/atual em dist/"
	@echo "  make build-windows- Gera build Windows (cross-compile CGO) em dist/"
	@echo "  make clean        - Remove dist/ e .gotmp/"
	@echo "  make clean-go-cache - Limpa o cache de build do Go"

# Yarn no client e módulos Go no módulo raiz. Roda antes do build para o
# deploy funcionar numa máquina sem node_modules nem cache do Go.
deps:
	if ! command -v yarn >/dev/null 2>&1; then
		echo "Yarn é necessário para gerar o frontend. Instale o Yarn e execute de novo." >&2
		exit 1
	fi
	if ! command -v go >/dev/null 2>&1; then
		echo "Go é necessário para gerar o servidor. Instale o Go e execute de novo." >&2
		exit 1
	fi
	if ! command -v gcc >/dev/null 2>&1; then
		echo "gcc é necessário para o SQLite (cgo). Instale um compilador C e execute de novo." >&2
		exit 1
	fi
	(cd client && yarn install --frozen-lockfile --check-files)
	go mod download
	go mod verify

test tests:
	mkdir -p "$(GOTMPDIR)"
	cd server && $(GO_ENV) go test $(GO_LDFLAGS) ./...

server run:
	mkdir -p "$(GOTMPDIR)"
	cd server
	$(GO_ENV) nodemon -e go --watch './**/*.go' --signal SIGTERM --exec 'go run ./main.go'

client:
	cd client && yarn dev

dev:
	mkdir -p "$(GOTMPDIR)"
	trap 'kill 0' INT TERM
	(cd server && $(GO_ENV) nodemon -e go --watch './**/*.go' --signal SIGTERM --exec 'go run ./main.go') &
	(cd client && yarn dev) &
	wait

build: deps
	rm -rf dist/views dist/cantina-charis
	mkdir -p dist "$(GOTMPDIR)"
	cd client && yarn build && cd -
	cd server && $(GO_ENV) go build $(GO_LDFLAGS) -o ../dist/cantina-charis main.go

# Frees the Go build cache (often 1GB+). Use when / is nearly full and linking fails.
clean-go-cache:
	go clean -cache

clean:
	rm -rf dist .gotmp

build-windows: deps
	mkdir -p "$(GOTMPDIR)"
	rm -rf dist/views
	cp -a Start.cmd dist/
	cp -a backup.cmd dist/
	cd client && yarn build && cd -
	cd server && $(GO_ENV) GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CXX=x86_64-w64-mingw32-g++ CC=x86_64-w64-mingw32-gcc go build $(GO_LDFLAGS) -o ../dist/cantina-charis.exe main.go
