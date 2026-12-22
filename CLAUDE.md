# CLAUDE.md

Artemis (Chinese name 書月閣): a web app for writing and reading novels. Every registered member is both an author and a reader; the sidebar has an author area (作者區) and a reader area (讀者區), never separate account types. Full-stack web app: Go (gin) backend + React (Vite, TypeScript) frontend. The backend serves both the API under `/api` and the built frontend, so they share one origin.

## Layout

| Path | What |
| - | - |
| `web/openapi.yaml` | API spec, the single source of truth for every endpoint |
| `web/frontend/src/api/` | Generated typescript-axios client. Never edit by hand |
| `web/frontend/src/apiClient.ts` | The `api` instance every page uses: CSRF header, 401 handling (the session is an HttpOnly cookie, see `auth/session.ts`) |
| `web/frontend/src/page/<name>/` | One folder per page (`XxxPage.tsx` + `xxx-page.module.css`), rendered inside `components/layout/AppLayout` (sidebar + `<Outlet />`) |
| `web/frontend/src/components/` | Shared components (button, modal, pager, sidebar, ...) |
| `web/frontend/src/i18n/` | Dictionaries (`locales/en.ts`, `locales/zh-TW.ts`), `useI18n()`, browser language detection |
| `web/backend/internal/api_<area>.go` | Routes and gin handlers of one area |
| `web/backend/internal/processor/` | Business logic, returns `*model.ErrorDetail` on failure |
| `web/backend/internal/mcp/` | The MCP server at `/mcp` (tools, prompts, AI-token auth); calls the processor with an AI `Actor` |
| `web/backend/internal/context/` | State and storage: `db.go` (the `DbIf` interface, records, errors, `newDb`), `dbContext.go`, one file per DB implementation (`dbBbolt.go`) |
| `web/backend/model/` | Request / response structs |
| `README.md` / `docs/` | README: overview, quick start, docs index only. Details go in `docs/` by topic (development, deployment, integration-test, accounts, security, author, novel, mcp, stats, analytics, levels, rankings, shelf, backup, maintenance, theme, i18n, todo) |
| `integration-test/` | Integration tests against the docker image: `test.sh`, one `scripts/<name>.sh` per test, Go tests in `gotest/<name>_test.go` named `Test<Name>...` |
| `config.yaml` / `docker/config.yaml` / `integration-test/config.yaml` | Local / docker / integration-test config, keep all three in sync with `config/config.go` |

## Adding an API

1. Add the path and schemas to `web/openapi.yaml`. Paths behind login get `security: [ { cookieAuth: [] } ]` (the session cookie).
2. Run `make openapi` to regenerate `web/frontend/src/api`.
3. Backend:
   - request / response structs in `model/`
   - logic in `processor/<area>.go`
   - a `getXxxRoutes()` + handlers in `internal/api_<area>.go`, each `HandlerFunc` wrapped with `withLogging(name, logger, handler)`
   - register it in `addServices` (`internal/backend.go`): `authGroup` if it needs login, `apiGroup` otherwise
4. Frontend: call it through `api.xxx()` from `apiClient.ts`. Show errors as translated messages: map `errorStatus(error)` to a dictionary key (see `LoginPage.tsx`), don't show the backend's English text.

Postman is not used; do not add a collection.

## Rules

