# Home page statistics

The home page (`/`) shows every member's reading statistics; members with the author area turned on also see their writing statistics. Both come from `GET /api/me/stats?days=30` (`days` is the length of the daily charts, 7 to 90, default 30; anything else is `INVALID_REQUEST`). The `author` block is present only while the author area is on.

## What is recorded

Nothing is guessed from page views: two kinds of data are recorded on purpose.

| Data | One record per | Recorded when |
| - | - | - |
| Reading progress | member and novel | The reader page has shown a published chapter for 3 seconds: it calls `POST /api/novels/{novelId}/chapters/{chapterId}/read` (any signed-in member, answers 204) |
| Daily activity | member and day | A chapter is read (above), or the author or their AI assistant saves a chapter |
| Reading position | member and novel (kept in the reading progress) | While reading: see [Continue reading](#continue-reading) |

- **Reading.** Only published chapters of listed novels count; anything else is `NOVEL_NOT_FOUND` / `CHAPTER_NOT_FOUND`, like reading it. Reading one's own novel answers 204 and records nothing. The first read of a chapter keeps the chapter's published word count at that moment and adds it (and one chapter) to the day; a re-read only updates when the chapter was last read. Any read, re-reads included, makes the day a reading day.
- **Writing.** When the author (in the web app) or their [AI assistant](./mcp.md) (through MCP) saves a chapter and its word count goes up, the growth is added to the day's words written; a chapter created with text counts all of it. Shrinking a chapter subtracts nothing. The AI's writing counts for the author whose token it uses. Restores and undo from the [history](./novel.md#history) never count, and the home page says so.
- **Writing before the statistics existed** is filled in from the [history](./novel.md#history) when the server starts: the growth of every chapter create / update revision (author or AI, restores excluded) is added to the day it was saved. Days that already have words written are left alone, so a restart never counts anything twice. History older than the 500 revisions kept per novel is gone and cannot be counted.
- **Days** are calendar days in the **server's local time** (UTC in the Docker image). About 400 days of daily activity are kept per member; older days are dropped as new ones are written, so reading / writing days and streaks look back that far. Reading progress is kept for good.
- Deleting a novel deletes every member's reading progress of it (their totals go down); daily activity stays, it is history.
- Both are part of [backups](./backup.md) (`data/reading.json`, `data/activity.json`).
- Reading and writing also earn [level](./levels.md) points (月光); levels are counted separately and never go down, even when a novel is deleted.

## Reader statistics

| Field | Meaning |
| - | - |
| 讀過的書 `novelsRead` | Novels with at least one chapter read |
| 讀過的章節 `chaptersRead` / 閱讀字數 `wordsRead` | Chapters read and their words, each chapter once |
| `readingDays` | Days with any reading |
| 連續閱讀天數 `currentStreak` / `longestStreak` | Consecutive reading days up to today, or up to yesterday while today has none yet; the longest run |
| 繼續閱讀 `continueReading` | Up to 3 most recently read novels that can still be read: progress (read chapters that are published now / published chapters), the last chapter read, the next unread published chapter after it and where 繼續閱讀 opens (`resumeChapterId` / `resumeProgress`, see [Continue reading](#continue-reading)) |
| `daily` | Words and chapters read per day, oldest first, zero-filled |

Explore cards and the novel page also show **讀者人數** `readerCount`: how many members have read at least one chapter, and **人收藏** `shelfCount`: how many members have it on their [bookshelf](./shelf.md). The same reader count orders [書月榜 最多人讀](./rankings.md#書月榜-top-novels).

## Continue reading

Besides 開始閱讀 (chapter 1), the novel page has a **繼續閱讀** button that opens the chapter where the member left off, scrolled to where they were; the home page cards and the [bookshelf](./shelf.md) continue the same way.

- **Saving.** The chapter page saves the chapter that is open and how far down it the member is with `PUT /api/novels/{novelId}/position` `{chapterId, progress}` (any signed-in member, 204): once scrolling pauses for 2 seconds, when the page is hidden or closed (`fetch` with `keepalive`) and when leaving the chapter. `progress` is the fraction of the chapter text above the top of the window, 0 to 1 (1 once the end is in view), kept to 3 decimals, so it survives another font size or window width. Only published chapters of listed novels (otherwise `NOVEL_NOT_FOUND` / `CHAPTER_NOT_FOUND`); `chapterId` missing or `progress` outside 0..1 is `INVALID_REQUEST`. One's own novel answers 204 and saves nothing. Failures are ignored by the page.
- **Where it resumes** (`resume` of `GET /api/novels/{novelId}`, `resumeChapterId` / `resumeProgress` of the home cards and shelf entries, resolved by the backend):
  1. the saved chapter, at the saved progress, while it is still published;
  2. when that chapter was finished (progress ≥ 0.97): the top of the next published chapter; the last chapter finished falls through to 3;
  3. without a usable position (none saved yet, its chapter unpublished or deleted): once something was read, the top of the next unread chapter after the last one read;
  4. otherwise nothing: the novel page shows only 開始閱讀, the home card and the shelf go back to the last chapter read.
- **Opening.** 繼續閱讀 links to `/read/{novelId}/{chapterId}?p=0.42`; the chapter page scrolls there once the text is laid out (again when the reading font has loaded, unless the reader already moved) and drops `?p` from the address. A chapter opened any other way starts at the top.
- **Table of contents.** Each chapter of `GET /api/novels/{novelId}` has `read`: the member's read of it was recorded (opened for 3 seconds), except the chapter of the saved position while it is below 0.97. The novel page fades read chapters with a 已讀 tag and marks the chapter 繼續閱讀 opens with 閱讀中. Always false in one's own novel.
- **Not reading.** A position is not a read: a member who only has a position in a novel (they left before the 3-second read) counts nowhere: not in 讀過的書 or 繼續閱讀 on the home page, not as a reader (`readerCount`, the author's `readers` and `topNovels`) and earns no [level](./levels.md) points. It is stored in the novel's reading progress record (`positionChapterId`, `positionProgress`, `positionAt`), so it is in backups too and goes away with the novel. It is not novel data: no revisions, no MCP tools.

## Author statistics

| Field | Meaning |
| - | - |
| 總字數 `totalWords` / `publishedWords` | Words in all chapters now / in their published copies |
| 今日 / 本週 / 本月 `wordsWrittenToday`, `wordsWrittenThisWeek`, `wordsWrittenThisMonth` | Words written today, in the last 7 and the last 30 days |
| `writingDays`, 連續寫作天數 `currentStreak` / `longestStreak` | Days with words written, counted like the reading streak |
| 作品數 `novelCount` / `listedNovelCount` | Novels / novels in explore |
| 章節 `chapterCount` / `publishedChapterCount` | Chapters / chapters with a published copy |
| `noteCount`, `characterCount` | Notes and characters over all novels |
| 審核 `review` | Chapters pending review, rejected, approved (links to My Works) |
| 讀者人數 `readers` | Other members reading the author's listed novels: distinct readers and read chapters summed over readers |
| 收藏 `shelvedBy` | Other members with any of the author's novels on their [bookshelf](./shelf.md) (shown in the readers tile) |
| 最多人讀 `topNovels` | Up to 3 listed novels with readers or on other members' shelves: most readers first, then chapter reads, then shelves; each with its `shelfCount` |
| `daily` | Words written per day, oldest first, zero-filled |

## Storage

Two `DbIf` data types, `ReadingProgressRecord` (`RecordChapterRead`, `SaveReadingPosition`, `GetReadingProgress`, `ListReadingProgressByUser`, `ListReadingProgressByNovel`, `CountNovelReaders`; a record may hold only a position, `HasReads` is false then and only `CountNovelReaders` filters it, every other caller skips it) and `DailyActivityRecord` (`AddWordsWritten`, `ListDailyActivity`), with contract tests in `internal/context/db_stats_test.go`. The processor (`processor/stats.go`) checks what may be recorded and computes the statistics.
