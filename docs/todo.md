# TODO

Known work left before or after the production launch. Remove an item in
the change that does it.

## Security

What is already in place is in [Security](./security.md). Still open:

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
- [ ] **Account features.** No notice when an account gets rate-limited, no
  two-factor sign-in and no password reset by e-mail.

## Operations

- [ ] **Automatic backups.** Backups are manual (the admin page or
  `artemis backup` with the server stopped). Add scheduled backups written by
  the running server (no downtime), keep the last N, ping a dead-man's-switch
  URL (e.g. healthchecks.io) after each one, and copy them off the host
  (rclone to cloud storage, encrypted: backups hold password hashes).
- [ ] **Monitoring.** No health endpoint or alerting: add `GET /api/health`
  (process and database), watch it from an external uptime service, and alert
  on failures.
- [ ] **Restore under the maintenance lock.** A restore is refused while the
  platform is locked, so it runs while members can still write (an open
  editor may save over restored data). Allow, or require, managers to restore
  while locked.
