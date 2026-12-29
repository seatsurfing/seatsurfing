#!/bin/bash
# Exercise orchestration without Docker, a database, or host language runtimes.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FIXTURE_ROOT="$(mktemp -d)"
trap 'rm -rf "$FIXTURE_ROOT"' EXIT
CHECKOUT="$FIXTURE_ROOT/checkout with spaces"
mkdir -p "$CHECKOUT" "$FIXTURE_ROOT/bin"
cp "$SCRIPT_DIR/../../dev-container.sh" "$CHECKOUT/dev-container.sh"
cp "$SCRIPT_DIR/../../dev.sh" "$CHECKOUT/dev.sh"
touch "$CHECKOUT/compose.dev.yaml"

export FAKE_DOCKER_LOG="$FIXTURE_ROOT/docker.log"
export DEV_PROJECT_NAME=launcher-regression
export PATH="$FIXTURE_ROOT/bin:$PATH"
cat > "$FIXTURE_ROOT/bin/docker" <<'DOCKER'
#!/bin/bash
set -euo pipefail
printf -v invocation '%q ' "$@"
printf '%s\n' "$invocation" >> "$FAKE_DOCKER_LOG"
if [ -n "${FAKE_FAIL_CONTAINS:-}" ] && [[ "$invocation" == *"$FAKE_FAIL_CONTAINS"* ]]; then
    exit "${FAKE_FAIL_CODE:-37}"
fi
if [ -n "${FAKE_RESTART_FAIL_CODE:-}" ] && [[ "$invocation" == *'up -d --no-deps --wait '* ]]; then
    exit "$FAKE_RESTART_FAIL_CODE"
fi
if [[ "$invocation" == *'ps --status running --services ui '* ]]; then
    printf '%s' "${FAKE_RUNNING_UI:-}"
fi
DOCKER
chmod +x "$FIXTURE_ROOT/bin/docker"

for tool in tmux npm; do
    cat > "$FIXTURE_ROOT/bin/$tool" <<'NATIVE'
#!/bin/bash
set -euo pipefail
printf -v invocation '%q ' "$(basename "$0")" "$@"
printf '%s\n' "$invocation" >> "$FAKE_DOCKER_LOG"
NATIVE
    chmod +x "$FIXTURE_ROOT/bin/$tool"
done

COMPOSE=(compose --project-name "$DEV_PROJECT_NAME" -f "$CHECKOUT/compose.dev.yaml")
passed=0

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    cat "$FIXTURE_ROOT/output" "$FAKE_DOCKER_LOG" >&2
    exit 1
}

start_case() {
    : > "$FAKE_DOCKER_LOG"
    : > "$FIXTURE_ROOT/output"
    unset FAKE_FAIL_CONTAINS FAKE_FAIL_CODE FAKE_RUNNING_UI FAKE_RESTART_FAIL_CODE
}

run_expect() {
    local expected="$1" actual=0
    shift
    bash "$CHECKOUT/dev-container.sh" "$@" > "$FIXTURE_ROOT/output" 2>&1 || actual=$?
    [ "$actual" -eq "$expected" ] || fail "expected exit $expected, got $actual for $*"
}

expect_command() {
    local expected
    printf -v expected '%q ' "$@"
    grep -Fxq -- "$expected" "$FAKE_DOCKER_LOG" || fail "missing command: $expected"
}

expect_count() {
    local count
    count="$(wc -l < "$FAKE_DOCKER_LOG")"
    [ "$count" -eq "$1" ] || fail "expected $1 Docker commands, got $count"
}

expect_last_command() {
    local expected actual
    printf -v expected '%q ' "$@"
    actual="$(tail -n 1 "$FAKE_DOCKER_LOG")"
    [ "$actual" = "$expected" ] || fail "expected final command: $expected"
}

expect_before() {
    local first="$1" second="$2" first_line second_line
    first_line="$(grep -nF -- "$first" "$FAKE_DOCKER_LOG" | head -n 1 | cut -d: -f1)"
    second_line="$(grep -nF -- "$second" "$FAKE_DOCKER_LOG" | head -n 1 | cut -d: -f1)"
    [ "$first_line" -lt "$second_line" ] || fail "expected $first before $second"
}

expect_absent() {
    if grep -Fq -- "$1" "$FAKE_DOCKER_LOG"; then
        fail "unexpected Docker argument: $1"
    fi
}

pass() {
    passed=$((passed + 1))
    printf 'PASS: %s\n' "$1"
}

start_case
run_expect 0 help
expect_count 0
pass 'help does not invoke Docker'

start_case
export FAKE_FAIL_CONTAINS='compose version'
run_expect 1 up
grep -Fq 'Docker with the Compose plugin is required.' "$FIXTURE_ROOT/output" || fail 'missing Docker prerequisite message'
if grep -Fq WSL "$FIXTURE_ROOT/output"; then fail 'Docker prerequisite message assumes WSL'; fi
expect_count 1
pass 'unavailable Docker Compose reports platform-neutral installation guidance'

