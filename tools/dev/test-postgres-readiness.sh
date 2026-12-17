#!/bin/bash
# Hold a disposable PostgreSQL instance in its socket-only initialization phase.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FIXTURE_ROOT="$(mktemp -d /tmp/seatsurfing-readiness.XXXXXX)"
PROJECT="seatsurfing-readiness-$(basename "$FIXTURE_ROOT" | tr '[:upper:]' '[:lower:]' | tr '.' '-')"

compose() {
    docker compose --project-name "$PROJECT" \
        -f "$SCRIPT_DIR/../../compose.dev.yaml" -f "$FIXTURE_ROOT/compose.yaml" "$@"
}

cleanup() {
    compose rm --stop --force test-db >/dev/null 2>&1 || true
    compose down >/dev/null 2>&1 || true
    rm -rf "$FIXTURE_ROOT"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    compose logs test-db >&2 || true
    exit 1
}

wait_for() {
    local description="$1" deadline=$((SECONDS + 60))
    shift
    until "$@"; do
        [ "$SECONDS" -lt "$deadline" ] || fail "timed out waiting for $description"
        sleep 0.2
    done
}

# PostgreSQL runs init scripts as its own user and needs to traverse this mount.
chmod 755 "$FIXTURE_ROOT"
cat > "$FIXTURE_ROOT/hold.sh" <<'INIT'
#!/bin/sh
set -eu
attempt=0
while [ ! -f /readiness-test/release ]; do
    attempt=$((attempt + 1))
    [ "$attempt" -lt 120 ] || exit 1
    sleep 1
done
INIT
chmod 755 "$FIXTURE_ROOT/hold.sh"
cat > "$FIXTURE_ROOT/compose.yaml" <<YAML
services:
  test-db:
    volumes:
      - "$FIXTURE_ROOT/hold.sh:/docker-entrypoint-initdb.d/hold.sh:ro"
      - "$FIXTURE_ROOT:/readiness-test:ro"
YAML

compose up -d test-db
container="$(compose ps -q test-db)"
[ -n "$container" ] || fail 'test database container was not created'

socket_ready() {
    docker exec "$container" pg_isready -U postgres >/dev/null 2>&1
}

probe_completed() {
    local attempts
    attempts="$(docker inspect --format '{{range .State.Health.Log}}{{println .End}}{{end}}' "$container")"
    [ -n "$attempts" ] && [ "$attempts" != "$previous_attempts" ]
}

wait_for 'socket-only PostgreSQL startup' socket_ready
previous_attempts="$(docker inspect --format '{{range .State.Health.Log}}{{println .End}}{{end}}' "$container")"
wait_for 'the configured health probe during socket-only startup' probe_completed
socket_ready || fail 'the temporary socket-only server stopped unexpectedly'
if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres; then
    fail 'initialization fixture unexpectedly accepts TCP connections'
fi
[ "$(docker inspect --format '{{.State.Health.Status}}' "$container")" != healthy ] || \
    fail 'the configured health probe accepted the temporary socket-only server'
if docker inspect --format '{{range .State.Health.Log}}{{println .ExitCode}}{{end}}' "$container" | grep -Fxq 0; then
    fail 'a health probe succeeded during socket-only initialization'
fi
printf 'PASS: socket-only initialization does not pass the configured health probe\n'

touch "$FIXTURE_ROOT/release"
compose up -d --wait --wait-timeout 60 test-db
docker exec "$container" pg_isready -h 127.0.0.1 -U postgres
result="$(docker exec -e PGPASSWORD=root "$container" psql -h 127.0.0.1 -U postgres \
    -d seatsurfing_test -v ON_ERROR_STOP=1 -Atqc 'SELECT 1')"
[ "$result" = 1 ] || fail 'the healthy database did not execute a TCP query'
printf 'PASS: readiness waits for the final TCP server and a TCP query succeeds\n'
