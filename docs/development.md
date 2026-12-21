# Local development

Choose the native workflow or the optional container workflow. Both use the same
source code; neither requires an editor Dev Container extension.

## Native development

The existing `./dev.sh` workflow runs Node and Go on your machine, with tmux for the
development console. Install Node 24 or newer, Go 1.27, tmux, and Docker locally;
the build and translation scripts also use jq and Bash. The launcher uses Docker
for PostgreSQL and MailHog, as before.

```bash
./dev.sh --install                    # Install UI dependencies and start
./dev.sh                              # Start with existing dependencies
```

The tmux console provides `restartServer`, `prettierFormat`, and
`add-missing-translations`. The existing `./dev.sh --clear-db` option still resets
the native workflow's development database. Use it only when you intend to discard
that data.

Run tools directly with your installed runtimes:

```bash
(cd server && ./test.sh)
(cd ui && npx vitest run)
(cd ui && npm run prettier:check)
(cd ui && npm run prettier:format)
```

Native browser tests retain their existing setup: build the UI, run a separate
backend with a test database, install Playwright browsers in `e2e`, then run
`UI_URL=http://localhost:8080 npx playwright test` there. Never point browser tests
at data you want to keep. `build.sh` and `server/run.sh` are unchanged.

## Container development (optional)

The container workflow requires Bash, Git, Docker Engine 25 or newer, and Compose
v2.24 or newer, using a daemon without UID remapping. Engine 25 is required for
the E2E server's fast startup health probes (`start_interval`). Rootless Docker and Docker's
`userns-remap` mode are not supported: bind-mounted directories would not be
writable by the containers' matching numeric host UID/GID. Use Docker Desktop's
WSL integration or a rootful Docker Engine without user namespace remapping.
Node, npm, Go, jq, PostgreSQL, MailHog, and browser-test dependencies
run in containers. No host language runtimes or tmux are required.

On Windows, enable Docker Desktop's WSL integration for your distribution (or use
a working Docker Engine inside WSL). Keep the checkout in the WSL Linux filesystem,
for example `~/dev/seatsurfing`, for reliable file watching and better performance
than `/mnt/c`. Edit the checkout normally; containers bind-mount its source files.
Docker's [WSL guidance](https://docs.docker.com/desktop/features/wsl/best-practices/)
explains the filesystem requirements.

## Start and stop

```bash
./dev-container.sh
./dev-container.sh logs
./dev-container.sh down
```

The first start downloads images and installs dependencies, then waits for the UI
and backend to become healthy. Later starts reuse dependency and compiler caches.
`./dev-container.sh` returns once services are ready; they continue running in the background.

| Service        | Address                   |
| -------------- | ------------------------- |
| Development UI | http://localhost:3000/ui/ |
| Backend API    | http://localhost:8080     |
| Captured email | http://localhost:8025     |

Log in with `admin@seatsurfing.local` / `Sea!surf1ng` on a newly initialized database.
Only these local HTTP ports are published, bound to loopback. PostgreSQL and SMTP
are available to containers on the Compose network.

Next.js reloads frontend edits automatically. The Go backend also rebuilds and
restarts automatically when you save `.go`, `go.mod`, `go.sum`, or JSON resource
files under `server/`. Changes are grouped with a 500 ms delay. Test files
(`*_test.go`), vendored code, and test fixtures do not trigger a restart.