# Native installs must survive preparation of the separate container directories.
mkdir -p "$CHECKOUT/ui/node_modules" "$CHECKOUT/e2e/node_modules"
printf 'native UI dependency\n' > "$CHECKOUT/ui/node_modules/native-sentinel"
printf 'native E2E dependency\n' > "$CHECKOUT/e2e/node_modules/native-sentinel"
DEPENDENCY_DIRS=(
    .local/container-deps/ui/node_modules
    .local/container-deps/e2e/node_modules
    .local/container-deps/node-home
    .local/container-deps/go-home
)

start_case
run_expect 0
expect_command "${COMPOSE[@]}" up --build -d --wait --wait-timeout 300 server ui mail
expect_count 2
for directory in ui/node_modules e2e/node_modules "${DEPENDENCY_DIRS[@]}"; do
    [ -d "$CHECKOUT/$directory" ] || fail "missing mount directory: $directory"
    [ -O "$CHECKOUT/$directory" ] || fail "mount directory is not owned by the current user: $directory"
done
[ "$(cat "$CHECKOUT/ui/node_modules/native-sentinel")" = 'native UI dependency' ] || fail 'native UI dependencies changed'
[ "$(cat "$CHECKOUT/e2e/node_modules/native-sentinel")" = 'native E2E dependency' ] || fail 'native E2E dependencies changed'
pass 'default command prepares user-owned filesystem dependencies without changing native installs'

start_case
run_expect 0 config
expect_command "${COMPOSE[@]}" config
expect_count 2
pass 'config preserves project name and a checkout path containing spaces'

start_case
run_expect 0 down
expect_command "${COMPOSE[@]}" --profile '*' down
expect_absent --volumes
expect_count 2
pass 'down includes all profiles and retains volumes'

start_case
for directory in "${DEPENDENCY_DIRS[@]}"; do
    printf '%s\n' "$directory" > "$CHECKOUT/$directory/cache-sentinel"
done
run_expect 0 up
run_expect 0 down
run_expect 0 up
expect_count 6
for directory in "${DEPENDENCY_DIRS[@]}"; do
    [ "$(cat "$CHECKOUT/$directory/cache-sentinel")" = "$directory" ] || fail "dependency or cache content changed: $directory"
done
[ "$(cat "$CHECKOUT/ui/node_modules/native-sentinel")" = 'native UI dependency' ] || fail 'native UI dependencies changed across restart'
[ "$(cat "$CHECKOUT/e2e/node_modules/native-sentinel")" = 'native E2E dependency' ] || fail 'native E2E dependencies changed across restart'
expect_absent --volumes
pass 'repeated startup and shutdown preserve filesystem caches and native dependencies'

start_case
run_expect 2 reset
expect_count 1
run_expect 2 reset --yes extra
expect_count 2
pass 'reset requires exactly --yes before touching services'

start_case
run_expect 0 reset --yes
expect_command "${COMPOSE[@]}" stop server
expect_command "${COMPOSE[@]}" up -d --wait db
expect_command "${COMPOSE[@]}" exec -T db psql -U postgres -d postgres -v ON_ERROR_STOP=1 \
    -c 'DROP DATABASE IF EXISTS seatsurfing WITH (FORCE)' -c 'CREATE DATABASE seatsurfing'
expect_command "${COMPOSE[@]}" up --build -d --wait --wait-timeout 300 server ui mail
expect_absent test-db
expect_absent e2e
expect_absent --volumes
expect_count 5
pass 'confirmed reset targets only the development database'

start_case
export FAKE_FAIL_CONTAINS='server-test go test' FAKE_FAIL_CODE=37
run_expect 37 test server -run 'Test booking with spaces'
expect_command "${COMPOSE[@]}" run --build --rm --no-deps server-test go test -p 1 -count=1 \
    -run 'Test booking with spaces' ./...
expect_command "${COMPOSE[@]}" rm --stop --force test-db
expect_last_command "${COMPOSE[@]}" rm --stop --force test-db
expect_absent e2e-db
expect_count 4
pass 'server test failure propagates, preserves arguments, and cleans its database'

start_case
export FAKE_FAIL_CONTAINS='up -d --wait test-db' FAKE_FAIL_CODE=38
run_expect 38 test server
expect_command "${COMPOSE[@]}" rm --stop --force test-db
expect_last_command "${COMPOSE[@]}" rm --stop --force test-db
expect_absent server-test
expect_count 3
pass 'server database startup failure propagates and still attempts cleanup'

