# TODO

Known work left before or after the production launch. Tick an item off
(or remove it) in the change that does it.

## Security

What is already in place is in [Security](./security.md). Still open:

- [x] **HTTPS.** Caddy in `docker/docker-compose.yaml` with a Let's Encrypt
  certificate, trusted in `backend.trustedProxies` (see
  [Deployment](./deployment.md#https)).
- [ ] **Token in an HttpOnly cookie.** The JWT is in `localStorage`, so any
  XSS could read it (CSP lowers the risk). Moving it to an `HttpOnly`,
  `Secure`, `SameSite` cookie needs CSRF protection and changes on both the
  frontend and the backend.
- [ ] **Refresh tokens.** There are none: when the JWT expires (24h in the
  Docker config) the user signs in again. Short access tokens plus a refresh
  token in an HttpOnly cookie would keep sessions without long-lived JWTs.
- [ ] **CORS.** The shared `free-ran-ue/util` router answers
  `Access-Control-Allow-Origin: *`. Harmless while the token is a bearer
  header, but it must be narrowed to the site's own origin together with the
  cookie change.
- [ ] **Self-host the fonts.** Fonts load from Google Fonts, so the CSP allows
  `fonts.googleapis.com` / `fonts.gstatic.com` and every visitor's IP reaches
  Google. Self-hosting them lets the CSP drop both.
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
- [ ] **Username probing at sign-up.** Registration answers `USERNAME_TAKEN`,
  so anyone can test whether a username exists. Usernames are no longer shown
  to other members; a rate limit is in place, but the answer still tells.

## Operations

- [ ] **Automatic backups.** Backups are manual (the admin page or
  `artemis backup` with the server stopped). Add scheduled backups written by
  the running server (no downtime), keep the last N, ping a dead-man's-switch
  URL (e.g. healthchecks.io) after each one, and copy them off the host
  (rclone to cloud storage, encrypted: backups hold password hashes).
- [ ] **Monitoring.** No health endpoint or alerting: add `GET /api/health`
  (process and database), watch it from an external uptime service, and alert
  on failures.
- [ ] **Log rotation.** The compose services keep unbounded docker logs; cap
  them (`logging` options in `docker/docker-compose.yaml`).
- [ ] **Restore under the maintenance lock.** A restore is refused while the
  platform is locked, so it runs while members can still write (an open
  editor may save over restored data). Allow, or require, managers to restore
  while locked.

## Product

- [ ] **English plurals.** Counts read "1 readers" / "1 novels": the i18n
  layer has no plural forms.
