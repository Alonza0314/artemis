# Security

What protects sign-in and the site, how to configure it, and what to set up when deploying behind a reverse proxy.

## JWT secret

Sign-in tokens are HS256 JWTs signed with `backend.jwt.secret`. Anyone who knows the secret can sign in as anyone, so:

- **The environment variable `ARTEMIS_JWT_SECRET` wins over the config file.** Production keeps the secret out of `config.yaml` (and out of git).
- **The server refuses to start** when the secret is empty, a known default or placeholder (`artemis-change-me`, `change-me`, `secret`, anything containing `change-me`, ...) or shorter than 32 bytes. The log says why and how to make one:

    ```bash
    openssl rand -base64 48
    ```

- Changing the secret signs everyone out (every token becomes invalid).

| Config | Secret |
| - | - |
| `config.yaml` (local runs) | A fixed dev-only secret, so local sessions survive restarts. It is in git: never use it anywhere reachable. |
| `docker/config.yaml` | Empty on purpose: the container only starts with `ARTEMIS_JWT_SECRET` set. `docker/docker-compose.yaml` requires it (`${ARTEMIS_JWT_SECRET:?...}`), from the shell or a `.env` file next to the compose file. |
| `integration-test/config.yaml` | Empty like docker; `integration-test/docker-compose.yaml` passes a fixed test-only secret through `ARTEMIS_JWT_SECRET`, so CI needs no `.env`. |