start_case
export FAKE_FAIL_CONTAINS='e2e npx playwright test' FAKE_FAIL_CODE=39
run_expect 39 test e2e --grep 'booking with spaces'
expect_command "${COMPOSE[@]}" run --build --rm --no-deps e2e npx playwright test \
    --grep 'booking with spaces'
expect_command "${COMPOSE[@]}" rm --stop --force e2e-server e2e-db
expect_last_command "${COMPOSE[@]}" rm --stop --force e2e-server e2e-db
expect_absent test-db
expect_count 5
pass 'E2E test failure propagates, preserves arguments, and cleans disposable services'

start_case
export FAKE_FAIL_CONTAINS='up --build -d --wait --wait-timeout 300 e2e-server' FAKE_FAIL_CODE=40
run_expect 40 test e2e
expect_command "${COMPOSE[@]}" rm --stop --force e2e-server e2e-db
expect_last_command "${COMPOSE[@]}" rm --stop --force e2e-server e2e-db
expect_absent 'npx playwright'
expect_count 4
pass 'E2E startup failure propagates and still attempts cleanup'

start_case
run_expect 0 test ui --testNamePattern 'a test with spaces'
expect_command "${COMPOSE[@]}" run --build --rm --no-deps ui-tool npx vitest run \
    --testNamePattern 'a test with spaces'
expect_count 3
pass 'UI test arguments retain their boundaries'

start_case
run_expect 0 go test -run 'Test A|Test B' ./config
expect_command "${COMPOSE[@]}" run --build --rm --no-deps go-tool go test \
    -run 'Test A|Test B' ./config
expect_count 2
pass 'Go tooling arguments retain their boundaries'

start_case
run_expect 0 test reload
expect_command "${COMPOSE[@]}" run --build --rm --no-deps go-tool bash /workspace/tools/dev/test-go-reload.sh
expect_count 2
expect_absent test-db
expect_absent e2e-db
pass 'reload checks run in the Go tool container without a database'

start_case
run_expect 2 test reload unexpected
expect_count 1
pass 'reload checks reject unsupported arguments'

start_case
export FAKE_FAIL_CONTAINS='ui-tool npm run prettier:check' FAKE_FAIL_CODE=41
run_expect 41 check
expect_count 3
pass 'format check failure propagates'

start_case
run_expect 0 install
expect_command "${COMPOSE[@]}" run --build --rm --no-deps -e DEV_FORCE_INSTALL=1 ui-tool true
expect_absent 'stop ui'
expect_absent 'up -d'
expect_count 3
pass 'install refreshes dependencies without starting a previously stopped UI'

start_case
run_expect 0 --install
expect_command "${COMPOSE[@]}" run --build --rm --no-deps -e DEV_FORCE_INSTALL=1 ui-tool true
expect_before 'ui-tool true' 'up --build'
expect_last_command "${COMPOSE[@]}" up --build -d --wait --wait-timeout 300 server ui mail
expect_count 4
pass '--install forces dependency installation before starting development services'

start_case
export FAKE_RUNNING_UI=ui
run_expect 0 --install
expect_before 'stop ui' 'ui-tool true'
expect_before 'ui-tool true' 'up --build'
expect_absent 'up -d --no-deps'
expect_last_command "${COMPOSE[@]}" up --build -d --wait --wait-timeout 300 server ui mail
expect_count 5
pass '--install restores a running UI only once through full-stack startup'

start_case
export FAKE_RUNNING_UI=ui FAKE_FAIL_CONTAINS='DEV_FORCE_INSTALL=1' FAKE_FAIL_CODE=43
run_expect 43 --install
expect_before 'stop ui' 'ui-tool true'
expect_before 'ui-tool true' 'up -d'
expect_absent 'up --build'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'failed --install restores a previously running UI and preserves the install error'

start_case
export FAKE_FAIL_CONTAINS='DEV_FORCE_INSTALL=1' FAKE_FAIL_CODE=43
run_expect 43 --install
expect_absent 'up --build'
expect_count 3
pass 'failed --install propagates the install error without starting services'

start_case
export FAKE_RUNNING_UI=ui
run_expect 0 install
expect_command "${COMPOSE[@]}" stop ui
expect_command "${COMPOSE[@]}" run --build --rm --no-deps -e DEV_FORCE_INSTALL=1 ui-tool true
expect_before 'stop ui' 'run --build'
expect_before 'ui-tool true' 'up -d'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'install stops the live UI before refreshing packages and restores it after success'

start_case
export FAKE_RUNNING_UI=ui FAKE_FAIL_CONTAINS='DEV_FORCE_INSTALL=1' FAKE_FAIL_CODE=43
run_expect 43 install
expect_before 'stop ui' 'run --build'
expect_before 'ui-tool true' 'up -d'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'failed dependency refresh attempts to restore the UI and propagates the error'

