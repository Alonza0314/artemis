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
│                                        "shelfGroups": ..., "shelfEntries": ..., "comments": ..., "ratings": ...,
│                                        "analyticsDays": ..., "analyticsMemberDays": ...}}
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
    ├── reading.json         every member's reading progress of each novel, with where they left off (see stats.md)
    ├── activity.json        every member's daily activity: words written and read (see stats.md)
    ├── levels.json          every level credit: one source of 月光 points of a member (see levels.md); totals are recomputed
    ├── shelf.json           every bookshelf: {"groups": [...], "entries": [...]} (see shelf.md)
    ├── comments.json        every comment on a novel or a chapter, replies included (see comments.md)
    ├── ratings.json         every star rating, one per member and novel (see ratings.md)
    ├── analytics_days.json  the platform analytics of every day (see analytics.md)
    ├── analytics_members.json which days each member visited / read / wrote, for active member counts and retention
    └── covers.json          cover metadata (content type, time)
covers/
    └── <novelId>            each cover image as uploaded
```

New data types (novels, chapters, ...) become new files under `data/` and new `counts` fields; an incompatible change bumps `version`. Backups taken before a data type existed still restore: a missing file means no records of that type (e.g. a backup without `author_profiles.json` restores with no author profiles).

The minute and hour points of the [platform analytics](./analytics.md#storage) are not in a backup either (operational, like the lock below); the daily totals are. A backup includes everything counted so far today.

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
| Upload over `backend.backup.maxUploadSize` (default 4 GiB; see [Limits](#limits)) | `BACKUP_TOO_LARGE` |
| Not a zip, too many entries, oversized or unsafe paths (zip-bomb / path-traversal protection, see [Limits](#limits)) | `INVALID_BACKUP` |
| `manifest.json` missing, wrong `format`, unsupported `version`, or counts that don't match the data | `INVALID_BACKUP` |
| An account with a missing field or an invalid role, duplicate ids, or usernames that differ only in case | `INVALID_BACKUP` |
| An author profile that breaks the profile rules, belongs to no account in the backup, or repeats a pen name (ignoring case) | `INVALID_BACKUP` |
| A novel, note, character or outline that breaks its rules, or points at a missing account, novel or character | `INVALID_BACKUP` |
| An AI token of a missing account, or a revision or AI mark of a missing novel | `INVALID_BACKUP` |
| A volume or chapter that breaks its rules or points at a missing novel or volume, or a cover that is not a valid image | `INVALID_BACKUP` |
| A chapter with an unknown status, a published chapter without its publish time, a submission of a missing novel or with invalid items, or pending chapters and open submissions that don't match (every pending chapter must be in exactly one open submission) | `INVALID_BACKUP` |
| Reading progress of a missing account or novel, repeated for one account and novel, with read chapters but no `firstReadAt` / `lastReadAt`, or a reading position outside 0..1 or without its time; daily activity of a missing account, with an invalid date (`YYYY-MM-DD`), a negative count, or repeated for one account and day | `INVALID_BACKUP` |
| A level credit of a missing account, with an unknown track or key, negative points, no time, or repeated for one account, track and key | `INVALID_BACKUP` |
| A shelf group of a missing account, without an id, with an invalid name (1 to 30 characters), a name repeated for one account (ignoring case), a negative position or no time; a shelf entry of a missing account or novel, in a group that is not the same account's, repeated for one account and novel, or without a time; more than 50 groups or 2000 entries for one account; `shelf.json` without both arrays or counts that don't match `shelfGroups` / `shelfEntries` | `INVALID_BACKUP` |
| A comment without an id or with one repeated, of a missing account or novel, on a chapter that is not its novel's, with invalid content (1 to 1000 characters, no control characters but line breaks and tabs), without times or edited before it was written, or answering a comment that is missing, of another thread or a reply itself; counts that don't match `comments` | `INVALID_BACKUP` |
| A rating of a missing account or novel, with stars outside 1 to 5, without times or updated before it was created, or a second one for the same account and novel; counts that don't match `ratings` | `INVALID_BACKUP` |
| No enabled platform manager in the backup (it would lock everyone out) | `INVALID_BACKUP` |

Download a fresh backup before restoring; the confirmation dialog offers it.

## Limits

| Setting / limit | Default | What |
| - | - | - |
| `backend.backup.maxUploadSize` | `4GiB` | Largest upload `POST /api/admin/backup/restore` accepts (413 `BACKUP_TOO_LARGE`). The [command line restore](#command-line-backup-and-restore) has no upload limit. |
| `backend.backup.maxUncompressedSize` | `16GiB` | Zip-bomb limit: everything a restore reads from the zip, uncompressed, all entries together (HTTP and command line alike). Never lower than `maxUploadSize`: covers are stored uncompressed, so a valid backup is at least as large uncompressed as its zip. One file (e.g. a large `revisions.json`) may use all of it. |
| Entries | 200 000 | The data files plus one cover per novel |
| Cover image | 2 MiB | Each `covers/<novelId>`, checked like an upload (JPEG, PNG or WebP) |

Sizes in the config are bytes or a number with `B`, `KiB`, `MiB`, `GiB` or `TiB` (e.g. `512MiB`); a missing or zero value takes the default. Raise `maxUncompressedSize` if a valid backup is refused as "too large when uncompressed"; the JSON files are loaded into memory to be checked, so it also bounds the memory a restore can use.

Memory: neither direction holds the cover images all at once. A download is written to a temporary file in the system temp directory (`$TMPDIR`, `/tmp` in the container: it needs room for one backup), read from one consistent database snapshot one cover at a time, then sent with its `Content-Length` and deleted. A restore upload is spooled to a temporary file by the multipart parser (only the first 8 MiB of an upload stay in memory); its covers are checked one at a time and written in small batches (about 8 MiB each) into a staging area that the restore transaction moves into place, so the data still changes all at once. The JSON records are loaded in full (they are needed for the checks).

## Command line backup and restore

The `artemis` binary backs up and restores the database of its config directly, without the HTTP server: for a backup larger than `maxUploadSize`, or to script backups. **Stop the server first**: the database can be open in one process only, so both commands answer `the database is in use: stop the server first` (exit code 1) while it runs. The download on the 備份與還原 page works while the server runs; use it (or `curl` with a manager's token) for backups without downtime.

```bash
./artemis -c config.yaml backup <out.zip | dir>    # dir: writes artemis-backup-<time>.zip into it
./artemis -c config.yaml restore <backup.zip>
```

- `backup` writes the same zip as the download, from one consistent snapshot. The file has mode 0600 (it holds every password hash) and only appears once complete (an existing file is replaced).
- `restore` does exactly what the HTTP restore does: the same checks, all or nothing in one transaction, level credits backfilled, the [maintenance lock](./maintenance.md) left as it is. Only the upload limit does not apply.
- Both print the record counts and exit non-zero on any error (nothing changes on a failed restore). The JWT secret is not needed.

With Docker Compose (in the folder of `docker-compose.yaml`, see [Deployment](./deployment.md#backups-from-the-command-line)): `docker compose run` starts a one-off container of the same image on the same database volume.

```bash
mkdir -p backups
docker compose stop artemis
docker compose run --rm -v "$PWD/backups:/backups" artemis ./artemis -c config.yaml backup /backups/
docker compose start artemis
```

```bash
docker compose stop artemis
docker compose run --rm -v "$PWD/backups:/backups" artemis ./artemis -c config.yaml restore /backups/artemis-backup-20260101-000000.zip
docker compose start artemis
```

Compose reads `ARTEMIS_JWT_SECRET` for every command, `run` included, so keep it in `docker/.env` (see [Deployment](./deployment.md#docker-compose)). The container runs as root: files it writes into `backups/` belong to root with mode 0600 (`sudo` to copy them), and a backup to restore only needs to be readable by root.

## API

| Endpoint | Description |
| - | - |
| `GET /api/admin/backup` | Download the zip (manager) |
| `POST /api/admin/backup/restore` | Upload a zip as multipart field `file` (manager), at most `backend.backup.maxUploadSize` |

See [`web/openapi.yaml`](../web/openapi.yaml) for the details.
