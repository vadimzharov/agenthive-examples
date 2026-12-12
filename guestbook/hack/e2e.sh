#!/bin/sh
# e2e.sh -- deploy the guestbook and Redis into a Kubernetes namespace and
# test them through a port-forward.
#
#   IMAGE=<registry>/<project>/guestbook:<tag> NAMESPACE=<ns> hack/e2e.sh
#
# NAMESPACE defaults to $K8S_SANDBOX_NAMESPACE (set by AgentHive's
# Kubernetes sandbox). Set KEEP=1 to leave the deployment running afterwards.
set -eu
: "${IMAGE:?set IMAGE to the image to test, e.g. <registry>/<project>/guestbook:<tag>}"
NS=${NAMESPACE:-${K8S_SANDBOX_NAMESPACE:-}}
[ -n "$NS" ] || { echo "e2e: set NAMESPACE (or K8S_SANDBOX_NAMESPACE)" >&2; exit 2; }
PORT=${PORT:-18080}
cd "$(dirname "$0")/.."

k() { kubectl -n "$NS" "$@"; }
pf_pid=
cleanup() {
  [ -n "$pf_pid" ] && kill "$pf_pid" 2>/dev/null || true
  if [ "${KEEP:-0}" != 1 ]; then
    k delete -f deploy/ --ignore-not-found --wait=false >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT INT TERM

fail() {
  echo "e2e: FAIL: $*" >&2
  k get pods -o wide >&2 || true
  k logs deploy/guestbook --tail=50 >&2 || true
  exit 1
}

echo "e2e: deploying $IMAGE to namespace $NS"
# Every manifest in deploy/, with the guestbook image placeholder replaced.
for f in deploy/*.yaml; do echo ---; sed "s#image: guestbook:latest.*#image: $IMAGE#" "$f"; done | k apply -f -
k rollout status deploy/redis --timeout=180s || fail "redis did not become ready"
k rollout status deploy/guestbook --timeout=180s || fail "guestbook did not become ready"

k port-forward svc/guestbook "$PORT:80" >/dev/null 2>&1 &
pf_pid=$!
base=http://127.0.0.1:$PORT
i=0
until curl -fsS "$base/healthz" >/dev/null 2>&1; do
  i=$((i + 1)); [ $i -lt 30 ] || fail "port-forward to svc/guestbook never answered"
  sleep 1
done

check() { # check <name> <expected-status> <curl args...>
  name=$1 want=$2; shift 2
  got=$(curl -s -o /tmp/e2e-body -w '%{http_code}' "$@")
  [ "$got" = "$want" ] || fail "$name: HTTP $got, want $want: $(cat /tmp/e2e-body)"
  echo "e2e: ok   $name"
}

check "healthz" 200 "$base/healthz"
check "readyz (redis reachable)" 200 "$base/readyz"
msg="e2e-$(date +%s)"
check "add entry" 201 -X POST -H 'Content-Type: application/json' \
  -d "{\"name\":\"e2e\",\"message\":\"$msg\"}" "$base/api/entries"
check "list entries" 200 "$base/api/entries"
grep -q "$msg" /tmp/e2e-body || fail "new entry missing from list: $(cat /tmp/e2e-body)"
echo "e2e: ok   new entry is listed"
check "reject empty entry" 400 -X POST -H 'Content-Type: application/json' -d '{}' "$base/api/entries"
check "index page" 200 "$base/"

# Redis availability controls guestbook readiness, but must not affect its
# liveness. Keep the same guestbook pod and verify its restart count stays put.
guestbook_pod=$(k get pods -l app.kubernetes.io/name=guestbook -o jsonpath='{.items[0].metadata.name}')
restarts_before=$(k get pod "$guestbook_pod" -o jsonpath='{.status.containerStatuses[0].restartCount}')
k scale deploy/redis --replicas=0 >/dev/null
i=0
while [ "$(k get pod "$guestbook_pod" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || true)" != False ]; do
  i=$((i + 1)); [ $i -lt 30 ] || fail "guestbook did not become unready after Redis scaled to zero"
  sleep 1
done
restarts_during=$(k get pod "$guestbook_pod" -o jsonpath='{.status.containerStatuses[0].restartCount}')
[ "$restarts_during" = "$restarts_before" ] || fail "guestbook restarted while Redis was unavailable ($restarts_before -> $restarts_during)"
echo "e2e: ok   guestbook unready without restart when Redis is down"

k scale deploy/redis --replicas=1 >/dev/null
k rollout status deploy/redis --timeout=180s || fail "redis did not recover"
k wait --for=condition=Ready "pod/$guestbook_pod" --timeout=180s || fail "guestbook did not become ready after Redis recovered"
restarts_after=$(k get pod "$guestbook_pod" -o jsonpath='{.status.containerStatuses[0].restartCount}')
[ "$restarts_after" = "$restarts_before" ] || fail "guestbook restarted during Redis recovery ($restarts_before -> $restarts_after)"
check "readyz after Redis recovery" 200 "$base/readyz"
check "API after Redis recovery" 200 "$base/api/entries"
echo "e2e: ok   guestbook ready without restart after Redis recovery"

echo "e2e: PASS"
