# Comments (評論)

Every listed novel has a comment section of its own (作品評論, at the bottom of the novel page `/read/:novelId`), and every published chapter one more (本章評論, under the chapter on the reader page). Any signed-in member can comment, the novel's author included.

Comments are the readers' own, not novel data: no revisions, no MCP tools (the AI assistant never reads or writes them) and no level points.

## Threads

- A thread is one novel (its own comments) or one published chapter of it. Only listed novels and published chapters have one: an unlisted novel, an unpublished chapter or a novel whose author is disabled answers `404 NOVEL_NOT_FOUND` / `CHAPTER_NOT_FOUND`, as the pages themselves do. The comments stay stored and come back when the novel does.
- Top-level comments come **newest first**, 20 per page (`pageSize` up to 50); each carries its replies, **oldest first**.
- **Replies go one level deep:** a reply answers a top-level comment of the same thread (`parentId`). Replying to a reply, or across threads, is `400 INVALID_COMMENT` field `parentId`; the page's 回覆 button on a reply is not offered, the member replies to the top-level comment.
- A comment is 1 to 1000 characters after trimming, line breaks kept (`\r\n` stored as `\n`), no other control characters than line breaks and tabs (`400 INVALID_COMMENT` field `content`).
- `total` counts the top-level comments (for paging), `commentCount` every comment of the thread.

## Names

A comment shows its writer's public name, never a username (see [public names](./rankings.md#public-names)):

- the novel's author: their pen name, with an 作者 badge (`isNovelAuthor`);
- anyone else: their display name, or 未具名書友 when they have none (a display name equal to the username counts as none), even if they have a pen name of their own.

No user ids are in the answers either.

## Who may do what

| Action | Who | Otherwise |
| - | - | - |
| Read, write, reply | any signed-in member | `401` signed out |
| Edit (`editedAt` is set, the page shows 已編輯) | the writer only | `403 FORBIDDEN` |
| Delete | the writer, the novel's author, reviewers and managers (`canDelete` says so) | `403 FORBIDDEN` |

- Deleting a top-level comment deletes its replies with it (the page says so before).
- A **disabled** member's comments are hidden, a hidden top-level comment with its replies, and cannot be answered or edited (`404 COMMENT_NOT_FOUND`); they come back when the account is enabled again.
- Deleting a chapter deletes its thread; deleting a novel deletes all of its threads.
- While the platform is locked for maintenance, comments answer `503 MAINTENANCE` like everything else.

## Rate limit

Each member may post `backend.rateLimit.commentsPerUser` new comments and replies per `commentWindow` (default **10 a minute**); over it: `429 TOO_MANY_REQUESTS` with `Retry-After` (never a sign-out). Refused comments (invalid content, unknown thread) do not count. See [Security](./security.md#rate-limits).

## Storage and backups

One record per comment (`CommentRecord`: novel, chapter or none, parent or none, writer, content, created / updated time) through `DbIf`. Backups carry them in `data/comments.json` with the count `comments` (see [Backup](./backup.md)); a restore checks that every comment's writer, novel and chapter exist and every reply answers a top-level comment of its thread.

## API

Defined in [`web/openapi.yaml`](../web/openapi.yaml); all need a signed-in member.

| Endpoint | What |
| - | - |
| `GET /api/novels/{novelId}/comments` | The novel's own thread (`?page`, `?pageSize`): a `CommentPage` |
| `POST /api/novels/{novelId}/comments` | Body `{content, parentId?}`: 201 with the `Comment` |
| `GET /api/novels/{novelId}/chapters/{chapterId}/comments` | A published chapter's thread |
| `POST /api/novels/{novelId}/chapters/{chapterId}/comments` | Comment on a published chapter |
| `PATCH /api/comments/{commentId}` | Body `{content}`: edit one's own comment |
| `DELETE /api/comments/{commentId}` | 204; a top-level comment takes its replies |

A `Comment` is `{id, parentId?, authorName, isNovelAuthor, isMine, canDelete, content, createdAt, editedAt?, replies}`.
