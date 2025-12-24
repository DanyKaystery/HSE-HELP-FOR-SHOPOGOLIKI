#!/usr/bin/env bash
set -euo pipefail

export ORDERS_POSTGRES_DSN="${ORDERS_POSTGRES_DSN:-postgres://user:pass@localhost:5434/payments?sslmode=disable}"
export RABBITMQ_URL="${RABBITMQ_URL:-amqp://user:pass@localhost:5672/}"

mkdir -p /tmp/hse

pkill -f "go run ./cmd/api-gateway" || true
pkill -f "go run ./cmd/orders-service" || true
pkill -f "go run ./cmd/payments-http" || true
pkill -f "go run ./cmd/orders-rabbit-pub" || true
pkill -f "go run ./cmd/payments-rabbit" || true
pkill -f "go run ./cmd/orders-rabbit" || true

pkill -f "/exe/api-gateway" || true
pkill -f "/exe/orders-service" || true
pkill -f "/exe/payments-http" || true
pkill -f "/exe/orders-rabbit-pub" || true
pkill -f "/exe/payments-rabbit" || true
pkill -f "/exe/orders-rabbit" || true

nohup go run ./cmd/orders-service    > /tmp/hse/orders-service.log    2>&1 &
nohup go run ./cmd/payments-http     > /tmp/hse/payments-http.log     2>&1 &
nohup go run ./cmd/api-gateway       > /tmp/hse/api-gateway.log       2>&1 &
nohup go run ./cmd/orders-rabbit-pub > /tmp/hse/orders-rabbit-pub.log 2>&1 &
nohup go run ./cmd/payments-rabbit   > /tmp/hse/payments-rabbit.log   2>&1 &
nohup go run ./cmd/orders-rabbit     > /tmp/hse/orders-rabbit.log     2>&1 &

sleep 1
echo "== tails =="
tail -n 3 /tmp/hse/orders-service.log || true
tail -n 3 /tmp/hse/payments-http.log || true
tail -n 3 /tmp/hse/api-gateway.log || true
tail -n 3 /tmp/hse/orders-rabbit-pub.log || true
tail -n 3 /tmp/hse/payments-rabbit.log || true
tail -n 3 /tmp/hse/orders-rabbit.log || true

echo
echo "== ports =="
lsof -nP -iTCP:8081 -sTCP:LISTEN || true
lsof -nP -iTCP:8082 -sTCP:LISTEN || true
lsof -nP -iTCP:8083 -sTCP:LISTEN || true
lsof -nP -iTCP:8084 -sTCP:LISTEN || true
lsof -nP -iTCP:9095 -sTCP:LISTEN || true
