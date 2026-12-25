COMPOSE ?= docker compose
.PHONY: up down restart logs ps reset infra test test-unit smoke generate sqlc
up:
	$(COMPOSE) up -d --build --wait
	@echo "Shop: http://localhost:3220 | Gateway: http://localhost:7080 | RabbitMQ: http://localhost:15672"
	@echo "Services: identity=7081 | catalog=7082 (gRPC 7090) | inventory=7083 | order=7084 | payment=7085"
infra:
	$(COMPOSE) up -d --wait rabbitmq
	@echo "RabbitMQ AMQP: 127.0.0.1:5672 | Management: http://localhost:15672"
down:
	$(COMPOSE) down
restart:
	$(COMPOSE) restart
logs:
	$(COMPOSE) logs -f $(S)
ps:
	$(COMPOSE) ps
reset:
	@echo "Deleting SQLite demo databases and RabbitMQ volumes"
	$(COMPOSE) down -v --remove-orphans
test:
	docker build --target test -t shop-ddd:test .
test-unit:
	go test ./contracts/events ./platform/auth ./platform/httpx ./platform/sqlite ./gateway/... ./services/.../internal/domain ./services/.../internal/application ./services/.../internal/adapters/http ./services/.../internal/adapters/sqlite ./services/payment/internal/adapters/gateway
smoke:
	python3 scripts/smoke.py
sqlc:
	sqlc generate
generate:
	docker build --target prepared -t shop-ddd:prepared .
	@set -e; c=$$(docker create shop-ddd:prepared /bin/true); trap 'docker rm -f "$$c" >/dev/null' EXIT; mkdir -p contracts/catalogpb; docker cp "$$c:/src/contracts/catalogpb/." contracts/catalogpb/; docker cp "$$c:/src/go.sum" go.sum; docker cp "$$c:/src/go.mod" go.mod