The Go development image includes [Air](https://github.com/air-verse/air), pinned
to v1.67.6, to handle file watching, rebuilds, and graceful process replacement.
This is a development tool only: production images and application dependencies
are unchanged. Configuration lives in `tools/dev/air.toml`; temporary binaries
stay inside the container, while Go's dependency and build caches stay in the
filesystem directories documented below.

Compiler errors appear in `./dev-container.sh logs server`. A failed build stops
the previous backend so stale code is not served; saving a valid change starts it
again. This restarts the Go process, so in-memory state is reset. Restarting can
require signing in again because the default JWT signing key is ephemeral.

You can still force a backend restart:

```bash
./dev-container.sh restart
```

Use `./dev-container.sh up` after changing `server/.env` or Compose configuration,
and `./dev-container.sh restart` after changing `tools/dev/air.toml`.
Environment values are loaded by Compose, not by the file watcher.
The native `./dev.sh` workflow retains its existing manual
`restartServer` command.
Use the UI on port 3000 for development and hot reload; the backend's UI proxy is
also configured, but is not the hot-reload entry point.

## Tool commands

```bash
./dev-container.sh test                         # Go and UI unit tests
./dev-container.sh test server -run TestBookings
./dev-container.sh test ui src/util/Validation.test.ts
./dev-container.sh test e2e                     # Chromium and WebKit
./dev-container.sh test e2e --project=chromium
./dev-container.sh test reload                  # Automatic Go rebuild/restart checks
./dev-container.sh test all                     # Application suites and reload checks
./dev-container.sh check                        # Repository-wide Prettier check
./dev-container.sh format                       # Repository-wide Prettier formatting
./dev-container.sh translations                 # Propagate missing translation keys
./dev-container.sh npm install <package>        # Update UI dependencies and lockfile
./dev-container.sh go fmt ./...                 # Backend tooling
./dev-container.sh build                        # Production image: seatsurfing-dev-app
```

Tool containers run as your host user so generated files belong to you. Dependencies
and caches live in ordinary directories inside the checkout, bind-mounted into the
containers. The launcher creates these directories before starting Docker:

| Host path                                        | Contents                                        |
| ------------------------------------------------ | ----------------------------------------------- |
| `.local/container-deps/ui/node_modules/`         | UI packages                                     |
| `.local/container-deps/e2e/node_modules/`        | Browser-test packages                           |
| `.local/container-deps/node-home/`               | npm download cache and dependency-install locks |
| `.local/container-deps/go-home/go/`              | Go modules and installed Go tools               |
| `.local/container-deps/go-home/.cache/go-build/` | Go compilation cache                            |

These files are directly accessible from the host and excluded from Git, production
Docker build contexts, and repository formatting. Container packages stay separate
from native `ui/node_modules` and `e2e/node_modules`. A host editor does not
automatically resolve packages from these separate directories; native development
still uses its own dependency installation.

Exclude the cache tree from your editor's file watcher to avoid watching thousands
of dependency files. For VS Code, merge this into your workspace settings
(`.vscode/settings.json`):

```json
{
  "files.watcherExclude": {
    "**/.local/container-deps/**": true
  }
}
```

UI dependencies install automatically when `package.json`, `package-lock.json`, or
the Node version changes. `./dev-container.sh install` forces a clean install
from the lockfile; `./dev-container.sh --install` forces that install and then starts
the development services. If you edited `ui/package.json` first, run
`./dev-container.sh npm install` to update the lockfile before the next clean install.
All UI tool commands (including `install`, `npm`, UI tests, formatting, and
translations) stop a running UI before accessing its shared dependency tree and
attempt to restart it after either success or failure. This also protects against
automatic installs triggered by a changed lockfile. The tool's failure exit code
is preserved even if the restart also fails; if only the restart fails, the command
returns that failure instead. A broken dependency install can still prevent the UI
from becoming healthy; inspect `./dev-container.sh logs ui`, fix the error, then run
`./dev-container.sh up`. An already stopped UI is left stopped by tool commands.
Run launcher commands sequentially, and use only one development Compose project
per checkout at a time, because projects share these dependency directories.

Use `./dev-container.sh build` for production builds while developing. It builds through the
production Dockerfile without touching the live UI's `build` directory. Running
`./dev-container.sh npm run build` instead would overwrite that directory while Next.js is
using it.

Go tests run with caching disabled and packages serialized (`-p 1 -count=1`) against
a disposable PostgreSQL instance. Browser tests build a separate production app,
initialize their own disposable database, and run Playwright in another container.
The browser versions are installed from `e2e/package-lock.json`. Test services are
removed after each run, including failures. Development data is never used for tests.
Run one invocation of each test suite at a time per Compose project.

Playwright reports, screenshots, and traces are written under `e2e/playwright-report`
and `e2e/test-results` in the checkout. Browser tests run headlessly; interactive
browser debugging and editor language servers are not configured by this launcher.

## Data and configuration

The development network uses a 1350-byte MTU to support WSL and VPN connections
with a smaller packet limit than Docker's usual 1500 bytes. A mismatch can cause
outbound TLS handshakes to time out, including Entra SSO token exchange and
UserInfo requests, even when the same URLs work from the host.

Set `DEV_NETWORK_MTU` in the shell running the launcher if your network requires
a different value. Existing Docker networks must be recreated for MTU changes
to take effect:

```bash
./dev-container.sh down
DEV_NETWORK_MTU=1350 ./dev-container.sh up
```

Keep the override set for subsequent launcher commands. These commands preserve
the development database and dependency caches.

`./dev-container.sh down` preserves the development database and dependency caches. Rebuilding
images also preserves them. Only PostgreSQL data uses a named Docker volume.

To clear container dependencies and caches, stop any running tool commands, then:

```bash
./dev-container.sh down
chmod -R u+w .local/container-deps/
rm -rf .local/container-deps/
```

The Go development image uses `GOFLAGS=-modcacherw` so newly downloaded modules
remain writable. The `chmod` step also handles read-only modules downloaded with
older images. The next launcher invocation
recreates the directories and downloads dependencies as needed. This does not
affect the database or native dependency installations.

When upgrading from the earlier volume-based container workflow, run
`./dev-container.sh down` followed by `./dev-container.sh up`. Dependencies install
into the new filesystem directories on the first run. Old dependency volumes are
no longer used and are not deleted automatically; the database volume is reused.

To explicitly discard this development database:

```bash
./dev-container.sh reset --yes
```

This resets only the `seatsurfing` database belonging to this development Compose
project and starts the application again. It does not delete caches or databases
from the native `server/run.sh` workflow, production Compose, or other projects.
Omitting `--yes` makes no database changes. The container launcher uses `reset --yes`;
the native launcher's `--clear-db` option remains available separately.

Optional application settings can go in `server/.env` using Compose env-file syntax.
The development Compose configuration takes precedence for database, SMTP, ports,
development mode, and the local encryption key. Test containers do not load this
file. Do not put production credentials into this development environment.

The default Compose project is `seatsurfing-dev`; set `DEV_PROJECT_NAME` consistently
to use another project name. Services use ports 3000, 8080, and 8025, so stop the
native development launcher or other services occupying those ports first. Changing
the project name isolates the database volume but does not change the published
ports. Dependency and cache directories are shared by container projects using
the same checkout.

```bash
./dev-container.sh config                       # Inspect resolved Compose configuration
./dev-container.sh logs server                  # Inspect startup/compiler errors
./dev-container.sh logs ui                      # Inspect dependency or frontend errors
bash tools/dev/test-launcher.sh       # Launcher regression tests; no Docker needed
bash tools/dev/test-postgres-readiness.sh # Socket-only startup regression; disposable database
```

## Switching workflows

Stop the current workflow before starting the other: both use the same HTTP ports
and UI build directory. Use `./dev-container.sh down` to stop the container workflow,
or stop the native tmux session and its backend before starting containers.

Dependencies are separate: native npm uses the checkout's `ui/node_modules`, while
containers bind-mount `.local/container-deps/ui/node_modules` over that directory
inside the container. The same arrangement applies to `e2e/node_modules`.
When switching to native
development, run `./dev.sh --install` to populate or refresh its dependencies.
Source changes and lockfiles are shared; databases are separate and are not copied
automatically between workflows. The production `docker-compose.yaml` remains
independent of both.
