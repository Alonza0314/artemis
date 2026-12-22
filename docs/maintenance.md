# Maintenance lock (version updates)

Before rolling out a new version, a platform manager locks the platform from **平台管理 → 版本更新** (`/admin/maintenance`). While it is locked nobody can change anything (managers included), and the AI assistant (MCP) stops too. Once the page shows **鎖定完成**, the manager runs the deploy commands by hand, checks the new version on the same page and unlocks it. The deploy steps are in [Deployment → 版本更新（滾動更新）流程](./deployment.md#版本更新滾動更新流程).

## States

The lock is one record in the database, so it survives a restart (a new image). The state is computed from that record and the server clock on every check; there is no timer that could be missed.

| State | Meaning |
| - | - |
| `none` | Normal |
| `scheduled` | A lock time is set in the future. Everything works; every member sees a notice with the time, the manager's message and, in the last hour, a countdown |
| `locking` | The lock time has passed (or 立即鎖定 was used). New requests are refused; requests that started before the lock are still running |
| `locked` | Locked, and nothing that started before the lock is still running: **鎖定完成**, safe to deploy |

`scheduled` turns into `locking` / `locked` by itself at the lock time. Cancelling a schedule and unlocking are the same action (`DELETE /api/admin/maintenance`); rescheduling replaces the time. A lock time in the past or within 30 seconds locks at once; more than 30 days ahead is refused. While the lock is active it cannot be rescheduled (`MAINTENANCE_ACTIVE`): unlock first.

**The lock is never lifted automatically.** It stays on across restarts until a manager unlocks it.

## What is locked

A middleware runs before every route, and before the MCP endpoint's token check. While the state is `locking` or `locked`, every `/api` route and `/mcp` answers **503** with `{"code": "MAINTENANCE", "message": "..."}` and a `Retry-After` header, for everyone, managers included, reads included (register too).

Still working:

| Route | Who | Why |
| - | - | - |
| `GET /api/maintenance` | anyone | The public status |
| `POST /api/login`, `POST /api/logout` | anyone | So a manager can sign in (logout is a no-op on the server) |
| `GET /api/auth/providers`, `POST /api/auth/google/start`, `GET /api/auth/google/callback`, `POST /api/auth/google/complete` | anyone | Google sign-in, like the password one; `complete` still answers 503 to a link, and signing up (`POST /api/auth/google/signup`) is locked |
| `GET /api/me` | signed in | So the frontend knows who is signed in |
| `/api/admin/maintenance...` | managers | The lock itself |
| `GET /api/admin/backup` | managers | A last backup right before deploying |
| `GET /api/version` | managers | To confirm the new version is running before unlocking |

The manager-only routes keep their usual role check, so for anyone else they answer 401 / 403 as always. The frontend's static files are always served.

**In-flight requests.** The middleware counts the requests the lock applies to as they start and finish (it counts a request in before it checks the lock). The state is `locked` only when the lock is active and that count is 0; until then it is `locking`, and managers see the count. A long request such as a backup restore therefore finishes before 鎖定完成. The bbolt database commits and fsyncs every write transaction, so no extra flush is needed before stopping the container.

## In the app

- **Members** see a notice in the corner while a lock is scheduled (dismissible; it comes back when the time changes). When the platform locks (the status poll, or any API call answering 503 `MAINTENANCE`), a full-screen overlay says 平台維護中 with the manager's message and checks the status every 15 seconds. The app stays mounted underneath, so unsaved editor text stays in memory; the chapter, note and outline editors keep a refused save pending and send it as soon as the platform is unlocked. When the lock is lifted the overlay disappears and a notice offers to reload. A 503 never signs anyone out (only 401 does).
- **Managers** see the same overlay with a button to the 版本更新 page, which works during the lock. The page shows the running version (version, commit, build time, server start), the state (正常運作 / 已排定 with a countdown / 鎖定中… with the number of requests in progress / 鎖定完成 with since when), the schedule form (a local date-time, quick picks of 5 / 15 / 60 minutes, an optional message of up to 300 characters, 排定鎖定 and 立即鎖定 with a confirmation; 修改時間 and 取消排程 while scheduled), 解除鎖定 (with a confirmation) and the deploy steps. It polls the status every 3 seconds while locking, otherwise every 15 seconds.
- **The sign-in page** shows a maintenance notice while locked. Signing in still works; members who sign in see the overlay.

## MCP

While the platform is locked, `POST /mcp` answers HTTP 503 with the same JSON body (`MAINTENANCE`) before the token is checked. AI clients get a clear "platform under maintenance" error and should retry later. During `scheduled` the endpoint works normally.

## Version info

`GET /api/version` answers `{version, commit, buildTime, startedAt}`. `make` and `docker/build_image.sh` (`make docker`) inject the first three at build time with `-ldflags` (`git describe --tags --always --dirty`, the short commit, the UTC build time); a plain `go build` reports `dev`. `startedAt` is when the server process started.

## Storage and backups

The lock is a `MaintenanceRecord` (start time, message, the manager who set it, when) stored through `DbIf` (`GetMaintenance`, `PutMaintenance`, `ClearMaintenance`). It is operational state, not platform data: it is **not part of `Snapshot` or backups**, and a restore neither locks nor unlocks the platform (a restore is refused while locked anyway). The processor keeps a copy in memory, so the middleware never reads the database per request, and reloads it after every change; Artemis runs as a single instance.

Schedule, lock and unlock are logged under the `MNT` tag with the manager's username.

## API

| Endpoint | Who | Description |
| - | - | - |
| `GET /api/maintenance` | anyone | `MaintenanceStatus`: `state`, `startsAt`, `lockedAt` (locking / locked), `message`, `inFlight` (managers; 0 for others), `scheduledBy` (managers), `updatedAt`, `serverTime`. An invalid token is ignored here (never 401) |
| `PUT /api/admin/maintenance` | manager | Body `{startsAt (RFC 3339), message}`: schedule or reschedule. `INVALID_MAINTENANCE` (field `startsAt` or `message`), `MAINTENANCE_ACTIVE` |
| `POST /api/admin/maintenance/lock` | manager | Lock now; optional body `{message}` replaces the message. An active lock keeps its start time |
| `DELETE /api/admin/maintenance` | manager | Cancel the schedule or unlock; idempotent |
| `GET /api/version` | manager | The running build's version |

See [`web/openapi.yaml`](../web/openapi.yaml).
