# Author area

Every member is a reader; turning on the author area (Settings) unlocks the author pages in the sidebar's **作者區**:

| Page | Path | What it is |
| - | - | - |
| 我的作品 My works | `/works` | The author's novels (coming soon) |
| 作者資訊 Author profile | `/author/profile` | Pen name and the public information readers see |

## Author profile

| Field | Rules |
| - | - |
| 筆名 Pen name | Required, 1–30 characters, unique across the platform (ignoring case) |
| 作者簡介 Bio | Optional, at most 1000 characters, line breaks kept |
| 擅長類型 Genres | At most 5 of: fantasy 奇幻, scifi 科幻, wuxia 武俠, xianxia 仙俠, romance 言情, mystery 懸疑, horror 恐怖, history 歷史, urban 都市, campus 校園, lightnovel 輕小說, other 其他 |
| 作者公告 Announcement | Optional, at most 200 characters |
| 公開聯絡信箱 Contact email | Optional; shown publicly |
| 外部連結 Links | At most 5; each a label (1–30 characters) and an `http(s)://` URL |

Lengths count characters, so 30 Chinese characters fit a pen name. Values are stored trimmed.

- The profile page shows a live preview of the public author page while editing.
- Turning the author area off hides the public page but keeps the profile; turning it back on restores it.
- Profiles are included in [backups](./backup.md).

## Public author page

`/authors/:userId` shows an author's profile and when they joined, to any signed-in member. It is only shown while the account is enabled, the author area is on and a profile exists; otherwise it is "not found".

## API

| Endpoint | Who | Description |
| - | - | - |
| `GET /api/me/author/profile` | Authors | Own profile; `AUTHOR_PROFILE_NOT_FOUND` until set up |
| `PUT /api/me/author/profile` | Authors | Create or replace it; `INVALID_AUTHOR_PROFILE` names the bad `field`, `PEN_NAME_TAKEN` on a duplicate |
| `GET /api/authors/{userId}` | Signed in | Public profile; `AUTHOR_NOT_FOUND` when not shown |

Non-authors get `NOT_AUTHOR` (403) on the author endpoints. See [`web/openapi.yaml`](../web/openapi.yaml).
