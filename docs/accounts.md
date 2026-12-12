# Accounts and roles

Anyone can register; every account starts as a **reader**.

| Role | How you get it | What it unlocks |
| - | - | - |
| Reader (讀者) | Registering | Reader area: explore, bookshelf |
| Author (作者) | Turn it on yourself in Settings (and off again) | Author area: my works, [author profile](./author.md) |
| Reviewer (審核員) | Granted by a platform manager | Platform admin area: review |
| Platform manager (平台管理員) | Granted by a platform manager; the first one is `backend.username` / `backend.password` in `config.yaml` | Review + user management (admin roles, disabling accounts) + [backup and restore](./backup.md) |

A platform manager can do everything a reviewer can.

## How permissions are enforced

- The sign-in token (JWT) carries only the user id. On every request the server loads the account from the database and checks permissions against it, never against the token. Role changes and disabled accounts therefore take effect on the next request, without signing in again.
- A disabled or deleted account's token is rejected with 401, which signs the user out.
- Admin APIs are guarded on the server: review needs reviewer or manager, user management needs manager (403 otherwise). The frontend only hides what a user cannot use.
- There is always at least one enabled platform manager, and managers cannot change their own role or disable themselves.
- Passwords are stored as bcrypt hashes and never returned by the API. Usernames are unique regardless of case.

Re-enabling a disabled account makes its unexpired tokens valid again: disabling blocks the account, it does not revoke individual tokens.

## API

The endpoints and error codes are defined in [`web/openapi.yaml`](../web/openapi.yaml):

| Area | Endpoints |
| - | - |
| Public | `POST /api/register`, `POST /api/login`, `POST /api/logout` |
| Signed in | `GET`/`PATCH /api/me`, `PUT /api/me/password`, `POST`/`DELETE /api/me/author` |
| Reviewer or manager | `GET /api/admin/review/queue` |
| Manager | `GET /api/admin/users`, `PUT /api/admin/users/{userId}/role`, `PUT /api/admin/users/{userId}/status`, `GET /api/admin/backup`, `POST /api/admin/backup/restore` |

Errors answer `{ "code": "...", "message": "..." }`; the frontend translates `code`.
