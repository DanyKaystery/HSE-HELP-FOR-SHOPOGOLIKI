#!/usr/bin/env bash
set -euo pipefail

WS_URL="${WS_URL:-ws://localhost:8084/ws}"
API_BASE="${API_BASE:-http://localhost:9095}"

USER_ID="${USER_ID:-u1}"
AMOUNT="${AMOUNT:-150}"
DESC="${DESC:-ws-e2e}"

command -v websocat >/dev/null 2>&1 || {
  echo "Need websocat. Install: brew install websocat"
  exit 1
}

tmp="$(mktemp)"
( websocat -n -v "$WS_URL" >"$tmp" 2>&1 ) &
ws_pid=$!
sleep 0.5

ORDER_ID="$(
  curl -sS -X POST "$API_BASE/orders" \
    -H "Content-Type: application/json" \
    -d "{\"userid\":\"$USER_ID\",\"amount\":$AMOUNT,\"description\":\"$DESC\"}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
)"
echo "ORDER_ID=$ORDER_ID"
echo "Waiting for WS message..."

deadline=$((SECONDS+10))
while (( SECONDS < deadline )); do
  if grep -q "order.status_changed" "$tmp" 2>/dev/null; then
    break
  fi
  sleep 0.2
done

kill "$ws_pid" >/dev/null 2>&1 || true
sleep 0.2

echo
echo "=== websocat output (last 200 lines) ==="
tail -n 200 "$tmp" || true
rm -f "$tmp"

echo
echo "Hint: message format should include type=order.status_changed with orderId/status."
