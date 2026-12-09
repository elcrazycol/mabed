SHELL := /bin/bash
CHAIN_DIR := chain
BIN := $(CHAIN_DIR)/build/mabed
DENOM := umbd
VERSION ?= 0.2.0
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS := -X github.com/cosmos/cosmos-sdk/version.Name=mabed \
           -X github.com/cosmos/cosmos-sdk/version.AppName=mabed \
           -X github.com/cosmos/cosmos-sdk/version.Version=$(VERSION) \
           -X github.com/cosmos/cosmos-sdk/version.Commit=$(COMMIT)

.PHONY: help build release dev init start stop status reset test vet fmt tidy clean proto dashboard demo-transfer payments-demo payment-flow recovery-demo checkout-demo token-demo nft-demo app-demo indexer indexer-db webhook-demo faucet dev-docker dev-down testnet-rehearse

help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

build: ## Build the mabed binary
	cd $(CHAIN_DIR) && go build -trimpath -ldflags "$(LDFLAGS)" -o build/mabed ./cmd/mabed

release: ## Build linux binaries and checksums into dist/
	mkdir -p dist
	cd $(CHAIN_DIR) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o ../dist/mabed-linux-amd64 ./cmd/mabed
	cd $(CHAIN_DIR) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o ../dist/mabed-linux-arm64 ./cmd/mabed
	cd dist && (command -v sha256sum >/dev/null && sha256sum mabed-linux-* || shasum -a 256 mabed-linux-*) > SHA256SUMS
	@echo "dist/: $(VERSION) $(COMMIT)"

dev: build init start ## Build, initialise and run a single-node devnet (foreground)

init: build ## Initialise the devnet home
	./scripts/devnet.sh init

start: ## Start the devnet (foreground)
	./scripts/devnet.sh start

stop: ## Stop the devnet
	./scripts/devnet.sh stop

status: ## Print devnet height
	./scripts/devnet.sh status

demo-transfer: ## Send a transfer from the SDK dev key to alice
	@TO=$$(cd $(CHAIN_DIR) && ./build/mabed keys show alice -a --keyring-backend test --home ../.devnet/node0) && \
	cd sdk-ts && pnpm install --silent && MABED_TO=$$TO pnpm transfer

payments-demo: ## Run the payment idempotency and fee cap demo
	./scripts/payments-demo.sh

recovery-demo: ## Run the account recovery and key rotation demo
	./scripts/recovery-demo.sh

checkout-demo: ## Run the TypeScript checkout example
	cd sdk-ts && pnpm install --silent && pnpm checkout

token-demo: ## Create, mint, freeze and burn an app token
	./scripts/token-demo.sh

nft-demo: ## Create a collection, mint, transfer and burn an NFT
	./scripts/nft-demo.sh

app-demo: ## Create an app, link assets, freeze and unfreeze
	./scripts/app-demo.sh

indexer: ## Run the indexer sidecar (make dev in another terminal)
	./scripts/indexer.sh

indexer-db: ## Start the Postgres container used by the indexer
	@docker inspect mabed-indexer-pg >/dev/null 2>&1 || docker run -d --name mabed-indexer-pg -e POSTGRES_USER=mabed -e POSTGRES_PASSWORD=mabed -e POSTGRES_DB=mabed -p 5433:5432 postgres:16
	@docker start mabed-indexer-pg >/dev/null 2>&1 || true
	@echo "postgres: postgres://mabed:mabed@127.0.0.1:5433/mabed"

webhook-demo: ## Register a webhook and receive a signed payment event
	cd sdk-ts && pnpm install --silent && pnpm webhook-demo

faucet: ## Serve the devnet faucet on http://127.0.0.1:8090
	cd $(CHAIN_DIR) && ./build/mabed faucet serve --from sdk-dev --home ../.devnet/node0 --keyring-backend test --chain-id mabed-devnet-1 --node tcp://127.0.0.1:26657 --listen 127.0.0.1:8090

testnet-rehearse: ## Run five validators in Docker against the public genesis flow
	./testnet/scripts/rehearse-docker.sh

dev-docker: ## Run node + faucet + indexer + postgres in one compose
	docker compose -f devnet/docker-compose.yml up --build

dev-down: ## Stop the compose dev environment
	docker compose -f devnet/docker-compose.yml down

dashboard: ## Run the developer dashboard (make dev in another terminal)
	@lsof -ti tcp:5173 -sTCP:LISTEN | xargs kill 2>/dev/null || true
	pnpm install --silent
	pnpm --filter @mabed/dashboard dev

reset: ## Wipe devnet state
	./scripts/devnet.sh reset

test: ## Run Go tests (chain + indexer + passkey spike)
	cd $(CHAIN_DIR) && go test ./...
	cd indexer && go test ./...
	cd spikes/passkey && go test ./...

proto: ## Regenerate Go code from proto definitions
	./scripts/proto.sh

vet: ## Static checks
	cd $(CHAIN_DIR) && go vet ./...

fmt: ## Format Go code
	cd $(CHAIN_DIR) && gofmt -w .

tidy: ## Tidy the chain module
	cd $(CHAIN_DIR) && go mod tidy

clean: reset ## Remove build artifacts and devnet state
	rm -rf $(CHAIN_DIR)/build indexer/build
