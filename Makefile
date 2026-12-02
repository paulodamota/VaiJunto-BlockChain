NUM ?= 1
IP1 ?= 192.168.15.111
IP2 ?= 192.168.15.112
IP3 ?= 192.168.15.113
RPC ?= http://127.0.0.1:8545

PASTA_DADOS = $(PWD)/dados$(NUM)
PASTA_GETH = $(PWD)/dados_geth$(NUM)

ifeq ($(NUM),1)
    PORTAS_MAP = -p 2800:2800 -p 2828:2828
    PORTAS_GETH = -p 8545:8545 -p 30303:30303 -p 30303:30303/udp
    IP_ATUAL = $(IP1)
    PORTA_ATUAL = 2800
    RPC_LOCAL = http://$(IP1):8545
else ifeq ($(NUM),2)
    PORTAS_MAP = -p 2900:2900 -p 2929:2929
    PORTAS_GETH = -p 8546:8545 -p 30304:30303 -p 30304:30303/udp
    IP_ATUAL = $(IP2)
    PORTA_ATUAL = 2900
    RPC_LOCAL = http://$(IP2):8546
else ifeq ($(NUM),3)
    PORTAS_MAP = -p 3100:3100 -p 3131:3131
    PORTAS_GETH = -p 8547:8545 -p 30305:30303 -p 30305:30303/udp
    IP_ATUAL = $(IP3)
    PORTA_ATUAL = 3100
    RPC_LOCAL = http://$(IP3):8547
else
    PORTAS_MAP = -p 8080:8080
    PORTAS_GETH = -p 8545:8545 -p 30303:30303 -p 30303:30303/udp
    IP_ATUAL = $(IP1)
    PORTA_ATUAL = 8080
    RPC_LOCAL = http://$(IP1):8545
endif

# ==================== BLOCKCHAIN (GETH CLIQUE MULTI-NO) ====================

.PHONY: setup-network
setup-network:
	go run ./blockchain/cmd/setup-network

.PHONY: compile-contracts
compile-contracts:
	@echo "Compilando contratos Solidity e gerando bindings Go..."
	@mkdir -p blockchain/build blockchain/bindings
	docker run --rm -v "$(PWD)/blockchain:/work" ethereum/solc:0.8.20 \
		--evm-version london --optimize --abi --bin --overwrite \
		-o /work/build \
		/work/contracts/VaiJuntoToken.sol \
		/work/contracts/VaiJuntoReputacao.sol \
		/work/contracts/VaiJuntoEscrow.sol
	docker run --rm -v "$(PWD)/blockchain:/work" --entrypoint abigen ethereum/client-go:alltools-v1.13.15 \
		--abi /work/build/VaiJuntoToken.abi --bin /work/build/VaiJuntoToken.bin \
		--pkg bindings --type VaiJuntoToken --out /work/bindings/token.go
	docker run --rm -v "$(PWD)/blockchain:/work" --entrypoint abigen ethereum/client-go:alltools-v1.13.15 \
		--abi /work/build/VaiJuntoReputacao.abi --bin /work/build/VaiJuntoReputacao.bin \
		--pkg bindings --type VaiJuntoReputacao --out /work/bindings/reputacao.go
	docker run --rm -v "$(PWD)/blockchain:/work" --entrypoint abigen ethereum/client-go:alltools-v1.13.15 \
		--abi /work/build/VaiJuntoEscrow.abi --bin /work/build/VaiJuntoEscrow.bin \
		--pkg bindings --type VaiJuntoEscrow --out /work/bindings/escrow.go

.PHONY: geth
geth:
	@mkdir -p $(PASTA_GETH)
	docker build -t geth-vaijunto -f Dockerfile.geth .
	-docker stop geth$(NUM) 2>/dev/null || true
	-docker rm geth$(NUM) 2>/dev/null || true
	docker run -d $(PORTAS_GETH) \
		-e NODE_ID="$(NUM)" \
		-e IP1="$(IP1)" \
		-e IP2="$(IP2)" \
		-e IP3="$(IP3)" \
		-e P2P_PORT_1="30303" \
		-e P2P_PORT_2="30304" \
		-e P2P_PORT_3="30305" \
		-v "$(PASTA_GETH):/data/geth" \
		--name geth$(NUM) geth-vaijunto

.PHONY: deploy
deploy:
	go run ./blockchain/cmd/deploy --rpc "$(RPC)"

# ==================== SERVIDORES E CLIENTES ====================

.PHONY: serv
serv:
	@mkdir -p $(PASTA_DADOS)
	docker build -t server-img -f Dockerfile.servidor .
	-docker stop server$(NUM) 2>/dev/null || true
	-docker rm server$(NUM) 2>/dev/null || true
	docker run -it $(PORTAS_MAP) \
		-e servidor="$(NUM)" \
		-e endereco1="$(IP1)" \
		-e endereco2="$(IP2)" \
		-e endereco3="$(IP3)" \
		-e GETH_RPC_URL="$(RPC_LOCAL)" \
		-e CONTRACTS_FILE="/app/blockchain/network/contracts.json" \
		-e NODES_FILE="/app/blockchain/network/nodes.json" \
		-v "$(PASTA_DADOS):/app/dados" \
		-v "$(PWD)/blockchain/network:/app/blockchain/network" \
		--name server$(NUM) server-img

.PHONY: moto
moto:
	@echo "Inicializando container do motorista..."
	docker build -t moto-img -f Dockerfile.motorista .
	-docker stop moto$(NUM) 2>/dev/null || true
	-docker rm moto$(NUM) 2>/dev/null || true
	docker run -it -e endereco="$(IP_ATUAL):$(PORTA_ATUAL)" --name moto$(NUM) moto-img

.PHONY: pass
pass:
	@echo "Inicializando container do passageiro..."
	docker build -t pass-img -f Dockerfile.passageiro .
	-docker stop pass$(NUM) 2>/dev/null || true
	-docker rm pass$(NUM) 2>/dev/null || true
	docker run -it -e endereco="$(IP_ATUAL):$(PORTA_ATUAL)" --name pass$(NUM) pass-img

.PHONY: auditor
auditor:
	go run ./cmd/auditor --rpc "$(RPC)"

# ==================== ORQUESTRACAO LOCAL (DOCKER COMPOSE) ====================

.PHONY: up-chain
up-chain:
	docker compose up -d --build geth1 geth2 geth3

.PHONY: up
up:
	docker compose up -d --build

.PHONY: down
down:
	docker compose down

.PHONY: clean-chain
clean-chain:
	docker compose down || true
	rm -rf dados_geth1 dados_geth2 dados_geth3 dados1 dados2 dados3

.PHONY: test
test:
	CGO_ENABLED=0 go test -v -ldflags="-checklinkname=0" ./blockchain/...

.PHONY: test-2pc
test-2pc:
	go test -v ./testes/...
