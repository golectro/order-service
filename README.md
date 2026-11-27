# Golectro Order Service

[![CI](https://github.com/golectro/order-service/actions/workflows/ci.yml/badge.svg)](https://github.com/golectro/order-service/actions/workflows/ci.yml)

Carts and orders. Part of [Golectro](https://github.com/golectro), an e-commerce backend built as four Go microservices.

## Responsibilities
- Cart per user: add, update, and remove items; product details come from the Product service (gRPC).
- Creates orders with a shipment, using the user's address from the User service (gRPC).
- Consumes payment events from Kafka: updates the order status and reduces product stock through the Product service
  (gRPC).

## REST API
Base path `/api/v1`. Endpoints marked 🔒 need a Keycloak access token (`Authorization: Bearer …`), verified against the
realm's JWKS.

| Method | Path | Description |
|---|---|---|
| GET | `/carts/` 🔒 | My active cart |
| POST | `/carts/` 🔒 | Create a cart |
| POST | `/carts/items` 🔒 | Add an item |
| PUT | `/carts/items/:item_id` 🔒 | Change an item |
| DELETE | `/carts/items/:item_id` 🔒 | Remove an item |
| GET | `/orders/` 🔒 | My orders |
| POST | `/orders/` 🔒 | Create an order from the cart |

## gRPC
- Server on `GRPC_PORT` (default 50054): `OrderService.GetOrderByID`, used by the Payment service to build invoices.
- Clients: User service (`GRPC_USER_SERVICE`), Product service (`GRPC_PRODUCT_SERVICE`).

## Events
Consumes `KAFKA_TOPIC` (group `KAFKA_GROUP_ID`): payment events published by the Payment service after a Xendit callback.

## Tech
Go, Gin, GORM, MySQL, gRPC, Kafka (segmentio/kafka-go), Redis (rate limiting), MongoDB (request logs), Keycloak (JWT/JWKS), Docker.

## Configuration
Copy `.env.example` to `.env` and fill in the values. Required services: MySQL, Redis, MongoDB, Kafka, Keycloak, and the User and Product services.

## Run locally
```bash
cp .env.example .env
go run ./cmd/web --create-db --migrate --run   # first run
go run ./cmd/web --run                          # afterwards
```
Flags can be combined: `--create-db`, `--drop-db`, `--drop-table`, `--migrate`, `--seed`, `--run`.
With Docker: `docker compose up -d --build`.
The `docker-compose.yml` here also starts Zookeeper, Kafka, and Kafka UI.

## Testing
Integration tests for the payment event handler run against MySQL and an in-process fake of the Product gRPC service.
They check that stock is reduced exactly once per order: on the first PAID or SETTLED event, never on EXPIRED, and not
again when Kafka redelivers an event or several consumers handle it at once.

```bash
docker run -d --name order-test-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=order_test -p 53307:3306 mysql:8.4
ORDER_TEST_DATABASE_DSN="root:root@tcp(localhost:53307)/order_test?charset=utf8mb4&parseTime=True&loc=Local" go test -race ./...
```
Without `ORDER_TEST_DATABASE_DSN` these tests are skipped; CI runs them with a MySQL service.

## CI
GitHub Actions runs `gofmt`, `go build`, `go vet`, and `go test -race` on every push and pull request
(`.github/workflows/ci.yml`). The VPS deployment workflow (`deploy.yml`) is manual only.

## License
See [LICENSE](LICENSE).
