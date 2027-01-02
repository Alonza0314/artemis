# Novels

Authors write novels in the author area (**作者區 → 我的作品**, `/works`). A novel is created with just a title; everything else is filled in later. Only its author can see or edit it: to anyone else (including other authors) it does not exist (`NOVEL_NOT_FOUND`). Readers only ever see what passed [review and was published](#review-and-publishing).

Each novel has a workspace with six tabs:

| Tab | Path | What it is |
| - | - | - |
| 資訊 Info | `/works/:novelId/info` | Cover, title, synopsis, genres, tags, status; deleting the novel |
| 正文 Manuscript | `/works/:novelId/manuscript` | The novel itself: volumes (卷) and chapters (章) |
| 隨筆 Notes | `/works/:novelId/notes` | Free-form Markdown notes for ideas before outlining |
| 大綱 Outline | `/works/:novelId/outline` | The node canvas for the world and the timelines |
| 角色 Characters | `/works/:novelId/characters` | The novel's character database |
| 紀錄 History | `/works/:novelId/history` | Every change, by the author or the AI assistant, and undo |

## Info

| Field | Rules |
| - | - |
| 書名 Title | Required, 1–100 characters |
| 簡介 Synopsis | At most 2000 characters |
| 分類 Genres | At most 5, from the same list as the author profile |
| 標籤 Tags | At most 10, each 1–20 characters, no duplicates (ignoring case) |
| 狀態 Status | 草稿 draft, 連載中 serializing, 已完結 completed, 暫停 hiatus |

Deleting a novel deletes its cover, manuscript, notes, characters, outline, history, review submissions, readers' reading progress, bookshelf entries, [comments](./comments.md) and [ratings](./ratings.md) with it (and takes it out of explore).

### Cover

One cover image per novel, shown on the info tab, in 我的作品 and in the workspace header: JPEG, PNG or WebP (recognized from the content, not the file name), at most 2 MB and 5000 pixels on each side; a cover of about 2:3 looks best. Novels without one get a placeholder with the title. Covers are not part of the history and cannot be changed by the AI assistant.

## Manuscript

The 正文 tab is where the novel is written. It is organized in volumes (卷), each holding chapters (章), shown as a table of contents next to the chapter editor.

| Item | Rules |
| - | - |
| 卷 Volume | Title optional, at most 100 characters; at most 100 per novel |
| 章 Chapter | Title optional, at most 100 characters; plain text content, at most 100,000 characters, kept exactly as written; at most 2000 per novel. Its status comes from [review and publishing](#review-and-publishing) |

- Word counts (字數) count every character except whitespace, per chapter, per volume and for the whole novel.
- Chapters and volumes are reordered by dragging them in the table of contents (or with the move menu); a chapter can move to another volume. A volume can only be deleted once it is empty.
- Chapters save automatically with a version, like notes: a chapter changed elsewhere in the meantime is not overwritten (`CHAPTER_CONFLICT`).
- The editor has a focus mode that hides everything but the text; `Tab` inserts a full-width paragraph indent (「　　」).

## Review and publishing

Readers never see the manuscript directly. A chapter goes through review (送審) first, and a novel appears in **探索** explore once its first 10 chapters are published.

| Status | Meaning | Set by |
| - | - | - |
| 草稿 `draft` | Being written | New chapters; any edit of an approved or published chapter |
| 審核中 `pending` | In a submission, waiting for a reviewer; **locked** | The author submits it |
| 退回 `rejected` | The reviewer rejected it with suggestions (`review.feedback`) | A reviewer |
| 已通過 `approved` | Passed review, not visible to readers yet | A reviewer |
| 已發布 `published` | Readers can read it | The author publishes an approved chapter |

The status is never set by saving a chapter (`PUT …/chapters/{id}` ignores a `status`), only by the workflow:

1. **送審 Submit** (`POST …/submissions`): 1 to 50 chapters, each draft or rejected with non-blank text (`CHAPTER_NOT_SUBMITTABLE`). Before the novel is listed, the first 10 chapters (in manuscript order) are reviewed together: the novel needs at least 10 chapters, and the submission must be exactly those of the first 10 that are not approved or published yet (`FIRST_CHAPTERS_TOGETHER`). After listing, any chapters.
2. **審核 Review**: a [reviewer or manager](./accounts.md) opens the submission from the review queue, reads the novel's info and every chapter, and approves or rejects each one. A rejection needs feedback (1–2000 characters) telling the author what to change; an approval may have some. Several chapters can be decided at once (all or nothing); the submission closes when none is pending. Reviewers cannot decide on their own novels (`REVIEW_OWN_NOVEL`); managers can. The author sees the latest decision on each chapter with the reviewer's public name (pen name, else display name; never their username or id, see [public names](./rankings.md#public-names)).
3. **撤回 Withdraw** (`DELETE …/submissions/{id}`): while a submission is open the author can withdraw it; its pending chapters go back to the status they had (draft or rejected) and become editable again.
4. **發布 Publish** (`POST …/chapters/publish`): approved chapters become published; readers see a copy of their title and text from that moment. Before listing, the call must publish all of the first 10 that are not published yet (`FIRST_CHAPTERS_TOGETHER`); then the novel is **listed** (`listedAt`). Listing is permanent: reordering or deleting chapters later never unlists it.

Edit rules (the same for the editor, the AI assistant and restoring from the history):

- A **pending** chapter is locked: saving or deleting it answers `CHAPTER_IN_REVIEW`. It can still be moved in the table of contents.
- Changing the title or text of an **approved** or **published** chapter makes it a **draft** again (it needs a new review). A published chapter keeps its published copy, so readers go on seeing the published version (`hasUnpublishedChanges`) until a new version is approved and published.
- A **rejected** chapter stays rejected while the author fixes it, so the feedback stays visible; it is submitted again from there.
- A save that changes neither title nor text never changes the status.
- Deleting a published chapter removes it for readers too.

Submitting, withdrawing, reviewing and publishing are workflow, not novel data: they are **not recorded in the history** (like covers) and the AI assistant cannot do them. Restoring a chapter from the history brings back its title and text only, under the edit rules above; it never restores a status, and a recreated chapter is a draft.

### Explore and reading

Any signed-in member can browse the listed novels (`GET /api/novels`) of authors whose accounts are enabled, most recently published first, with paging (`page`, `pageSize` up to 50, answered with `total`), a search over the title and the author's [public name](./rankings.md#public-names) (`q`; never the username), a genre filter and an author filter (`authorId`, used by the author's public page). A listed novel shows its info, cover and published table of contents (only published chapters; volumes without any are left out), and each published chapter can be read with links to the previous and next published chapter across volumes. Anything not listed or not published is `NOVEL_NOT_FOUND` / `CHAPTER_NOT_FOUND`, also for its author. A chapter open for a few seconds counts as read for the reader's [statistics](./stats.md), and novels show their number of readers.

The table of contents fades the chapters the member has read (已讀) and marks the one 繼續閱讀 opens (閱讀中), see [Continue reading](./stats.md#continue-reading). The chapter page's top bar has a 閱讀設定 button that opens a panel with:

- **字體大小** A- / A+: 14 to 27px in steps (17px, 100%, by default), applied to the chapter text only; the paragraph at the top of the window stays in view.
- **背景顏色**: 白紙 (default), 米黃, 護眼綠, 淺灰, 粉紅 and 夜間. It colors the paper, the text and the area around it on the chapter page only; the sidebar and other pages keep the app's colors. The colors are in `index.css` (`main:has([data-reading-theme=...])`), every text color at least 4.5:1 on them.

Both are remembered on the device (`localStorage` `artemis.reader.fontSize`, `artemis.reader.theme`), not on the account, since a phone and a desktop usually want different settings.


## Notes

隨筆 are free-form notes for jotting ideas down before (or while) outlining, written in Markdown (GitHub-flavoured: tables, task lists, ...).

| Field | Rules |
| - | - |
| 標題 Title | Optional, at most 100 characters; an untitled note shows its first line |
| 內容 Content | Markdown, at most 50,000 characters, kept exactly as written |
| 釘選 Pinned | Pinned notes stay at the top of the list |

- The list shows pinned notes first, then the most recently edited; search filters by title and excerpt.
- The editor has a Markdown toolbar, `Ctrl/Cmd+B` and `Ctrl/Cmd+I`, and three views: 編輯 edit, 預覽 preview, 並排 side by side.
- `Tab` indents by four spaces (on a list item or a multi-line selection it indents whole lines, nesting list items); `Shift+Tab` outdents. Press `Esc` first to move the focus out of the editor with `Tab`. As in any Markdown, a paragraph indented by four spaces is shown as a code block.
- A line with only `[TOC]` (or `[[toc]]`) shows a table of contents of the note's headings in the preview; the toolbar's 目錄 button inserts one. Clicking an entry jumps to the heading. Headings can also be linked by hand like on GitHub: `[世界觀](#世界觀)`.
- Notes save automatically. Like the outline, each save carries a version: a note changed elsewhere in the meantime is not overwritten (`NOTE_CONFLICT`); the editor asks to reload.
- The preview never runs HTML embedded in the Markdown; links open in a new tab and only `http(s)` and `mailto` links work.
- At most 1000 notes per novel.

## Outline

The outline is a canvas of nodes connected by lines, in the spirit of node editors like n8n: authors lay out the world, the events and how they connect, and rearrange it freely.

| Node | Holds |
| - | - |
| 劇情事件 Event | Title, summary, a free-text time label (e.g. 第一年・春), the characters involved |
| 世界觀 World | Title, category (地點 location, 勢力 faction, 物品 item, 規則 rule, 其他 other), description |
| 角色 Character | A character from the novel's database (name and color) |
| 備註 Note | Free text |

| Line | Look | Meaning |
| - | - | - |
| 時間線 Timeline | Thick, solid, arrow | The main order of events |
| 分支線 Branch | Dashed, arrow | A side plot, a parallel or alternative storyline |
| 角色線 Character | The character's color, arrow | A character's path through the story |
| 關聯線 Relation | Dotted, optional label | Any other link, e.g. a place and the events there |

- Changes are saved automatically. The whole outline is saved at once, with a version number: if it was changed elsewhere in the meantime (another tab, or a character deleted in the characters tab), the save is refused (`OUTLINE_CONFLICT`) and the editor asks to reload instead of overwriting.
- Limits: 500 nodes and 2000 lines per novel.
- Each line kind can be hidden from the legend; hidden lines are still kept.

## Characters

| Field | Rules |
| - | - |
| 名字 Name | Required, 1–50 characters (need not be unique) |
| 別名 Aliases | At most 10, each 1–50 characters |
| 定位 Role | 主角 protagonist, 反派 antagonist, 配角 supporting, 龍套 minor, 其他 other |
| 性別 Gender / 年齡 Age | Free text, at most 20 characters each |
| 外貌 Appearance, 性格 Personality, 背景 Background, 備註 Notes | At most 2000 characters each |
| 代表色 Color | One of 8 theme colors; also the color of the character's lines in the outline |

At most 500 characters per novel. Deleting a character also removes it from the outline: its character nodes (and their lines), its character lines, and its place in events' character lists.

## History

Every change to a novel's info, manuscript (volumes, chapters and their order), notes, characters and outline is recorded as a revision (review and publishing are not: see [above](#review-and-publishing)): what changed, the state before and after, and who made it, the author or the [AI assistant](./mcp.md) (with the token's name). The **紀錄** tab lists them newest first, with a readable diff of each change (a line diff for notes, changed fields for characters and info, added / removed / changed cards and lines for the outline).

- Autosaves of one item by the author within 10 minutes become one revision; every AI tool call is its own revision.
- AI revisions through one token with less than 30 minutes between them form a **session**.
- **還原到這次修改之前** puts the item back to its state before a revision (later changes to that item are replaced too): a created note or character is deleted, a deleted one comes back with its id, an outline comes back without references to characters that no longer exist. Undoing the creation of a novel is not possible (`REVISION_NOT_RESTORABLE`); delete it instead.
- **撤銷這一輪 AI 修改** undoes everything one AI session did.
- A restore is itself recorded. At most 500 revisions are kept per novel.

### AI marks

What the AI created or changed (the novel info, a volume, a chapter, a note, a character, an outline node) carries an **AI** mark until the author edits it or marks it seen. The workspace header shows how many there are, with a button to mark them all seen. Marks never change the items' versions.

## API

All under `/api/me/novels`, for authors only (`NOT_AUTHOR` otherwise):

| Endpoint | Description |
| - | - |
| `GET`, `POST /api/me/novels` | List my novels (most recently updated first), create one with a title |
| `GET`, `PUT`, `DELETE /api/me/novels/{novelId}` | Read, update the info, delete |
| `GET`, `PUT`, `DELETE /api/me/novels/{novelId}/cover` | The cover image, upload (multipart `file`), remove |
| `GET /api/me/novels/{novelId}/manuscript` | Volumes in order with their chapters (without content) |
| `PUT /api/me/novels/{novelId}/manuscript/order` | Reorder volumes and chapters (the complete order) |
| `POST /api/me/novels/{novelId}/volumes`, `PUT`, `DELETE …/volumes/{volumeId}` | Add, rename, delete an empty volume |
| `POST /api/me/novels/{novelId}/chapters`, `GET`, `PUT`, `DELETE …/chapters/{chapterId}` | Add, read, save (`version` must match), delete a chapter |
| `GET`, `POST /api/me/novels/{novelId}/submissions` | The novel's review submissions (newest first), submit chapters |
| `DELETE /api/me/novels/{novelId}/submissions/{submissionId}` | Withdraw a submission |
| `POST /api/me/novels/{novelId}/chapters/publish` | Publish approved chapters |
| `GET`, `POST /api/me/novels/{novelId}/characters` | List, add characters |
| `PUT`, `DELETE /api/me/novels/{novelId}/characters/{characterId}` | Update, delete a character |
| `GET`, `POST /api/me/novels/{novelId}/notes` | List notes (without content), add one |
| `GET`, `PUT`, `DELETE /api/me/novels/{novelId}/notes/{noteId}` | Read, replace (`version` must match), delete a note |
| `GET`, `PUT /api/me/novels/{novelId}/outline` | Read, replace the outline (`version` must match) |
| `GET /api/me/novels/{novelId}/revisions` | The history, newest first; `after` / `before` / `limit` / `actor` |
| `GET /api/me/novels/{novelId}/revisions/{revisionId}` | One revision with the state before and after |
| `POST /api/me/novels/{novelId}/revisions/{revisionId}/restore` | Put the item back to its state before the revision |
| `POST /api/me/novels/{novelId}/revisions/undo-session` | Undo one AI session |
| `POST /api/me/novels/{novelId}/ai-review` | Mark AI changes seen (all, or one item) |

For reviewers (reviewer or manager role):

| Endpoint | Description |
| - | - |
| `GET /api/admin/review/queue` | Pending submissions, oldest first (`ownNovel` marks the reviewer's own) |
| `GET /api/admin/review/submissions/{submissionId}` | A submission with the novel's info and each chapter's text (pending or closed) |
| `GET /api/admin/review/submissions/{submissionId}/cover` | The submitted novel's cover |
| `POST /api/admin/review/submissions/{submissionId}/decisions` | Approve / reject chapters (`feedback` required when rejecting) |

For any signed-in member:

| Endpoint | Description |
| - | - |
| `GET /api/novels` | Listed novels; `page`, `pageSize`, `q`, `genre`, `authorId` |
| `GET /api/novels/{novelId}` | A listed novel with its published table of contents |
| `GET /api/novels/{novelId}/cover` | Its cover |
| `GET /api/novels/{novelId}/chapters/{chapterId}` | The published copy of a chapter, with the previous / next published chapter |

Validation errors (`INVALID_NOVEL`, `INVALID_VOLUME`, `INVALID_CHAPTER`, `INVALID_NOTE`, `INVALID_CHARACTER`, `INVALID_OUTLINE`, `INVALID_REVIEW`) name the bad `field`; `CHAPTER_NOT_SUBMITTABLE` and `CHAPTER_NOT_APPROVED` name the chapter id in it. See [`web/openapi.yaml`](../web/openapi.yaml) for every rule.
