# Platform analytics

**平台管理 → 平台統計** (`/admin/analytics`, platform managers only) shows the traffic and activity of the whole site: to follow its growth and to show advertisers. Reviewers cannot see it.

## What is counted

The site needs an account, so every visitor is a signed-in member. **Reviewers, managers and bots are never counted**: their requests are accepted and ignored. A bot is a request whose `User-Agent` is empty or names a crawler or an automated browser (`bot`, `crawl`, `spider`, `headless`, `curl/`, `python-`, ...).

| Source | Counted |
| - | - |
| The web app, `POST /api/analytics/beacon` | `view` on every route change (the page kind: home, explore, novel, read, shelf, rankings, profile, author, write, settings, admin, other; the novel and chapter on reader pages); `ping` every minute while the page is open **and visible**. Nothing is sent while the platform is [locked](./maintenance.md). |
| Registering | a new member |
| [Reading](./stats.md) a chapter (`POST .../read`) | a chapter read (first reads only), the member as an active reader |
| Saving a [reading position](./stats.md#continue-reading) at 97% or more | the chapter read to the end |
| Words written (by the author or their [AI](./mcp.md)) | the words, the member as an active author |
| Adding a novel to a [bookshelf](./shelf.md) | a shelf add (moving it between groups is not) |
| Creating a novel | a new novel |

Beacons with an unknown `kind` or `page` (or an id over 64 characters) are `400 INVALID_REQUEST`. At most 60 page views per member and minute count.

## Definitions

| Figure | Meaning |
| - | - |
| 目前在線 Online now | Members with any beacon in the last 5 minutes; 正在閱讀 of them, those last on a chapter |
| 瀏覽量 Page views | `view` beacons |
| 不重複訪客 Unique visitors | Distinct members who visited in the period; new = joined in the period, the rest returning |
| 日 / 週 / 月活躍會員 DAU / WAU / MAU | Distinct members who visited today / in the last 7 / 30 days. Reading or writing through the AI alone is not a visit |
| 造訪次數 Visits | Sessions: a member's beacons with less than 30 minutes between them |
| 停留時間 Time on the site | The time between a member's beacons, each gap counted up to 2 minutes (so a page left open in the background stops counting); 閱讀時數 the part spent on chapters |
| 平均停留時間 / 每次造訪頁數 | Time on the site / page views per visit |
| 在線高峰 Peak online | The highest minute count of online members |
| 完讀率 Read to the end | Chapters read to the end / chapters opened (a member and chapter count once a day) |
| 留存率 Retention | Of the members who joined in the period and whose 1st / 7th / 30th day after joining is over, those who visited on that day |

Days are calendar days in the **server's local time** (UTC in the Docker image), like the [home page statistics](./stats.md). The live charts and the heat map (尖峰時段) come as UTC times and are shown in the viewer's time zone.

## The page

- **即時 Live**: online now and reading now, refreshed every 30 seconds, with the online members and the page views per minute of the last hour or 24 hours.
- **流量 Traffic**, over 7, 30, 90 or 365 days: page views, visitors, visits, average visit; DAU / WAU / MAU and DAU / MAU; page views and visitors per day; the weekday × hour heat map of page views (last 90 days at most).
- **閱讀與黏著度**: reading hours, chapters read, read to the end, shelf adds, new members and retention, per day where it makes sense.
- **創作**: words written, new novels, novels in explore, words and active authors per day.

Where visits come from (referrers, devices, browsers) and which novels are viewed most are not collected.
- **匯出 CSV** downloads the daily series; **列印** prints the page without the sidebar and the controls (save as PDF for a media kit).

API: `GET /api/admin/analytics?days=30` (7 to 365, default 30; anything else `INVALID_REQUEST`) and `GET /api/admin/analytics/live` (24 × 60 minutes, oldest first, the last one in progress), managers only (`403 FORBIDDEN` otherwise).

## Storage

Only totals are kept, never what a member browsed or the IP address. The processor counts in memory and writes to the database once a minute (and when the server stops):

| Data | Kept | In backups |
| - | - | - |
| Minute points: page views, online, reading | 48 hours | No (operational, survives a restore) |
| Hour points: page views, members, time on the site and on chapters | 90 days | No (operational) |
| Day records: every figure above | For good | Yes (`data/analytics_days.json`) |
| Member days: which days a member visited, read, wrote | 400 days | Yes (`data/analytics_members.json`) |

The member days are the one per-member record: they make visitors, active members and retention exact over a period. They go through `DbIf` (`PutAnalyticsMemberDay`, ...) like everything else.

A restart keeps the counts of the day and hour so far, but forgets who is online, the open sessions (a member's next beacon starts a new visit) and which chapters were opened or finished today (counted again from then on, never below what was stored). A backup includes everything counted until it was taken; restoring one replaces the day records and member days, and the day in progress continues from the restored data.
