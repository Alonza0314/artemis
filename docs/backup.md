# Backup and restore

Platform managers can download all data as a zip and restore it from the **平台管理 → 備份與還原** page (`/admin/backup`). Reviewers cannot: a backup contains every account's password hash.

## Backup format

A backup is a logical, database-independent export, so a backup taken from one database (`db.type`) can be restored into another.

```
artemis-backup-YYYYMMDD-HHMMSS.zip
├── manifest.json            {"format": "artemis-backup", "version": 1, "createdAt": "...",
│                             "counts": {"users": N, "authorProfiles": M, "novels": ..., "notes": ..., "characters": ..., "outlines": ...,
│                                        "aiTokens": ..., "revisions": ..., "aiPending": ..., "covers": ..., "volumes": ..., "chapters": ..., "submissions": ...,
│                                        "readingProgress": ..., "activity": ..., "levelCredits": ...,
│                                        "shelfGroups": ..., "shelfEntries": ...}}
└── data/
    ├── users.json           every account as stored, including password hashes, roles and token versions (missing: 0)
    ├── author_profiles.json every author profile (pen name, bio, genres, ...)
    ├── novels.json          every novel's info
    ├── notes.json           every note (隨筆) of every novel
    ├── characters.json      every character of every novel
    ├── outlines.json        every outline graph (nodes, lines, version)
    ├── ai_tokens.json       every AI access token (hashed secret, scope, expiry)
    ├── revisions.json       every novel's change history
    ├── ai_pending.json      the AI marks (items the AI changed that the author has not seen)
    ├── volumes.json         every volume (卷) of every manuscript
    ├── chapters.json        every chapter (章), content included, with its review status, latest review and published copy
    ├── submissions.json     every review submission (送審) with its chapters and decisions
    ├── reading.json         every member's reading progress of each novel (see stats.md)
    ├── activity.json        every member's daily activity: words written and read (see stats.md)
    ├── levels.json          every level credit: one source of 月光 points of a member (see levels.md); totals are recomputed
    ├── shelf.json           every bookshelf: {"groups": [...], "entries": [...]} (see shelf.md)
    └── covers.json          cover metadata (content type, time)
covers/
    └── <novelId>            each cover image as uploaded
```

New data types (novels, chapters, ...) become new files under `data/` and new `counts` fields; an incompatible change bumps `version`. Backups taken before a data type existed still restore: a missing file means no records of that type (e.g. a backup without `author_profiles.json` restores with no author profiles).

The [maintenance lock](./maintenance.md) is not in a backup: it is operational state, not platform data, so restoring a backup never locks or unlocks the platform (and a restore is refused while the platform is locked).

**Store backups somewhere safe.** Anyone holding one has every account's password hash.

## Restore

Uploading a backup replaces **all** current data:

- Accounts that are not in the backup are removed, and their sessions end on their next request (possibly including the manager doing the restore).
- Restored accounts sign in with the passwords they had when the backup was taken.
- Levels come back as they were. A backup made before levels existed has no `levels.json`; right after the restore the level credits are built from the restored data, like on [startup](./levels.md#backfill).

The whole backup is validated before anything changes, and the replacement happens in one transaction: if anything is wrong, the current data stays untouched. A restore is rejected when:

| Problem | Error |
| - | - |
| No file uploaded | `INVALID_REQUEST` |
| Upload over 512 MiB | `BACKUP_TOO_LARGE` |
| Not a zip, too many entries, oversized or unsafe paths (zip-bomb / path-traversal protection) | `INVALID_BACKUP` |
| `manifest.json` missing, wrong `format`, unsupported `version`, or counts that don't match the data | `INVALID_BACKUP` |
| An account with a missing field or an invalid role, duplicate ids, or usernames that differ only in case | `INVALID_BACKUP` |
| An author profile that breaks the profile rules, belongs to no account in the backup, or repeats a pen name (ignoring case) | `INVALID_BACKUP` |
| A novel, note, character or outline that breaks its rules, or points at a missing account, novel or character | `INVALID_BACKUP` |
| An AI token of a missing account, or a revision or AI mark of a missing novel | `INVALID_BACKUP` |
| A volume or chapter that breaks its rules or points at a missing novel or volume, or a cover that is not a valid image | `INVALID_BACKUP` |
| A chapter with an unknown status, a published chapter without its publish time, a submission of a missing novel or with invalid items, or pending chapters and open submissions that don't match (every pending chapter must be in exactly one open submission) | `INVALID_BACKUP` |
| Reading progress of a missing account or novel, or repeated for one account and novel; daily activity of a missing account, with an invalid date (`YYYY-MM-DD`), a negative count, or repeated for one account and day | `INVALID_BACKUP` |
| A level credit of a missing account, with an unknown track or key, negative points, no time, or repeated for one account, track and key | `INVALID_BACKUP` |
| A shelf group of a missing account, without an id, with an invalid name (1 to 30 characters), a name repeated for one account (ignoring case), a negative position or no time; a shelf entry of a missing account or novel, in a group that is not the same account's, repeated for one account and novel, or without a time; more than 50 groups or 2000 entries for one account; `shelf.json` without both arrays or counts that don't match `shelfGroups` / `shelfEntries` | `INVALID_BACKUP` |
| No enabled platform manager in the backup (it would lock everyone out) | `INVALID_BACKUP` |

Download a fresh backup before restoring; the confirmation dialog offers it.

## API

| Endpoint | Description |
| - | - |
| `GET /api/admin/backup` | Download the zip (manager) |
| `POST /api/admin/backup/restore` | Upload a zip as multipart field `file` (manager) |

See [`web/openapi.yaml`](../web/openapi.yaml) for the details.
