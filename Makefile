COMPOSE ?= docker compose
.PHONY: up down restart logs ps reset test test-unit smoke generate
up:
	$(COMPOSE) up -d --build --wait
	@echo "Shop: http://localhost:3000 | API: http://localhost:8080 | RabbitMQ: http://localhost:15672"
down:
	$(COMPOSE) down
restart:
	$(COMPOSE) restart
logs:
	$(COMPOSE) logs -f $(S)
ps:
	$(COMPOSE) ps
reset:
	@echo "Deleting demo databases and RabbitMQ volumes"
	$(COMPOSE) down -v --remove-orphans
test:
	docker build --target test -t shop-ddd:test .
test-unit:
	go test ./contracts/events ./platform/auth ./platform/httpx ./gateway/... ./services/.../internal/domain ./services/.../internal/application ./services/.../internal/adapters/http ./services/payment/internal/adapters/gateway
smoke:
	python3 scripts/smoke.py
generate:
	docker build --target prepared -t shop-ddd:prepared .
	@set -e; c=$$(docker create shop-ddd:prepared /bin/true); trap 'docker rm -f "$$c" >/dev/null' EXIT; mkdir -p contracts/catalogpb; docker cp "$$c:/src/contracts/catalogpb/." contracts/catalogpb/; docker cp "$$c:/src/go.sum" go.sum; docker cp "$$c:/src/go.mod" go.mod