- **Accounts:** every user is a reader; `isAuthor` is opt-in (Settings); `adminRole` is `none` / `reviewer` / `manager` (manager ⊇ reviewer). The JWT carries only the user id: the auth middleware loads the user from the DB on every request (deleted or disabled -> 401), and permissions are checked from that user, never from token claims. Gate admin routes with the role middleware (reviewer+ for review, manager for user management); the frontend guards (`RequireAuthor`, `RequireReviewer`, `RequireManager`) only hide UI. Errors answer `{code, message}`; the frontend translates `code`.
- **The session is an HttpOnly cookie.** The access JWT lives only in the `artemis_session` cookie (short-lived; `apiClient.ts` renews it through `POST /api/auth/refresh` with the HttpOnly `artemis_refresh` cookie on a 401): never put it in a response body, never read or store it in frontend code. Every POST / PUT / PATCH / DELETE under `/api` sends `X-CSRF-Token` (axios does it in `apiClient.ts`; a hand-made `fetch` must too, see `reader/position.ts`). See `docs/security.md#sessions-and-csrf`.
- **Google sign-in links by Google's account id (`sub`), never by email.** A Google account linked to no account is offered a new account (the member picks the username) but never merged into an existing one; members link Google from Settings while signed in. An account needs a password or a linked sign-in. See `docs/accounts.md#google-sign-in`.
- **401 means "our own JWT is invalid", nothing else.** The frontend logs the user out on any 401 (`apiClient.ts`). When a call the backend makes to another service is rejected, answer 502 (or 403), never pass its 401 through.
- **Never hard-code the API host or port in the frontend.** Use `apiBaseUrl` from `apiClient.ts` (the page's own origin). For a WebSocket, derive it: `apiBaseUrl.replace(/^http/, 'ws')`.
- **Theme: colors, fonts, radii, spacing and shadows come from the CSS variables in `web/frontend/src/index.css`.** The UI is neutral and calm: app background `--color-bg` #F6F7F7, white surfaces with 1px `--color-border` #E3E6E6 borders, text `--color-text` #111B1A / muted #55605F / subtle #68716F, one sans (`--font-sans`) for the UI and the serif (`--font-reading`) only for manuscript and reading pages; fonts are self-hosted (`@fontsource`, imported in `main.tsx`), never from a third-party host. The teal accent (`--color-accent` #14857A, `--color-accent-stronger` #117A70 for text and links, `--color-accent-soft` for selected states) is used sparingly: primary action, active navigation, links, focus rings, data. Radii 6/8/12px (`--radius-sm/md/lg`), no card shadows (only popovers, menus and modals). The brand colors (`--artemis-background` #E6F5F3, `--artemis-primary` #1BA396, `--artemis-moon` #29B3A1, `--artemis-paper` #F1F0EE) are for the logo and artwork. Use `var(--color-*)` in CSS modules, never raw hex; icons are `lucide-react` through `components/icon/Icon`. The outline canvas keeps its previous look through `page/novel/outline-legacy-theme.module.css`. Source artwork is in `assets/`, web-sized copies in `web/frontend/public/`.
- **No hard-coded UI text.** Every user-visible string (labels, buttons, aria-labels, toasts) goes through `t('area.key')` from `useI18n()`. Add the key to `i18n/locales/en.ts` first (the source of truth), then to every other locale; `pnpm build` fails on a missing or unknown key. Use `{name}` placeholders, not string concatenation, and the ICU plural syntax for counts in English (`'{count, plural, one {# reader} other {# readers}}'`, see `docs/i18n.md#plurals`). The app name is `t('brand.name')` too (Artemis / 書月閣).
- **Storage only through `DbIf`.** The processor never touches a database directly, so switching `db.type` in config switches the DB. A new storage method goes into `DbIf` + every implementation (no pass-through wrappers: `dbContext` embeds `DbIf`); rules such as uniqueness or the last-manager check belong to the contract and get a case in `internal/context/db_test.go`, which every implementation must pass. A new data type must also be added to `Snapshot` (so backups include it) and to the backup format in `processor/backup.go` (see `docs/backup.md`). The one exception is operational state such as the maintenance lock (`MaintenanceRecord`) and the minute / hour points of the platform analytics: it stays out of `Snapshot` and backups, and `Restore` never touches it (see `docs/maintenance.md`, `docs/analytics.md`).
- **The AI is an assistant.** MCP tools only work inside the author's novels, through the same processor methods as the HTTP API (so the same validation and conflicts apply), passing an AI `Actor` so the change is recorded in the history and gets an AI mark. Never add tools for the account, settings, author profile, admin, backups or tokens, or for deleting a novel. Every write of novel data records a revision (`processor` takes an `Actor`); a new kind of novel data needs revisions, restore, AI marks and MCP tools too (see `docs/novel.md#history`). Covers are the one exception: binary, author-only, not in the history. Review and publishing workflow state (submit, withdraw, review decisions, publish, `listedAt`) is not novel data either: never revisioned, no MCP tools for it, and restoring a chapter never restores its status (see `docs/novel.md#review-and-publishing`).
- A new logger tag needs both `logger/tag.go` and a field in `logger/logger.go`.
- **Config and compose changes go everywhere.** A new or changed config field goes in `config/config.go`, `config.yaml`, `docker/config.yaml` **and `integration-test/config.yaml`**. A change to `docker/docker-compose.yaml` (ports, volumes, env, command, services) is mirrored in `integration-test/docker-compose.yaml`, so the integration tests run the image the way it is deployed.
- **Every feature has integration tests.** A new feature or API, or a change to one, comes with tests in `integration-test/gotest/<area>_test.go` (named `Test<Area>...`) that exercise it through the HTTP API of the docker image: the happy path, the permission boundaries and the error codes. A new area also gets `integration-test/scripts/<area>.sh` and a step in `.github/workflows/integration-test.yaml` (see `docs/integration-test.md`).
- Files embedded with `//go:embed` under `web/backend` trigger a rebuild in `make` like `.go` files do.
- Commit messages follow Conventional Commits (`feat:`, `fix:`, `chore:`, ...), checked in CI.

## Commands

| Task | Command |
| - | - |
| Build backend + frontend | `make` |
| Run | `make run` (serves on the `backend.port` in `config.yaml`, default 8888) |
| Frontend with hot reload | `make run`, then `pnpm dev` in `web/frontend` (proxies `/api` to :8888, or `VITE_DEV_API_TARGET`) |
| Regenerate API client | `make openapi` |
| Backend tests | `cd web/backend && go test ./...` |
| Integration tests | `cd integration-test && ./test.sh build all` (or `./test.sh <name>...`); see `docs/integration-test.md` |
| Lint | `make lint` (backend), `pnpm lint` in `web/frontend` |

Before calling a change done, the backend must build, test and lint clean, `pnpm build` must pass in `web/frontend`, and `cd integration-test && ./test.sh build all` must pass (with integration tests for whatever the change added).
