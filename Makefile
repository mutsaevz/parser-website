APP_NAME := parser
CMD_PATH := ./cmd/parser
BUILD_DIR := ./bin
OUT_FILE ?= output/products.json
PROXY_LIST ?= proxies.txt
CITY ?= Москва
CATEGORIES ?= молоко,хлеб
LIMIT ?= 20
LISTEN ?= :8080

.PHONY: help build run health serve clean docker-build docker-run lint

help:
	@echo "Available targets:"
	@echo "  make build        - Build binary to ./bin/parser"
	@echo "  make run          - One-time scrape run (format=all)"
	@echo "  make health       - Proxy pool healthcheck"
	@echo "  make serve        - Start HTTP service (:8080 by default)"
	@echo "  make lint         - Go vet on all packages"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container in service mode"

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH) \
		-proxy-list $(PROXY_LIST) \
		-city "$(CITY)" \
		-categories "$(CATEGORIES)" \
		-limit $(LIMIT) \
		-format all \
		-out $(OUT_FILE)

health:
	go run $(CMD_PATH) \
		-proxy-list $(PROXY_LIST) \
		-city "$(CITY)" \
		-categories "$(CATEGORIES)" \
		-healthcheck-only

serve:
	go run $(CMD_PATH) \
		-proxy-list $(PROXY_LIST) \
		-city "$(CITY)" \
		-categories "$(CATEGORIES)" \
		-format all \
		-out $(OUT_FILE) \
		-serve \
		-listen "$(LISTEN)"

lint:
	go vet ./...

clean:
	rm -rf $(BUILD_DIR)

docker-build:
	docker build -t grocery-parser .

docker-run:
	docker run --rm -p 8080:8080 \
		-v "$$(pwd)/$(PROXY_LIST):/app/proxies.txt:ro" \
		-v "$$(pwd)/output:/app/output" \
		grocery-parser \
		-proxy-list /app/proxies.txt \
		-city "$(CITY)" \
		-categories "$(CATEGORIES)" \
		-format all \
		-out /app/output/products.json \
		-serve \
		-listen ":8080"