See [Deployment](./deployment.md#docker-compose) for the `.env` file.

## Passwords

- Stored as bcrypt hashes, never returned by the API. Signing in with an unknown username takes about as long as with a wrong password.
- **Rule when a password is set** (register, change password): at least **8 characters** (counted as characters, so 8 Chinese characters are enough) and at most **72 bytes** in UTF-8, bcrypt's input limit (it would silently ignore the rest). Errors: 400 `WEAK_PASSWORD` / `PASSWORD_TOO_LONG` with `field` (`password` or `newPassword`); the frontend shows the rule ("至少 8 個字元") under the password fields.
- Existing accounts with shorter passwords still sign in; the rule only applies to new passwords.
- **The seeded platform manager** (`backend.username` / `backend.password`, `admin` / `0000` in the shipped configs) is created with the config password as is. On every start the server logs a `SECURITY` warning while that account still signs in with the config password: sign in and change it in Settings before opening the site.

## Rate limits

In memory, per process (several instances would each count on their own). Over a limit the API answers **429 `TOO_MANY_REQUESTS`** with a `Retry-After` header (seconds); 429 never signs anyone out. The frontend shows 「嘗試次數過多，請稍後再試。」 on sign-in, registration and password change.

| Endpoint | Counted | Default |
| - | - | - |
| `POST /api/login`, `POST /api/auth/google/start` | every attempt, per client IP (one counter) | 20 per minute |
| `POST /api/login` | failed attempts, per username (case-insensitive, unknown usernames too) | 5 per 15 minutes; a successful sign-in resets it |
| `POST /api/register`, `POST /api/auth/google/signup` | every attempt, per client IP | 10 per hour |
| `POST /api/register`, `POST /api/auth/google/signup` | `USERNAME_TAKEN` answers, per client IP | 5 per 24 hours; then every attempt from that IP waits |
| `PUT /api/me/password` | wrong current passwords, per user | 5 per 15 minutes; a successful change resets it |
| `/mcp` | rejected AI access tokens (401), per client IP | 30 per 15 minutes |

- A window starts at a key's first counted attempt; once full, the key waits until the window ends.
- The per-username limit locks the username, not the IP: once locked, even the right password gets 429 until the window ends. That stops a password being guessed from many IPs, at the price that someone can keep an account locked by failing on purpose; the per-IP limit slows that down.
- Login attempts are counted before the password is checked, so parallel guesses cannot slip past the limit; attempts that are refused before the password is checked (e.g. an invalid request) are not counted as failures.
- **Username probing:** registration has to say when a username is taken (409 `USERNAME_TAKEN`), which also tells that the account exists. Usernames are never shown to other members, the answer takes as long as a successful registration (the password is hashed first either way), and one IP only gets 5 such answers a day; after that every registration from it gets 429, a free username too, so 429 vs 201 tells nothing. Someone with many IPs can still test a few names from each; hiding the answer completely needs e-mail sign-up (see [TODO](./todo.md#security)).
- Memory is bounded: expired keys are swept lazily, and each limiter tracks at most 100 000 keys.

Config (`backend.rateLimit`, every field optional; zero or missing takes the default):

```yaml
rateLimit:
  loginPerIP: 20
  loginIPWindow: 1m
  loginFailuresPerUsername: 5
  loginFailureWindow: 15m
  registerPerIP: 10
  registerWindow: 1h
  registerTakenPerIP: 5
  registerTakenWindow: 24h
  passwordFailuresPerUser: 5
  passwordFailureWindow: 15m
  mcpFailuresPerIP: 30
  mcpFailureWindow: 15m
```

`integration-test/config.yaml` sets the per-IP limits very high, because every integration suite calls from the same IP.

## Sessions and CSRF

The browser keeps the session in cookies, never in JavaScript. Signing in (register, login, change password, 登出所有裝置) sets:

| Cookie | Holds | Lifetime | Flags |
| - | - | - | - |
| `artemis_session` | the access token (JWT, `typ: access`) | `backend.jwt.expiresIn` (15m) | `HttpOnly`, `SameSite=Strict`, `Path=/`, `Secure` over HTTPS |
| `artemis_refresh` | the refresh token (JWT, `typ: refresh`) | `backend.jwt.refreshExpiresIn` (720h) | `HttpOnly`, `SameSite=Strict`, `Path=/api/auth` (sent to the refresh route only), `Secure` over HTTPS |
| `artemis_csrf` | the CSRF token | as the refresh token | readable by the page, `SameSite=Strict`, `Path=/`, `Secure` over HTTPS |

- **Refresh:** when a request answers 401, the frontend calls `POST /api/auth/refresh` once (shared by every request waiting on it) and sends the request again. The refresh route checks the refresh token, the account (exists, enabled, same token version) and the CSRF token, then sets all three cookies anew: the refresh token rotates, so a session in use never runs out and one left alone ends after `refreshExpiresIn`. A dead refresh token (401) gets its cookies deleted and the member signs in again. Refreshing works while the platform is locked for maintenance.
- An access token is never accepted as a refresh token or the other way round (`typ` claim). Tokens without the claim, from before it existed, count as access tokens.

- **No script can read the JWT.** It is never in a response body, and the backend does not accept it in an `Authorization` header. An XSS can still act on the open page, but it can no longer carry the session away.
- **CSRF:** every `POST` / `PUT` / `PATCH` / `DELETE` under `/api` needs the `X-CSRF-Token` header (403 `CSRF_FAILED` otherwise). Signed in, it must equal the `artemis_csrf` cookie, and the token must be one the server minted for this account (a random nonce plus an HMAC of it and the user id, keyed with the JWT secret), so a token from another account never passes. Before sign-in any non-empty value is enough: an HTML form on another site can't set a header at all. `SameSite=Strict` already keeps the cookies off requests from other sites.
- **`Secure`** is set when the client came over HTTPS: TLS on the connection, or `X-Forwarded-Proto: https` from a [trusted proxy](#reverse-proxy-and-https). A plain-http local run keeps working.
- `POST /api/logout` deletes both cookies. The frontend sends the header from `artemis_csrf` (`web/frontend/src/auth/session.ts`) and only asks `GET /api/me` at start-up when that cookie exists.
- A JWT left in `localStorage` by an older version is removed on the first load.

## Google sign-in

See [Accounts](./accounts.md#google-sign-in) for what members see and how to set it up. The flow is OpenID Connect's authorization code flow with PKCE (`golang.org/x/oauth2` and `github.com/coreos/go-oidc`), with two short-lived cookies of its own, both sent to `/api/auth/google` only:

| Cookie | Holds | Lifetime | Flags |
| - | - | - | - |
| `artemis_google_state` | the state, nonce and PKCE verifier of a sign-in started here | 10 minutes, deleted by the callback | `HttpOnly`, `SameSite=Lax`, `Secure` over HTTPS |
| `artemis_google_result` | the verified Google account (id, email) and what it is for | 15 minutes, deleted when used | `HttpOnly`, `SameSite=Lax`, `Secure` over HTTPS |

- **Why `Lax`, and why the callback doesn't sign in.** Google's redirect back is a navigation from another site, which carries no `SameSite=Strict` cookie, so the state cookie has to be `Lax`. The callback then only verifies and keeps the result; the page `/auth/google` finishes with a same-site `POST /api/auth/google/complete`, where the session cookies are set `Strict` as for any sign-in, and which needs the CSRF header like every other POST.
- **Login CSRF:** the callback only accepts a `state` equal to the one in this browser's state cookie (compared in constant time), so a link to the callback with someone else's code does nothing. The ID token must carry this sign-in's nonce, and the code is only good with this sign-in's PKCE verifier.
- **The cookies are sealed:** JSON plus an HMAC-SHA256 keyed with the JWT secret and bound to the cookie's purpose and expiry, so they can be neither forged nor swapped for each other. They hold no secret worth stealing besides the PKCE verifier, which is useless without Google's one-time code.
- **ID token checks** (go-oidc): signature against Google's published keys, issuer, audience (our client id), expiry; then the nonce. Google's endpoints and keys are discovered at the first sign-in, every call to Google times out after 10 seconds, and a failure answers 502 / `?error=GOOGLE_SIGN_IN_FAILED`, never 401 (which would sign the member out).
- **Linking a Google account** needs the signed-in session of the account that started it: the result names that account (and its token version at the start), and `complete` refuses another session (404 `GOOGLE_SIGN_IN_EXPIRED`) or a version bumped meanwhile (401).
- **No merging by email:** see [Accounts](./accounts.md#google-sign-in).
- The client secret comes from `ARTEMIS_GOOGLE_CLIENT_SECRET` in production; never commit it.

## Revoking sign-in tokens

Every account has a **token version**, carried in each sign-in token as the claim `tv`. A request whose token version is not the account's current one answers 401 (and the frontend signs out). The version goes up when:

| Event | Effect |
| - | - |
| Changing the password (`PUT /api/me/password`) | Every other device is signed out; the response sets a fresh session, so this device stays signed in |
| 登出所有裝置 (`POST /api/me/logout-all`, Settings → 登入中的裝置) | The same, without changing the password |
| A manager disabling the account | Its tokens stay revoked when it is enabled again; the member signs in anew |

- Tokens issued before the claim existed count as version 0, so sessions survive the upgrade.
- AI access tokens (`/mcp`) are not affected: revoke them one by one on the AI 助理 page.
- The version is part of the account record and of backups (`data/users.json`, `tokenVersion`; backups from before it existed restore as 0). Restoring a backup puts the versions (and passwords) back to backup time.
- The token version covers refresh tokens too, so these events also end every session's ability to renew.
- Signing out (`POST /api/logout`) deletes the browser's cookies; the tokens themselves stay valid until they expire (access `backend.jwt.expiresIn`, refresh `backend.jwt.refreshExpiresIn`) unless the version goes up. Use 登出所有裝置 when a device may be compromised.

## Security headers

Every response (API, `/mcp` and the static frontend) carries:

| Header | Value |
| - | - |
| `Content-Security-Policy` | `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self' data:; img-src 'self' data: blob:; connect-src 'self'; media-src 'self' blob:; worker-src 'self' blob:; manifest-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'` |
| `X-Content-Type-Options` | `nosniff` |
| `X-Frame-Options` | `DENY` |
| `Referrer-Policy` | `strict-origin-when-cross-origin` |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` |
| `Cross-Origin-Opener-Policy` | `same-origin` |
| `Strict-Transport-Security` | `max-age=31536000`, **only when the request came over HTTPS** |

- **CSP**: scripts only from the site itself (the Vite build has no inline scripts). Inline styles are allowed because React `style` props and the outline canvas set them. The fonts are self-hosted (Inter, Noto Sans TC and Lato from `@fontsource`, imported in `web/frontend/src/main.tsx` and bundled by Vite), so no visitor's IP goes to Google and styles and fonts come from the site only. The Chinese font is split by `unicode-range`: a page downloads only the slices of the characters it shows. Covers and previews use `data:` / `blob:` images. API calls (and a same-origin WebSocket, if one is ever added) are covered by `connect-src 'self'`.
- **HSTS** goes out only over TLS or when a trusted proxy says `X-Forwarded-Proto: https`, so plain-http local runs are never pinned to HTTPS. No `includeSubDomains` / `preload`, which would bind every other site on the domain.
- **`pnpm dev`** serves the frontend from Vite, which does not send these headers; the API calls it proxies to the backend get them. Production (the backend serving the build) has them all.
- Adding an external origin (an image host, analytics, ...) means extending the CSP in `web/backend/internal/security.go`.
- **No CORS headers.** The frontend is served from the API's own origin, so the backend sends no `Access-Control-Allow-*` header at all and does not answer preflights (`OPTIONS` is a 404). A page on another site can't read any API answer, and can't send anything that needs a preflight, such as a request with the CSRF header. (The router is plain gin, `newRouter` in `web/backend/internal/backend.go`; the shared `free-ran-ue/util` router answered `Access-Control-Allow-Origin: *`.) `pnpm dev` proxies `/api`, so it stays same-origin too.

## Reverse proxy and HTTPS

Artemis speaks plain HTTP; put TLS on a reverse proxy in front. `docker/docker-compose.yaml` already runs Caddy for that, trusted by its fixed address (see [Deployment](./deployment.md#https)); the rest of this section is for running another proxy.

By default **no proxy is trusted**: the client IP used by the rate limits is the TCP peer, and `X-Forwarded-For` / `X-Real-IP` / `X-Forwarded-Proto` are ignored (otherwise any client could pick its own IP and dodge the limits). Behind a proxy every request would then come from the proxy's IP and share one per-IP limit, so list the proxy:

```yaml
backend:
  trustedProxies:
    - 127.0.0.1        # a proxy on the same host
    - 172.16.0.0/12    # a proxy container on a docker network
```

Entries are IPs or CIDRs. Requests whose TCP peer is in the list have their client IP taken from `X-Forwarded-For` (or `X-Real-IP`) and their scheme from `X-Forwarded-Proto` (HSTS). List only the proxies themselves, never a range clients can connect from.

The proxy must set those headers, e.g. nginx:

```nginx
location / {
    proxy_pass http://127.0.0.1:8888;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

Caddy (`reverse_proxy 127.0.0.1:8888`) sets them by itself.

## Frontend dependencies

The frontend's packages are installed by pnpm (see [development](./development.md#frontend-dependencies)), set up in `web/frontend/pnpm-workspace.yaml` to make a poisoned package harder to pull in:

- **Locked.** `make`, the Dockerfile and CI install with `--frozen-lockfile`: exactly the versions and checksums in `pnpm-lock.yaml`, failing instead of resolving anything new. pnpm itself is pinned with a checksum through `packageManager`.
- **No new releases for a day.** `minimumReleaseAge: 1440`: a version published less than 24 hours ago is not installed (most malicious releases are found and pulled within hours). It is set explicitly so it is strict: the install stops instead of quietly taking the new version.
- **No dependency scripts.** Install scripts (`postinstall`, ...) of dependencies do not run unless the package is listed under `allowBuilds`; none is.
- **No exotic sub-dependencies.** `blockExoticSubdeps: true`: a dependency cannot pull in a git or tarball URL dependency of its own.
- **Strict layout.** Code can only import what `package.json` declares.
- **Small docker context.** `.dockerignore` keeps local `node_modules`, builds, databases, `docker/.env` and backups out of the image build.

## Not covered

The open items are tracked in [TODO](./todo.md#security).

- Rate limits are in memory and per process; a restart clears them.
- There is no account lockout notification, two-factor sign-in or password reset by e-mail.
