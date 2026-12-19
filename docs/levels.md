# Levels

Every member has two levels that grow separately: a **reader level** (讀者等級) from reading and an **author level** (作者等級) from writing and publishing. Both are counted in **月光 points** (moonlight) and shown as moons. Levels only go up: nothing a member does later (re-reading, republishing, deleting a chapter or a novel, turning the author area off) takes points away.

The member sees both levels on their own page (`/me`): the breakdown of every tier, the progress to the next 新月, the last 20 sources of points and how to earn more. The sidebar's user block shows a small badge per level. The author level is public: it is shown next to the pen name on the public author page, on explore cards, on a novel's reader page and in the author ranking. The reader level is shown to others only in the [reader ranking](./rankings.md) (name and level summary, nothing else); the history of points (`recent`) stays private to the member.

## Tiers

**100 points make 1 新月 (new moon).** Ten of a tier make one of the next, in this order (the order the product uses, not the astronomical one):

| Tier | Key | Worth |
| - | - | - |
| 新月 | `newMoon` | 100 points |
| 下弦月 | `lastQuarter` | 10 新月 = 1,000 points |
| 上弦月 | `firstQuarter` | 10 下弦月 = 10,000 points |
| 滿月 | `fullMoon` | 10 上弦月 = 100,000 points |
| 月冠 | `crown` | 10 滿月 = 1,000,000 points, unbounded (shown as 月冠 × N) |

The level is the base-10 breakdown of `moons = floor(points / 100)`:

```
新月   = moons % 10
下弦月 = (moons / 10) % 10
上弦月 = (moons / 100) % 10
滿月   = (moons / 1000) % 10
月冠   = moons / 10000          (no upper limit; every 月冠 starts again from 新月)
progress to the next 新月 = points % 100
```

The **headline** is the highest tier that is not zero, with its count: 「上弦月 3」, 「月冠 ×2」. With no moon yet it is 新月 0, shown as 剛起步 (just started).

## Earning

Every source of points is a **credit with a unique key**. A credit remembers the points it is worth and when it was first and last raised; raising it to X keeps `max(stored, X)` and the level grows by the difference only. So each source counts once, whatever happens again later.

### Reader level

| Source | Key | Points |
| - | - | - |
| First read of a published chapter of someone else's novel (as recorded for the [statistics](./stats.md)) | `read:<chapterId>` | published words at the first read / 20, rounded down (2,000 words ≈ 1 新月) |
| A reading day (any chapter read that day, server local time) | `rday:<YYYY-MM-DD>` | 20 |
| Every 7 consecutive reading days (7, 14, 21, ...) | `rstreak:<last day>` | 100 |

Reading one's own novel records nothing, so it earns nothing.

### Author level

Author points accrue only while the member has the author area on; points already earned stay when it is turned off, and the author level stays visible on `/me`.

| Source | Key | Points |
| - | - | - |
| Published words of a chapter (the highest published word count it ever had) | `pub:<chapterId>` | words / 10 (1,000 published words = 1 新月) |
| A chapter approved in review, the first time | `approve:<chapterId>` | 50 |
| A novel listed in explore | `listed:<novelId>` | 500 |
| A distinct reader of one of my novels (another member's first recorded read of it) | `reader:<novelId>:<userId>` | 30 |
| A writing day (words written that day, per the [statistics](./stats.md)) | `wday:<YYYY-MM-DD>` | 20 |

Published words reward reviewed, published text: what the AI assistant drafts only counts once the author publishes it. Writing days follow the statistics rule, so the author's and their AI's saves both count (restores and undo do not). Republishing a longer chapter adds only the new words; a shorter one adds nothing. Reviewers earn nothing for reviewing.

### Where it happens

| Event | Credits |
| - | - |
| `POST /api/novels/{novelId}/chapters/{chapterId}/read` | `read` (first read), `rday`, `rstreak` (every milestone of the member's reading days, so a missed one heals), `reader` for the author (first read) |
| A chapter save that writes words (author or AI) | `wday` |
| A review decision approving chapters | `approve` |
| Publishing chapters | `pub` for each, `listed` once the novel is listed |

A failure to credit is logged and never fails the action that earned it.

### Backfill

On every start (next to the [writing backfill](./stats.md#what-is-recorded)), and after a [restore](./backup.md#restore), the backend builds every credit from the existing data: reading progress (`read`, and `reader` for authors), daily activity (`rday`, `wday`, `rstreak`), chapters with a published copy (`pub`), chapters ever approved (current approved or published status, the latest review or any submission decision: `approve`) and listed novels (`listed`). Thanks to the max rule it adds only what is missing; the log says how many credits were added. Daily activity is kept for about 400 days, so older reading and writing days cannot be backfilled.

## API

`GET /api/me/levels` (signed in) answers `UserLevels`:

```json
{
  "reader": {
    "track": "reader", "points": 1234, "moons": 12,
    "tiers": {"newMoon": 2, "lastQuarter": 1, "firstQuarter": 0, "fullMoon": 0, "crown": 0},
    "headline": {"tier": "lastQuarter", "count": 1},
    "progress": {"points": 34, "perMoon": 100},
    "recent": [{"kind": "read", "points": 7, "at": "...", "ref": {"novelId": "...", "novelTitle": "...", "chapterId": "...", "chapterTitle": "第3章"}}]
  },
  "author": { "...": "present when the author area is on or the author level has points" }
}
```

`recent` holds the last 20 credits that grew, newest first; `points` is everything the credit is worth so far. `kind` is the part of the key before the colon; `ref` never names another member. The [rankings](./rankings.md) (`GET /api/rankings/authors`, `GET /api/rankings/readers`) list the level summary of each ranked member. The public author profile (`GET /api/authors/{userId}`), explore (`GET /api/novels`) and a novel (`GET /api/novels/{novelId}`) carry `authorLevel` (`LevelSummary`: points, moons, tiers, headline).

## Storage

A `LevelCreditRecord {userId, track, key, novelId?, points, createdAt, updatedAt}` per (user, track, key), through `DbIf`:

| Method | What |
| - | - |
| `RaiseLevelCredits(raises)` | Raises credits in one transaction with the max rule and keeps the per-(user, track) totals in step; returns what each added |
| `GetLevelTotals(userID)` | Points per track |
| `ListRecentLevelCredits(userID, track, limit)` | The credits that grew last, newest first |
| `ListLevelTotals(track)` | Every member with points on the track, with when the total last grew (for the [rankings](./rankings.md)) |

Credits are part of `Snapshot` and of [backups](./backup.md) (`data/levels.json`, count `levelCredits`); the totals are recomputed on restore. Deleting a novel or a chapter keeps the credits. Accounts cannot be deleted, so there is no cascade.
