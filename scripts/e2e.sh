#!/usr/bin/env bash
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:9095}"
DB_CONTAINER="${DB_CONTAINER:-hse-postgres}"
DB_NAME="${DB_NAME:-payments}"
DB_USER="${DB_USER:-user}"

USER_ID="${USER_ID:-u1}"
AMOUNT="${AMOUNT:-150}"
DESC="${DESC:-order-e2e}"

TOPUP="${TOPUP:-0}"
TOPUP_USER="${TOPUP_USER:-$USER_ID}"

psql_docker() {
  docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "$1"
}

if [[ "$TOPUP" != "0" ]]; then
  psql_docker "
insert into accounts(userid,balance,created_at,updated_at)
values('$TOPUP_USER',0,now(),now())
on conflict (userid) do nothing;
update accounts set balance = balance + $TOPUP, updated_at = now() where userid='$TOPUP_USER';
select userid,balance from accounts where userid='$TOPUP_USER';
"
fi

ORDER_ID="$(
  curl -sS -X POST "$API_BASE/orders" \
    -H "Content-Type: application/json" \
    -d "{\"userid\":\"$USER_ID\",\"amount\":$AMOUNT,\"description\":\"$DESC\"}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
)"
echo "ORDER_ID=$ORDER_ID"

deadline=$((SECONDS+15))
status="UNKNOWN"
while (( SECONDS < deadline )); do
  body="$(curl -sS "$API_BASE/orders/$ORDER_ID" || true)"
  status="$(python3 - <<PY 2>/dev/null || echo UNKNOWN
import json,sys
print(json.loads("""$body""").get("status","UNKNOWN"))
PY
)"
  echo "status=$status"
  if [[ "$status" == "FINISHED" || "$status" == "CANCELLED" ]]; then
    break
  fi
  sleep 1
done

echo
echo "=== orders ==="
psql_docker "select id, userid, amount, status, created_at, updated_at from orders where id='$ORDER_ID';"

echo
echo "=== order_outbox ==="
psql_docker "select id, aggregate_id, event_type, processed_at from order_outbox where aggregate_id='$ORDER_ID' order by id desc limit 5;"

echo
echo "=== payment_inbox ==="
psql_docker "select id, message_id, aggregate_id, event_type, processed_at from payment_inbox where aggregate_id='$ORDER_ID' order by id desc limit 5;"

echo
echo "=== payments ==="
psql_docker "select id, orderid, userid, amount, status, created_at from payments where orderid='$ORDER_ID' order by created_at desc limit 5;"

echo
echo "=== payment_outbox ==="
psql_docker "select id, aggregate_id, event_type, processed_at from payment_outbox where aggregate_id='$ORDER_ID' order by id desc limit 10;"

echo
echo "=== order_inbox ==="
psql_docker "select id, message_id, aggregate_id, event_type, processed_at from order_inbox where aggregate_id='$ORDER_ID' order by id desc limit 10;"

echo
echo "OK"