for tool_case in vitest prettier; do
    start_case
    export FAKE_RUNNING_UI=ui FAKE_FAIL_CODE=41
    if [ "$tool_case" = vitest ]; then
        export FAKE_FAIL_CONTAINS='ui-tool npx vitest run'
        run_expect 41 test ui
    else
        export FAKE_FAIL_CONTAINS='ui-tool npm run prettier:check'
        run_expect 41 check
    fi
    expect_before 'stop ui' "$FAKE_FAIL_CONTAINS"
    expect_before "$FAKE_FAIL_CONTAINS" 'up -d'
    expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
    expect_count 5
    pass "failed $tool_case restores the running UI and preserves the tool exit code"
done

start_case
export FAKE_RUNNING_UI=ui FAKE_RESTART_FAIL_CODE=46
run_expect 46 check
grep -Fq 'Could not restore the UI.' "$FIXTURE_ROOT/output" || fail 'missing restart failure message'
expect_count 5
pass 'successful tooling reports a failed UI restart'

start_case
export FAKE_RUNNING_UI=ui FAKE_RESTART_FAIL_CODE=46
export FAKE_FAIL_CONTAINS='ui-tool npm run prettier:check' FAKE_FAIL_CODE=41
run_expect 41 check
grep -Fq 'Could not restore the UI.' "$FIXTURE_ROOT/output" || fail 'missing restart failure message'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'tool failure takes precedence when the UI restart also fails'

start_case
export FAKE_RUNNING_UI=ui FAKE_FAIL_CONTAINS='stop ui' FAKE_FAIL_CODE=44
run_expect 44 install
expect_absent 'run --build'
expect_absent 'up -d'
expect_count 3
pass 'failure to stop the UI prevents dependency refresh'

start_case
export FAKE_RUNNING_UI=ui
run_expect 0 test ui
expect_before 'stop ui' 'ui-tool npx vitest run'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'UI tools stop Next.js before the entrypoint can automatically refresh dependencies'

start_case
export FAKE_RUNNING_UI=ui
run_expect 0 npm install 'some-package'
expect_before 'stop ui' 'ui-tool npm install some-package'
expect_last_command "${COMPOSE[@]}" up -d --no-deps --wait --wait-timeout 300 ui
expect_count 5
pass 'npm mutations also stop the live UI before changing shared packages'

start_case
export FAKE_FAIL_CONTAINS='ps --status running' FAKE_FAIL_CODE=45
run_expect 45 install
expect_absent 'run --build'
expect_count 2
pass 'failure to determine UI state prevents dependency refresh'

start_case
run_expect 0 test
expect_command "${COMPOSE[@]}" run --build --rm --no-deps server-test go test -p 1 -count=1 ./...
expect_command "${COMPOSE[@]}" rm --stop --force test-db
expect_last_command "${COMPOSE[@]}" run --build --rm --no-deps ui-tool npx vitest run
expect_absent e2e
expect_count 6
pass 'default tests run server and UI suites with server database cleanup'

start_case
run_expect 0 test e2e
expect_last_command "${COMPOSE[@]}" rm --stop --force e2e-server e2e-db
expect_count 5
pass 'successful E2E tests also clean disposable services'

start_case
export FAKE_FAIL_CONTAINS='server-test go test' FAKE_FAIL_CODE=42
run_expect 42 test all
expect_command "${COMPOSE[@]}" rm --stop --force test-db
expect_absent ui-tool
expect_absent e2e
expect_count 4
pass 'all suites stop after a failure rather than masking it'

start_case
run_expect 2 test all --grep something
run_expect 2 test unknown
run_expect 2 unknown
expect_count 3
pass 'invalid commands and aggregate test arguments cannot start services'

start_case
bash "$CHECKOUT/dev.sh" > "$FIXTURE_ROOT/output" 2>&1
expect_command tmux send-keys -t seatsurfing-dev:0.0 "cd '$CHECKOUT/ui' && npm run dev" Enter
expect_command tmux send-keys -t seatsurfing-dev:0.1 "cd '$CHECKOUT/ui' && npm run test" Enter
expect_command tmux send-keys -t seatsurfing-dev:0.2 "cd '$CHECKOUT/server' && ./run.sh" Enter
expect_command tmux attach-session -t seatsurfing-dev
expect_absent compose
pass 'native launcher retains host frontend, tests, backend, and tmux console'

start_case
bash "$CHECKOUT/dev.sh" --install --clear-db > "$FIXTURE_ROOT/output" 2>&1
expect_command npm ci
expect_command tmux send-keys -t seatsurfing-dev:0.2 "cd '$CHECKOUT/server' && ./run.sh --clear-db" Enter
expect_absent compose
pass 'native install and clear-db flags retain their original behavior'

printf '\n%d launcher regression cases passed.\n' "$passed"
