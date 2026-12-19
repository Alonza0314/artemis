# TODO

Known work left before or after the production launch. Tick an item off
(or remove it) in the change that does it.

## Security

What is already in place is in [Security](./security.md). Still open:

- [x] **HTTPS.** Caddy in `docker/docker-compose.yaml` with a Let's Encrypt
  certificate, trusted in `backend.trustedProxies` (see
  [Deployment](./deployment.md#https)).
- [x] **Token in an HttpOnly cookie.** The JWT is in the `HttpOnly`,
  `SameSite=Strict` cookie `artemis_session` (`Secure` over HTTPS), with a
  signed double-submit CSRF token (see
  [Security](./security.md#sessions-and-csrf)).
- [x] **Refresh tokens.** Access tokens live 15 minutes; the HttpOnly
  `artemis_refresh` cookie (30 days, rotated on every use) renews them
  through `POST /api/auth/refresh`.
- [x] **CORS.** No CORS headers any more (the router is plain gin): the
  frontend is same-origin, so other sites get no access and no preflight.
- [x] **Self-host the fonts.** Inter, Noto Sans TC and Lato come from
  `@fontsource` packages bundled with the frontend; the CSP no longer names
  Google Fonts.
- [ ] **Revoke one session on sign-out.** Sessions are stateless JWTs:
  signing out deletes the browser's cookies, but a copied refresh token stays
  valid until it expires (30 days) unless the member uses 登出所有裝置 or
  changes the password. Storing refresh sessions server-side would let
  sign-out (and a per-device list in Settings) revoke one session.
- [ ] **Shared rate limits.** The limits live in memory: a restart resets them
  and several instances would not share them. Fine for one container; move
  them to a shared store if the platform ever runs more than one.
- [ ] **Initial manager password.** The seeded manager (`backend.username` /
  `backend.password`) only triggers a startup warning while it keeps the
  config password. Consider forcing a change on first sign-in, or seeding the
  password from an environment variable.
- [x] **Ignore `docker/.env`.** In `.gitignore`, with `docker/backups/`.
- [ ] **Account features.** No notice when an account gets rate-limited, no
  two-factor sign-in and no password reset by e-mail.
- [x] **Username probing at sign-up.** One IP gets at most 5
  `USERNAME_TAKEN` answers a day, then every registration from it waits
  (see [Security](./security.md#rate-limits)). Fully hiding whether a
  username exists would need e-mail sign-up (part of **Account features**).

## Operations

- [ ] **Automatic backups.** Backups are manual (the admin page or
  `artemis backup` with the server stopped). Add scheduled backups written by
  the running server (no downtime), keep the last N, ping a dead-man's-switch
  URL (e.g. healthchecks.io) after each one, and copy them off the host
  (rclone to cloud storage, encrypted: backups hold password hashes).
- [ ] **Monitoring.** No health endpoint or alerting: add `GET /api/health`
  (process and database), watch it from an external uptime service, and alert
  on failures.
- [x] **Log rotation.** Both compose services use `json-file` capped at 5 ×
  10 MB (see [Deployment](./deployment.md#logs)).
- [ ] **Restore under the maintenance lock.** A restore is refused while the
  platform is locked, so it runs while members can still write (an open
  editor may save over restored data). Allow, or require, managers to restore
  while locked.

## Product

- [x] **English plurals.** Dictionary strings take the ICU plural syntax
  (see [Languages](./i18n.md#plurals)): "1 reader" / "2 readers".
