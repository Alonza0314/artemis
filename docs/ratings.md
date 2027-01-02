# Ratings (評分)

Members rate a listed novel with **1 to 5 stars** on its novel page (the 評分 card between the synopsis and the table of contents). Each member has one rating per novel: rating again replaces it, and 取消評分 removes it.

Ratings are the readers' own, not novel data: no revisions, no MCP tools (the AI assistant never reads or writes them) and no level points.

## Who may rate

| Who | Can |
| - | - |
| A member who has read at least one chapter of the novel | Rate, change, remove |
| A member who has not read a chapter yet | See the rating; the card says 讀過至少一章之後就能評分 (`403 RATING_NEEDS_READING`) |
| The novel's author | See the rating, never rate their own novel (`403 CANNOT_RATE_OWN_NOVEL`) |

- Only listed novels of enabled authors can be rated (`404 NOVEL_NOT_FOUND` otherwise, like the novel page). A novel whose author is disabled keeps its ratings; they come back with it.
- "Read a chapter" is the same as for the reader count: a finished chapter, not only a saved position (see [stats](./stats.md)).
- Deleting a novel deletes its ratings. Nobody else sees who gave which rating: the answers carry no user ids or names.

## What is shown

- **The novel page:** the 評分 card with the average (one decimal, 「4.3 滿分 5 分」), its stars, how many rated, a bar per star value, and the member's own rating as five star buttons (a word for each value: 不推薦 / 普通 / 還不錯 / 很好看 / 神作). The counts line of the page shows 「★ 4.3（12）」 once the novel has a rating.
- **Explore cards:** the same 「★ 4.3（12）」 once the novel has a rating.
- **書月榜:** the 評分最高 board (see [rankings](./rankings.md#書月榜-top-novels)): at least 3 ratings, highest average first.

The average counts every stored rating, like the reader and shelf counts count every member.

## Storage and backups

One record per member and novel (`RatingRecord`: novel, user, stars, created / updated time) through `DbIf` (`PutRating`, `GetRating`, `DeleteRating`, `SummarizeRatings`). Backups carry them in `data/ratings.json` with the count `ratings` (see [Backup](./backup.md)); a restore checks that every rating's member and novel exist, the stars are 1 to 5, the times are set and there is one rating per member and novel. Whether the member had read the novel is not checked on restore.

## API

Defined in [`web/openapi.yaml`](../web/openapi.yaml); all need a signed-in member.

| Endpoint | What |
| - | - |
| `PUT /api/novels/{novelId}/rating` | Body `{stars}` (1 to 5): set or change one's rating; 200 with the `NovelRating`. `400 INVALID_RATING` field `stars`, `403 CANNOT_RATE_OWN_NOVEL` / `RATING_NEEDS_READING`, `404 NOVEL_NOT_FOUND` |
| `DELETE /api/novels/{novelId}/rating` | Remove one's rating (none is fine); 200 with the `NovelRating` |
| `GET /api/novels/{novelId}` | Also answers `rating` (a `NovelRating`), `ratingAverage` and `ratingCount` |
| `GET /api/novels` | Every novel carries `ratingAverage` and `ratingCount` |
| `GET /api/rankings/novels?board=rating` | 評分最高 |

A `NovelRating` is `{average, count, stars, myRating, canRate}`: `average` has two decimals (0 without ratings), `stars[0]` counts the 1-star ratings up to `stars[4]` for 5 stars, `myRating` is 0 without one, `canRate` is false for the author and for members who have not read a chapter.
