#!/bin/bash
# Run inside the Go development image; all source edits use a disposable fixture.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FIXTURE_ROOT="$(mktemp -d /tmp/seatsurfing-reload-test.XXXXXX)"
SOURCE="$FIXTURE_ROOT/source"
RUNTIME="$FIXTURE_ROOT/runtime"
STATE="$FIXTURE_ROOT/state"
AIR_LOG="$FIXTURE_ROOT/air.log"
air_pid=""

cleanup() {
    if [ -n "$air_pid" ]; then
        kill -TERM "$air_pid" 2>/dev/null || true
        for ((attempt = 0; attempt < 100; attempt++)); do
            kill -0 "$air_pid" 2>/dev/null || break
            sleep 0.1
        done
        kill -KILL "$air_pid" 2>/dev/null || true
        wait "$air_pid" 2>/dev/null || true
    fi
    # Also reclaim a fixture child if a failed assertion exposed a watcher leak.
    if [ -f "$STATE/starts" ]; then
        while read -r version pid; do
            case "$(readlink "/proc/$pid/exe" 2>/dev/null || true)" in
                "$RUNTIME/server"|"$RUNTIME/server (deleted)") kill -KILL "$pid" 2>/dev/null || true ;;
            esac
        done < "$STATE/starts"
    fi
    rm -rf "$FIXTURE_ROOT"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    cat "$AIR_LOG" >&2
    exit 1
}

wait_for() {
    local description="$1" deadline=$((SECONDS + 60))
    shift
    until "$@"; do
        if [ "$SECONDS" -ge "$deadline" ]; then
            fail "timed out waiting for $description"
        fi
        sleep 0.1
    done
}

start_count() {
    wc -l < "$STATE/starts"
}

current_pid() {
    awk 'END { print $2 }' "$STATE/starts"
}

started_version() {
    local expected="$1" previous_count="$2" version pid
    read -r version pid < <(tail -n 1 "$STATE/starts")
    [ "$(start_count)" -gt "$previous_count" ] && [ "$version" = "$expected" ] && kill -0 "$pid" 2>/dev/null
}

stopped_pid() {
    grep -Fxq "$1" "$STATE/stops" && ! kill -0 "$1" 2>/dev/null
}

watcher_stopped() {
    ! kill -0 "$air_pid" 2>/dev/null
}

write_version() {
    printf 'package value\n\nconst Version = "%s"\n' "$1" > "$SOURCE/internal/value/.value.tmp"
    mv "$SOURCE/internal/value/.value.tmp" "$SOURCE/internal/value/value.go"
}

mkdir -p "$SOURCE/internal/value" "$RUNTIME" "$STATE"
: > "$STATE/starts"
: > "$STATE/stops"
: > "$AIR_LOG"
command -v air >/dev/null || fail 'Air is required; run this test in the Go development image'
command -v go >/dev/null || fail 'Go is required; run this test in the Go development image'
cat > "$SOURCE/go.mod" <<'MOD'
module example.com/reload-fixture

go 1.27.0
MOD
cat > "$SOURCE/main.go" <<'GO'
package main

import (
    "fmt"
    "os"
    "os/signal"
    "path/filepath"
    "syscall"

    "example.com/reload-fixture/internal/value"
)

