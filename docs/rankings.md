# Rankings

排行區 (rankings) is a sidebar section next to 作者區 and 讀者區 with two pages, open to every signed-in member:

| Page | Route | API | Lists |
| - | - | - | - |
| 作者排行 Author ranking | `/rankings/authors` | `GET /api/rankings/authors` | Authors by their [author level](./levels.md) |
| 讀者排行 Reader ranking | `/rankings/readers` | `GET /api/rankings/readers` | Readers by their [reader level](./levels.md) |

`/rankings` goes to the author ranking.

## Who is listed

- **Authors:** enabled accounts with the author area on, an [author profile](./author.md) and more than 0 author points. The row shows the **pen name** and links to the public author page (`/authors/{authorId}`). An author without a profile (so without a pen name) is not listed; turning the author area off removes them from the ranking (their points stay).
- **Readers:** enabled accounts with more than 0 reader points, shown by their **display name** (see [public names](#public-names)). No link and no id.
- Disabled accounts are never listed.
- At most the **top 100** per ranking, 50 per page (`page`, `pageSize` 1–50; anything else is 400 `INVALID_REQUEST`).

## Order and rank

By points (the level's 月光 points) descending; equal points are ordered by who reached them first (the time the member's total last grew), then by name. **Equal points share a rank and the next rank skips** (standard competition ranking: 1, 2, 2, 4). The top 100 is cut by position, so the 100th row may share its rank with members just below it who are not listed.

## A row

A row is exactly the rank, the name and the level summary (`LevelSummary`: points, moons, tiers, headline), shown as the moon badge with its headline (「上弦月 3」). The author ranking adds the author id for the link. Nothing else: no username, and no user id on the reader ranking.

```json
{
  "track": "reader",
  "items": [{"rank": 1, "name": "小安", "level": {"points": 1234, "moons": 12, "tiers": {...}, "headline": {"tier": "lastQuarter", "count": 1}}, "isMe": false}],
  "total": 37, "page": 1, "pageSize": 50,
  "me": {"rank": 5, "level": {...}}
}
```

`isMe` marks the signed-in member's own row, which the page highlights. `me` is where they stand: `rank` (left out when they are not listed: 「尚未上榜」) and their own level on that track. The page shows 「你的排名：第 N 名」 or 「尚未上榜」 above the list.

## Computing

The rankings are computed on every request from the per-member totals (`ListLevelTotals(track)` in `DbIf`: one scan of the totals with each member's newest credit for the tie-break), the user list and, for authors, their profiles. There is no cache, so a ranking is always current; the cost grows with the number of members with points, which is small for this app. Nothing new is stored: the totals are derived from the level credits (part of backups), so a restore brings the rankings back as they were.

## Public names

A username is half of a sign-in, so **other members never see a username**, anywhere. What they see instead:

| Who | Shown as |
| - | - |
| An author (explore, a novel, the shelf, the home statistics, the review queue, the author ranking) | The pen name; before the author sets up a profile, their display name |
| Any other member (the reader ranking, a reviewer on a review decision) | The display name |

The display name defaults to the username at registration, and members may set it to their username. **A display name equal to the username (case-insensitively) is not public**: the API answers an empty name and the UI shows 「未具名書友」 (Unnamed member). The register and settings forms say so. Explore's search matches public names only, so searching by a username finds nothing.

Usernames stay visible only to their owner (`/me`, settings) and to managers (user management, backups). Server logs keep them.
