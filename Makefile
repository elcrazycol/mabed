SHELL := /bin/bash
CHAIN_DIR := chain
BIN := $(CHAIN_DIR)/build/mabed
DENOM := umbd

.PHONY: help build dev init start stop status reset test vet fmt tidy clean proto dashboard demo-transfer payments-demo payment-flow recovery-demo checkout-demo token-demo nft-demo app-demo

help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

build: ## Build the mabed binary
	cd $(CHAIN_DIR) && go build -o build/mabed ./cmd/mabed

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

dashboard: ## Run the developer dashboard (make dev in another terminal)
	@lsof -ti tcp:5173 -sTCP:LISTEN | xargs kill 2>/dev/null || true
	pnpm install --silent
	pnpm --filter @mabed/dashboard dev

reset: ## Wipe devnet state
	./scripts/devnet.sh reset

test: ## Run Go tests (chain + passkey spike)
	cd $(CHAIN_DIR) && go test ./...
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
	rm -rf $(CHAIN_DIR)/build