func record(name, line string) {
    file, err := os.OpenFile(filepath.Join(os.Getenv("GO_RELOAD_TEST_STATE"), name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
    if err != nil { panic(err) }
    defer file.Close()
    if _, err := fmt.Fprintln(file, line); err != nil { panic(err) }
}

func main() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
    record("starts", fmt.Sprintf("%s%s %d", value.Version, value.Suffix, os.Getpid()))
    <-signals
    record("stops", fmt.Sprint(os.Getpid()))
}
GO
printf 'package main\n' > "$SOURCE/ignored_test.go"
write_version initial
printf 'package value\n\nconst Suffix = ""\n' > "$SOURCE/internal/value/suffix.go"

export GO_RELOAD_TEST_STATE="$STATE"
(
    cd "$SOURCE"
    exec air -c "$SCRIPT_DIR/air.toml" \
        --tmp_dir "$RUNTIME" \
        --build.cmd "go build -buildvcs=false -o '$RUNTIME/server' ." \
        --build.entrypoint "$RUNTIME/server"
) > "$AIR_LOG" 2>&1 &
air_pid=$!

wait_for 'initial fixture startup' started_version initial 0
printf 'PASS: initial build and startup\n'

before="$(start_count)"
old_pid="$(current_pid)"
write_version edited
wait_for 'nested source edit rebuild' started_version edited "$before"
wait_for 'graceful shutdown on source edit' stopped_pid "$old_pid"
printf 'PASS: nested Go edit rebuilds and gracefully replaces the process\n'

before="$(start_count)"
old_pid="$(current_pid)"
# Update two existing files in one debounce window. In-place writes preserve the
# watched paths so checksum filtering cannot escape this case via a new file.
printf 'package value\n\nconst Version = "batch"\n' > "$SOURCE/internal/value/value.go"
printf 'package value\n\nconst Suffix = "+batch"\n' > "$SOURCE/internal/value/suffix.go"
wait_for 'both edits in one build' started_version batch+batch "$before"
wait_for 'graceful shutdown on batched edits' stopped_pid "$old_pid"

before="$(start_count)"
old_pid="$(current_pid)"
printf 'package value\n\nconst Suffix = ""\n' > "$SOURCE/internal/value/suffix.go"
wait_for 'second file revert rebuild' started_version batch "$before"
wait_for 'graceful shutdown on second file revert' stopped_pid "$old_pid"

# Revert the other file too, so this catches stale checksums whichever event the
# watcher processed first. Verify the running binary, not just watcher output.
before="$(start_count)"
old_pid="$(current_pid)"
printf 'package value\n\nconst Version = "edited"\n' > "$SOURCE/internal/value/value.go"
wait_for 'first file revert rebuild' started_version edited "$before"
wait_for 'graceful shutdown on first file revert' stopped_pid "$old_pid"
printf 'PASS: batched edits and subsequent file reverts run the current code\n'

before="$(start_count)"
old_pid="$(current_pid)"
printf '\n// Exercise module-file watching.\n' >> "$SOURCE/go.mod"
wait_for 'go.mod rebuild' started_version edited "$before"
wait_for 'graceful shutdown on module edit' stopped_pid "$old_pid"
printf 'PASS: go.mod edits restart the backend\n'

before="$(start_count)"
old_pid="$(current_pid)"
printf 'package main\n\n// Editing tests must not restart the server.\n' > "$SOURCE/ignored_test.go"
sleep 2
[ "$(start_count)" -eq "$before" ] || fail 'editing an ignored test file restarted the server'
kill -0 "$old_pid" 2>/dev/null || fail 'editing an ignored test file stopped the server'
printf 'PASS: test-only edits do not restart the backend\n'

printf 'package value\n\nthis is invalid Go\n' > "$SOURCE/internal/value/.value.tmp"
mv "$SOURCE/internal/value/.value.tmp" "$SOURCE/internal/value/value.go"
wait_for 'compile failure to stop the stale process' stopped_pid "$old_pid"
kill -0 "$air_pid" 2>/dev/null || fail 'watcher exited after a compile error'
[ "$(start_count)" -eq "$before" ] || fail 'compile failure started another stale process'
printf 'PASS: compile failure stops stale code and keeps the watcher alive\n'

write_version recovered
wait_for 'recovery after correcting the source' started_version recovered "$before"
printf 'PASS: correcting a compile error automatically restores the backend\n'

old_pid="$(current_pid)"
kill -TERM "$air_pid"
wait_for 'graceful final application shutdown' stopped_pid "$old_pid"
wait_for 'watcher shutdown' watcher_stopped
wait "$air_pid" || fail 'watcher returned an error during shutdown'
air_pid=""
printf 'PASS: stopping the watcher gracefully stops its application\n'
printf '\n8 Go reload checks passed.\n'
