#!/bin/bash
# Exercise the entrypoint with real npm and a local package, entirely offline.
set -euo pipefail

entrypoint="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/node-entrypoint.sh"
fixture="$(mktemp -d)"
fixture_lock="$HOME/$(basename "$fixture")-dependencies.lock"
trap 'rm -rf "$fixture"; rm -f "$fixture_lock"' EXIT
export npm_config_cache="$fixture/cache" npm_config_offline=true npm_config_audit=false npm_config_fund=false
cd "$fixture"
mkdir local
printf '%s\n' '{"name":"fixture","version":"1.0.0"}' > package.json
printf '%s\n' '{"name":"local","version":"1.0.0"}' > local/package.json
npm install --package-lock-only
printf '%s\n' '{"name":"fixture","version":"1.0.0","dependencies":{"local":"file:local"}}' > package.json

if npm ci > "$fixture/ci.log" 2>&1; then
    echo 'Expected npm ci to reject the stale lockfile' >&2
    exit 1
fi

sh "$entrypoint" npm install --package-lock-only
test ! -e node_modules/local
sh "$entrypoint" true
test -f node_modules/local/package.json
test -s node_modules/.dev-dependencies
printf 'PASS: npm install repairs a stale lockfile and the next tool installs dependencies\n'
