#!/bin/sh
set -eu

# Share installed dependencies with tool containers. Serialize installs so a
# first start and a test command cannot both replace node_modules concurrently.
# The launcher also stops the live UI before UI tooling runs: this installer lock
# alone cannot protect Next.js readers while npm replaces packages.
exec 9>"$HOME/$(basename "$PWD")-dependencies.lock"
flock 9
stamp=node_modules/.dev-dependencies
# Let npm repair a missing or stale lockfile under the same installer lock.
# Options like --package-lock-only can leave the installed tree out of date.
case "${1:-} ${2:-}" in
    "npm install"|"npm i"|"npm add"|"npm ci")
        rm -f "$stamp"
        exec "$@"
        ;;
esac

fingerprint="$(cat package.json package-lock.json; node --version)"
fingerprint="$(printf '%s' "$fingerprint" | sha256sum | cut -d ' ' -f 1)"
if [ "${DEV_FORCE_INSTALL:-0}" = 1 ] || [ ! -f "$stamp" ] || [ "$(cat "$stamp")" != "$fingerprint" ]; then
    npm ci
    printf '%s\n' "$fingerprint" > "$stamp"
fi
flock -u 9
exec 9>&-
exec "$@"
