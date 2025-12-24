#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "${SCRIPT_DIR}/.." && pwd)"

if command -v jq >/dev/null 2>&1; then
  JQ_BIN="$(command -v jq)"
elif [[ -x /opt/homebrew/bin/jq ]]; then
  JQ_BIN="/opt/homebrew/bin/jq"
elif [[ -x /usr/local/bin/jq ]]; then
  JQ_BIN="/usr/local/bin/jq"
else
  echo "jq not found; install jq: brew install jq" >&2
  exit 1
fi

SWAGGER_JSON="${SWAGGER_JSON:-${REPO_ROOT}/api/docs/swagger.json}"

echo "=== Spec files ==="
echo

if [[ ! -f "${SWAGGER_JSON}" ]]; then
  echo "swagger.json not found at: ${SWAGGER_JSON}" >&2
  echo "Hint: set SWAGGER_JSON=/path/to/swagger.json" >&2
  exit 1
fi

"${JQ_BIN}" empty "${SWAGGER_JSON}" >/dev/null 2>&1 || {
  echo "swagger.json is not valid JSON: ${SWAGGER_JSON}" >&2
  exit 1
}

echo "swagger.json OK: ${SWAGGER_JSON}"
echo "jq OK: ${JQ_BIN}"
echo

GATEWAY_URL="${GATEWAY_URL:-http://localhost:9095}"
SWAGGER_HOST_URL="${SWAGGER_HOST_URL:-http://localhost:8081}"

echo "=== Quick endpoint smoke (9095 gateway) ==="
echo -n "GET /orders (expect 400 w/o userid): "
curl -s -o /dev/null -w "%{http_code}\n" "${GATEWAY_URL}/orders" || true
echo -n "GET /payments (expect 400 w/o userid): "
curl -s -o /dev/null -w "%{http_code}\n" "${GATEWAY_URL}/payments" || true
echo

echo "=== Quick endpoint smoke (8081 per swagger host) ==="
echo -n "GET /orders (expect 400 w/o userid): "
curl -s -o /dev/null -w "%{http_code}\n" "${SWAGGER_HOST_URL}/orders" || true
echo -n "GET /payments (expect 400 w/o userid): "
curl -s -o /dev/null -w "%{http_code}\n" "${SWAGGER_HOST_URL}/payments" || true
echo

echo "=== Note ==="
echo "If 8081 is not serving HTTP, either docs are for another service, or you run via gateway (9095)."
