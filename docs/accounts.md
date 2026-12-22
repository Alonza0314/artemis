# Accounts and roles

Anyone can register; every account starts as a **reader**.

| Role | How you get it | What it unlocks |
| - | - | - |
| Reader (讀者) | Registering | Reader area: [explore and read](./novel.md#explore-and-reading) the published novels, bookshelf |
| Author (作者) | Turn it on yourself in Settings (and off again) | Author area: my works, [author profile](./author.md) |
| Reviewer (審核員) | Granted by a platform manager | Platform admin area: [review](./novel.md#review-and-publishing) the chapters authors submit (approve, or reject with feedback), except on their own novels (managers can review those too) |
| Platform manager (平台管理員) | Granted by a platform manager; the first one is `backend.username` / `backend.password` in `config.yaml` | Review + user management (admin roles, disabling accounts) + [backup and restore](./backup.md) + the [maintenance lock for version updates](./maintenance.md) |

A platform manager can do everything a reviewer can, and may also review their own novels. Reviewers never see 平台統計, user management, backup and restore or 版本更新: the sidebar hides them, the pages redirect, and the APIs answer 403.

## How permissions are enforced

- The sign-in token (JWT) carries only the user id. On every request the server loads the account from the database and checks permissions against it, never against the token. Role changes and disabled accounts therefore take effect on the next request, without signing in again.
- A disabled or deleted account's token is rejected with 401, which signs the user out.
- Admin APIs are guarded on the server: review needs reviewer or manager, user management, backup and the maintenance lock need manager (403 otherwise).
- While a manager has locked the platform for a version update, almost every API answers 503 `MAINTENANCE` for everyone (see [Maintenance lock](./maintenance.md)); a 503 never signs anyone out. The frontend only hides what a user cannot use.
- There is always at least one enabled platform manager, and managers cannot change their own role or disable themselves.
- Passwords are stored as bcrypt hashes and never returned by the API. A new password needs at least 8 characters and at most 72 bytes (`WEAK_PASSWORD` / `PASSWORD_TOO_LONG`); older, shorter passwords still sign in. Usernames are unique regardless of case. A username is never shown to other members: they see the pen name or the display name, and a display name equal to the username not at all (see [public names](./rankings.md#public-names)).
- Sign-in, registration and password change are rate limited (429 `TOO_MANY_REQUESTS` with `Retry-After`), see [Security](./security.md#rate-limits).

## Google sign-in

When it is [configured](#setting-it-up), the sign-in and sign-up pages offer 使用 Google 登入 next to the password form. Accounts and their passwords stay as they are: an account signs in with its password, with a linked Google account, or both.

| Situation | What happens |
| - | - |
| A Google account linked to an account | Signs straight in to that account |
| A Google account linked to no account | Nothing is created yet. The page 要建立新帳號嗎？ shows the Google email and tells members who already have an account to sign in with their password and link Google in Settings instead, so they don't end up with two accounts. Creating the account needs a username the member picks (and optionally a display name); 我已經有帳號 drops the sign-up and goes back to sign-in |
| A member links Google (Settings → 登入方式 → 連結 Google) | After Google, the Google account is linked to the signed-in account; next time either way signs in |
| A member with a password and no linked Google account | A card 也用 Google 登入 in the bottom right corner offers 連結 Google (the same as in Settings), so they link it instead of signing up a second account through Google. 稍後再說 hides it for a week, 不再提示 for good (remembered on that device, per account); it is never shown on the settings page, while a maintenance notice is up, or when Google sign-in is off |
| Unlinking (Settings → 登入方式 → 解除連結) | Removed; refused (409 `LAST_SIGN_IN_METHOD`) while the account has no password, since it could not sign in any more |

- **Linked by Google's account id, never by email.** The link is the ID token's `sub`, which never changes hands; an email address can. So a Google account is never merged into an existing account because the emails match: an existing member links it from Settings, while signed in. One Google account links to one Artemis account at most (409 `GOOGLE_LINKED_ELSEWHERE`), and an account links one Google account (409 `GOOGLE_ALREADY_LINKED`).
- **Accounts made through Google have no password** (`hasPassword: false`). Settings shows 設定密碼 instead of 變更密碼, without a current password; afterwards the username and password sign in too. A password sign-in of an account without one answers `INVALID_CREDENTIALS`.
- Only the Google account id and its email are kept (scopes `openid email`), the email for the member's own Settings page only; it is never shown to others. Usernames stay private as before.
- A disabled account cannot sign in with Google either (403 `ACCOUNT_DISABLED`). While the platform is locked for maintenance, Google sign-in works like the password sign-in (so a manager can sign in), but signing up and linking answer 503 `MAINTENANCE`.
- The links are part of the account record (`identities`), so they are in backups and come back with a restore.

How it works (OpenID Connect, authorization code flow with PKCE), see also [Security](./security.md#google-sign-in):

1. `POST /api/auth/google/start` (to link: `POST /api/me/sign-in-methods/google`) answers Google's sign-in URL and sets the state cookie (state, nonce, PKCE verifier; signed, 10 minutes).
2. Google sends the browser to `GET /api/auth/google/callback`, which checks the state, trades the code for an ID token, verifies it (signature, issuer, audience, expiry, nonce), keeps the verified Google account in the result cookie (signed, 15 minutes) and redirects to the page `/auth/google`, with `?error=<code>` when something failed (`GOOGLE_SIGN_IN_EXPIRED`, `GOOGLE_SIGN_IN_CANCELLED`, `GOOGLE_SIGN_IN_FAILED`, `GOOGLE_SIGN_IN_DISABLED`).
3. The page calls `POST /api/auth/google/complete`: it signs in, links, or answers `signup`; the page then asks before `POST /api/auth/google/signup` creates the account.

### Setting it up

1. In the [Google Cloud console](https://console.cloud.google.com/apis/credentials): configure the OAuth consent screen (scopes `openid` and `email` only), then create an **OAuth client ID** of type **Web application** with the authorized redirect URI `https://<your domain>/api/auth/google/callback`. For local runs add `http://localhost:8888/api/auth/google/callback` too.
2. Give the server the client:
    - Docker: `ARTEMIS_GOOGLE_CLIENT_ID` and `ARTEMIS_GOOGLE_CLIENT_SECRET` in `docker/.env`; `docker/docker-compose.yaml` sets the redirect URL from `ARTEMIS_DOMAIN`.
    - Otherwise `backend.google.clientId`, `clientSecret` and `redirectUrl` in the config (or the same `ARTEMIS_GOOGLE_*` variables, which win; keep the secret out of git).
3. Restart. While `clientId` is empty Google sign-in is off and the button is hidden. With a client id, the server refuses to start without a secret or with a redirect URL that is not `<origin>/api/auth/google/callback`. Google itself is only contacted at the first sign-in, so an outage there never keeps the server from starting.

## Signing out other devices

Each token carries the account's token version. Changing the password, 登出所有裝置 (Settings → 登入中的裝置) and a manager disabling the account bump it, so every token issued before answers 401 and those devices are signed out. Changing the password and 登出所有裝置 set a fresh session, so the device that did it stays signed in. Re-enabling a disabled account does not bring its old sessions back: the member signs in again. Details in [Security](./security.md#revoking-sign-in-tokens).

## API

The endpoints and error codes are defined in [`web/openapi.yaml`](../web/openapi.yaml):

| Area | Endpoints |
| - | - |
| Public | `POST /api/register`, `POST /api/login`, `POST /api/logout`, `GET /api/maintenance`, `GET /api/auth/providers`, `POST /api/auth/google/start`, `GET /api/auth/google/callback`, `POST /api/auth/google/complete`, `POST`/`DELETE /api/auth/google/signup` |
| Signed in | `GET`/`PATCH /api/me`, `PUT /api/me/password` (sets a fresh session; sets the first password of a Google-only account), `POST /api/me/logout-all`, `POST`/`DELETE /api/me/author`, `GET /api/me/sign-in-methods`, `POST`/`DELETE /api/me/sign-in-methods/google` |
| Reviewer or manager | `GET /api/admin/review/queue`, `GET /api/admin/review/submissions/{submissionId}` (+ `/cover`), `POST /api/admin/review/submissions/{submissionId}/decisions` |
| Manager | `GET /api/admin/users`, `PUT /api/admin/users/{userId}/role`, `PUT /api/admin/users/{userId}/status`, `GET /api/admin/backup`, `POST /api/admin/backup/restore`, `PUT`/`DELETE /api/admin/maintenance`, `POST /api/admin/maintenance/lock`, `GET /api/version`, `GET /api/admin/analytics`, `GET /api/admin/analytics/live` |

Errors answer `{ "code": "...", "message": "..." }`; the frontend translates `code`.
