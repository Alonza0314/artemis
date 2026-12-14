# Accounts and roles

Anyone can register; every account starts as a **reader**.

| Role | How you get it | What it unlocks |
| - | - | - |
| Reader (讀者) | Registering | Reader area: [explore and read](./novel.md#explore-and-reading) the published novels, bookshelf |
| Author (作者) | Turn it on yourself in Settings (and off again) | Author area: my works, [author profile](./author.md) |
| Reviewer (審核員) | Granted by a platform manager | Platform admin area: [review](./novel.md#review-and-publishing) the chapters authors submit (approve, or reject with feedback), except on their own novels (managers can review those too) |
| Platform manager (平台管理員) | Granted by a platform manager; the first one is `backend.username` / `backend.password` in `config.yaml` | Review + user management (admin roles, disabling accounts) + [backup and restore](./backup.md) + the [maintenance lock for version updates](./maintenance.md) |

A platform manager can do everything a reviewer can, and may also review their own novels. Reviewers never see user management, backup and restore or 版本更新: the sidebar hides them, the pages redirect, and the APIs answer 403.

## How permissions are enforced

- The sign-in token (JWT) carries only the user id. On every request the server loads the account from the database and checks permissions against it, never against the token. Role changes and disabled accounts therefore take effect on the next request, without signing in again.
- A disabled or deleted account's token is rejected with 401, which signs the user out.
- Admin APIs are guarded on the server: review needs reviewer or manager, user management, backup and the maintenance lock need manager (403 otherwise).
- While a manager has locked the platform for a version update, almost every API answers 503 `MAINTENANCE` for everyone (see [Maintenance lock](./maintenance.md)); a 503 never signs anyone out. The frontend only hides what a user cannot use.
- There is always at least one enabled platform manager, and managers cannot change their own role or disable themselves.
- Passwords are stored as bcrypt hashes and never returned by the API. Usernames are unique regardless of case.

Re-enabling a disabled account makes its unexpired tokens valid again: disabling blocks the account, it does not revoke individual tokens.

## API

The endpoints and error codes are defined in [`web/openapi.yaml`](../web/openapi.yaml):

| Area | Endpoints |
| - | - |
| Public | `POST /api/register`, `POST /api/login`, `POST /api/logout`, `GET /api/maintenance` |
| Signed in | `GET`/`PATCH /api/me`, `PUT /api/me/password`, `POST`/`DELETE /api/me/author` |
| Reviewer or manager | `GET /api/admin/review/queue`, `GET /api/admin/review/submissions/{submissionId}` (+ `/cover`), `POST /api/admin/review/submissions/{submissionId}/decisions` |
| Manager | `GET /api/admin/users`, `PUT /api/admin/users/{userId}/role`, `PUT /api/admin/users/{userId}/status`, `GET /api/admin/backup`, `POST /api/admin/backup/restore`, `PUT`/`DELETE /api/admin/maintenance`, `POST /api/admin/maintenance/lock`, `GET /api/version` |

Errors answer `{ "code": "...", "message": "..." }`; the frontend translates `code`.
