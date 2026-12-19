# Bookshelf (我的書架)

Every member has a bookshelf at `/shelf` (讀者區 → 我的書架). A novel can go on the shelf **before reading it** (the 加入書架 button on the novel page) or **while reading** (the bookmark button in the chapter page's top bar). The shelf shows the reading progress of each novel, how many published chapters are still unread and where to continue. Novels can be sorted into groups (分組).

The shelf is the member's own: nobody else sees it (authors only see counts, below). It is not novel data: no revisions, no MCP tools and no level points.

## Rules

- **Only listed novels** (the ones in 探索, author enabled) can be added; anything else is `404 NOVEL_NOT_FOUND`, like the public novel API. One's own novels can be added too.
- **Folder model:** a novel is in exactly one group, or ungrouped (未分組). Moving it changes its group; adding it again changes nothing.
- **Groups:** a name is 1 to 30 characters after trimming (no control characters), unique per member ignoring case. At most **50 groups** and **2000 novels** per member (`409 SHELF_LIMIT`). Groups have an order the member sets by dragging (pointer or keyboard) or with 上移 / 下移 in the group's ⋯ menu.
- **Deleting a group** keeps its novels on the shelf, ungrouped.
- **Deleting a novel** takes it off every shelf. A novel whose author's account is disabled stays on the shelf as 暫時無法閱讀 (`available: false`, only the title); it can be moved or removed, but not added again.
- **Progress** comes from the [reading statistics](./stats.md): read chapters that are published now, `unreadCount` = published chapters not read yet, the last chapter read, and the next chapter to read (the first unread one after the last read, or the first chapter when nothing was read yet; none when everything is read). The 繼續閱讀 button opens `resumeChapterId` at `resumeProgress`, where the member left off, like the novel page (see [Continue reading](./stats.md#continue-reading)); without one it is 開始閱讀 (the next chapter) or 回到上次閱讀 (the last chapter read). Reading one's own novel is not recorded, so one's own novels show no progress.
- **Order:** most recently active first, by `lastActivityAt` = the latest of last read, last published and added. The page can also sort by recently added or by title; the choice and the grid / list view are remembered in the browser (`localStorage`).

## Counts for authors

- `shelfCount` on every public novel (explore cards and the novel page, 「N 人收藏」): distinct members with it on their shelf, its author included.
- In the author's [home statistics](./stats.md): `shelvedBy`, distinct **other** members with any of the author's novels on their shelf (shown under 讀者人數), and `shelfCount` per novel in 最多人讀 (other members only).

## API

All under login (any member).

| Endpoint | Description |
| - | - |
| `GET /api/me/shelf` | `{groups, entries}`: groups in order; entries (`ShelfItem`: the entry, the novel's public info and the member's progress) most recently active first |
| `PUT /api/me/shelf/novels/{novelId}` | Body `{groupId?}` (missing or empty = ungrouped). Adds the novel (201) or moves it (200); answers the `ShelfItem`. Unknown group: `400 INVALID_SHELF` field `groupId`; full shelf: `409 SHELF_LIMIT`; not listed: `404 NOVEL_NOT_FOUND` |
| `DELETE /api/me/shelf/novels/{novelId}` | 204, or `404 SHELF_ENTRY_NOT_FOUND` |
| `POST /api/me/shelf/groups` | Body `{name}`; 201 with the group (added at the end). `400 INVALID_SHELF` field `name`, `409 SHELF_GROUP_EXISTS`, `409 SHELF_LIMIT` |
| `PUT /api/me/shelf/groups/{groupId}` | Body `{name}`: rename. Same errors, plus `404 SHELF_GROUP_NOT_FOUND` |
| `DELETE /api/me/shelf/groups/{groupId}` | 204; its novels become ungrouped. `404 SHELF_GROUP_NOT_FOUND` |
| `PUT /api/me/shelf/groups/order` | Body `{groupIds}`: every group once, in the new order; answers the groups. `409 SHELF_ORDER_MISMATCH` otherwise (nothing changes) |
| `GET /api/novels/{novelId}` | Also answers `inShelf` and `shelfGroupId` for the signed-in member, `shelfCount`, and `resume` (where 繼續閱讀 opens) |

Another member's groups and entries are invisible: renaming or deleting them is `404`, and using them as a target is `400 INVALID_SHELF`. See [`web/openapi.yaml`](../web/openapi.yaml) for the schemas.

## Storage

Two `DbIf` data types (`internal/context/db.go`, bbolt in `dbBboltShelf.go`):

- `ShelfGroupRecord {id, userId, name, position, createdAt, updatedAt}`: `ListShelfGroups`, `CreateShelfGroup` (appends; name uniqueness and the group limit in the same transaction), `RenameShelfGroup`, `DeleteShelfGroup` (ungroups its entries and renumbers the rest), `ReorderShelfGroups`.
- `ShelfEntryRecord {userId, novelId, groupId, addedAt, updatedAt}`, one per member and novel: `PutShelfEntry` (add or move; the group must be the member's; the entry limit), `GetShelfEntry`, `DeleteShelfEntry`, `ListShelfEntries`, `ListNovelShelvers`, `CountNovelShelves`. `DeleteNovel` removes a novel's entries.

The rules above are contract cases in `internal/context/db_shelf_test.go`; the processor (`processor/shelf.go`) checks that a novel is listed, validates names and builds the shelf view. Both types are in `Snapshot` and in [backups](./backup.md) as `data/shelf.json` (`{"groups": [...], "entries": [...]}`, counts `shelfGroups` and `shelfEntries`).
