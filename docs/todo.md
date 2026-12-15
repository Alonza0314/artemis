# TODO

Known work left before or after the production launch. Tick an item off
(or remove it) in the change that does it.

## Security

What is already in place is in [Security](./security.md). Still open:

- [ ] **HTTPS.** The server only speaks HTTP. Put a reverse proxy (Caddy,
  Nginx or Cloudflare) in front of it for HTTPS, and list it in
  `backend.trustedProxies` so HSTS and the client IP of the rate limits work.
  Decide whether a Caddy service goes into `docker/docker-compose.yaml` or
  only into the deployment docs.
- [ ] **Token in an HttpOnly cookie.** The JWT is in `localStorage`, so any
  XSS could read it (CSP lowers the risk). Moving it to an `HttpOnly`,
  `Secure`, `SameSite` cookie needs CSRF protection and changes on both the
  frontend and the backend.
- [ ] **Refresh tokens.** There are none: when the JWT expires (1h in the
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
- [ ] **Ignore `docker/.env`.** It holds `ARTEMIS_JWT_SECRET`; add it to
  `.gitignore` so the production secret is never committed.
- [ ] **Account features.** No notice when an account gets rate-limited, no
  two-factor sign-in and no password reset by e-mail.
