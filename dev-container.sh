#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"
export DEV_UID="$(id -u)" DEV_GID="$(id -g)"
export DEV_PROJECT_NAME="${DEV_PROJECT_NAME:-seatsurfing-dev}"

usage() {
    cat <<'HELP'
Usage: ./dev-container.sh [command]

  up                  Build/start development services (default)
  down                Stop services; retain database and dependency caches
  logs [service]      Follow service logs
  restart             Recompile and restart the Go backend
  install             Refresh UI dependencies from the lockfile
  --install           Refresh UI dependencies, then start development services
  test [server|ui|e2e|reload|all] [args...]
                      Run tests in containers (default: server and UI)
  check               Check repository formatting
  format              Format repository files
  translations        Add missing translation keys
  npm <args...>        Run npm in the UI container
  go <args...>         Run Go in the backend tooling container
  build               Build the production application image
  reset --yes         Delete ONLY this development database and restart
  config              Validate and print the development Compose config
  help                Show this help

Requires Bash, Git, Docker Engine 25+, and Compose v2.24+ on a non-remapped daemon
(no rootless Docker or userns-remap). See docs/development.md.
HELP
}

command="${1:-up}"
if [ "$#" -gt 0 ]; then shift; fi
case "$command" in help|-h|--help) usage; exit 0 ;; esac

if ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
    echo "Docker with the Compose plugin is required. Install Docker and make sure it is available on PATH." >&2
    exit 1
fi

compose() {
    docker compose --project-name "$DEV_PROJECT_NAME" -f "$SCRIPT_DIR/compose.dev.yaml" "$@"
}

node_tool() {
    local running_ui result=0 restart_result=0
    running_ui="$(compose ps --status running --services ui)"
    # The entrypoint may run npm ci even for read-only tools when the lockfile
    # changes. Next.js must not read this shared dependency tree during a refresh.
    if [ -n "$running_ui" ]; then
        compose stop ui
    fi
    compose run --build --rm --no-deps "$@" || result=$?
    # After a successful --install, the full-stack up below restores the UI.
    # On failure, restore it here before returning the original tool error.
    if [ -n "$running_ui" ] && { [ "$command" != --install ] || [ "$result" -ne 0 ]; }; then
        compose up -d --no-deps --wait --wait-timeout 300 ui || restart_result=$?
        if [ "$restart_result" -ne 0 ]; then
            echo "Could not restore the UI. Inspect ./dev-container.sh logs ui, then retry ./dev-container.sh up." >&2
        fi
    fi
    if [ "$result" -ne 0 ]; then return "$result"; fi
    return "$restart_result"
}

test_reload() {
    compose run --build --rm --no-deps go-tool bash /workspace/tools/dev/test-go-reload.sh
}

test_server() (
    trap 'compose rm --stop --force test-db >/dev/null' EXIT
    compose up -d --wait test-db
    compose run --build --rm --no-deps server-test go test -p 1 -count=1 "$@" ./...
)

test_e2e() (
    trap 'compose rm --stop --force e2e-server e2e-db >/dev/null' EXIT
    # Removing the disposable test services starts every run with fresh data.
    compose rm --stop --force e2e-server e2e-db
    compose up --build -d --wait --wait-timeout 300 e2e-server
    compose run --build --rm --no-deps e2e npx playwright test "$@"
)

# Create mount points as the host user rather than letting Docker create them as root.
mkdir -p ui/node_modules e2e/node_modules \
    .local/container-deps/ui/node_modules \
    .local/container-deps/e2e/node_modules \
    .local/container-deps/node-home \
    .local/container-deps/go-home

case "$command" in
    up|--install)
        if [ "$command" = --install ]; then
            node_tool -e DEV_FORCE_INSTALL=1 ui-tool true
        fi
        compose up --build -d --wait --wait-timeout 300 server ui mail
        printf '\nUI: http://localhost:3000/ui/\nAPI: http://localhost:8080\nMail: http://localhost:8025\nLogin: admin@seatsurfing.local / Sea!surf1ng\n\nUse ./dev-container.sh logs to follow logs; ./dev-container.sh down to stop.\n'
        ;;
    down) compose --profile '*' down ;;
    logs) compose logs -f "$@" ;;
    restart)
        compose restart server
        compose up -d --wait --wait-timeout 300 server
        ;;
    install) node_tool -e DEV_FORCE_INSTALL=1 ui-tool true ;;
    test)
        suite="${1:-unit}"
        if [ "$#" -gt 0 ]; then shift; fi
        case "$suite" in
            server) test_server "$@" ;;
            ui) node_tool ui-tool npx vitest run "$@" ;;
            e2e) test_e2e "$@" ;;
            reload)
                if [ "$#" -gt 0 ]; then echo "Reload checks do not accept arguments." >&2; exit 2; fi
                test_reload
                ;;
            unit|all)
                if [ "$#" -gt 0 ]; then echo "Pass test arguments to an individual suite." >&2; exit 2; fi
                test_server
                node_tool ui-tool npx vitest run
                if [ "$suite" = all ]; then test_reload; test_e2e; fi
                ;;
            *) echo "Unknown test suite: $suite" >&2; exit 2 ;;
        esac
        ;;
    check) node_tool ui-tool npm run prettier:check ;;
    format) node_tool ui-tool npm run prettier:format ;;
    translations) node_tool ui-tool bash ./add-missing-translations.sh ;;
    npm) node_tool ui-tool npm "$@" ;;
    go) compose run --build --rm --no-deps go-tool go "$@" ;;
    build) compose build e2e-server ;;
    reset)
        if [ "$*" != --yes ]; then
            echo "This deletes the development database. Run ./dev-container.sh reset --yes to confirm." >&2
            exit 2
        fi
        compose stop server
        compose up -d --wait db
        compose exec -T db psql -U postgres -d postgres -v ON_ERROR_STOP=1 \
            -c 'DROP DATABASE IF EXISTS seatsurfing WITH (FORCE)' \
            -c 'CREATE DATABASE seatsurfing'
        compose up --build -d --wait --wait-timeout 300 server ui mail
        ;;
    config) compose config ;;
    *) echo "Unknown command: $command" >&2; usage >&2; exit 2 ;;
esac
