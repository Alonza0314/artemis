# Artemis 書月閣

![Artemis](./assets/artemis-en.png)

Artemis (書月閣) is a web app for writing and reading novels. Every member is both an author and a reader: write your own stories in the author area, read and follow others' in the reader area.

It is a Go (gin) backend serving a React (Vite, TypeScript) frontend from a single binary.

## Features

- Registration and sign-in; every account starts as a reader
- Opt-in author area, turned on from the Settings page, with a pen name and public author profile
- Novel workspace: cover and info, the manuscript in volumes and chapters with a focused editor, Markdown notes for early ideas, a node-canvas outline for the world and timelines, a character database, and a history with undo
- AI assistant over MCP: connect your own AI agent to plan the outline and characters from your notes
- Chapter review and publishing: authors submit chapters, reviewers approve or reject them with feedback, and a novel is listed in explore once its first 10 chapters are published
- Platform administration with two roles: reviewer and platform manager
- One-click backup (zip download) and restore
- English and 繁體中文, following the browser's language

## Quick Start

Requirements: Go 1.26, Node.js 22 and pnpm 12 through corepack (`corepack enable pnpm`; see [Development](./docs/development.md#environment)).

```bash
make        # build the backend binary and the frontend into ./build
make run    # serve on http://localhost:8888
```

Sign in with the initial platform manager `admin` / `0000` (set in [`config.yaml`](./config.yaml)), and change its password from the Settings page.

To run it with Docker instead, see [Deployment](./docs/deployment.md).

## Documentation

| Document | Contents |
| - | - |
| [Development](./docs/development.md) | Environment, make targets, adding an API, hot reload |
| [Deployment](./docs/deployment.md) | Configuration, Docker image, Docker Compose and the version update steps |
| [Integration tests](./docs/integration-test.md) | Testing the docker image through its API: `integration-test/test.sh` |
| [Accounts and roles](./docs/accounts.md) | Readers, authors, reviewers, platform managers and how permissions are enforced |
| [Security](./docs/security.md) | JWT secret (`ARTEMIS_JWT_SECRET`), password rules, rate limits, signing out other devices, security headers, reverse proxy and HTTPS |
| [Author area](./docs/author.md) | Author profile (pen name, bio, genres, ...) and the public author page |
| [Novels](./docs/novel.md) | Cover and info, the manuscript (volumes and chapters), Markdown notes, the outline canvas (nodes and timeline / branch / character / relation lines), the character database and the history |
| [AI assistant (MCP)](./docs/mcp.md) | Connecting an AI agent through MCP, its tools, tokens, and how the author stays in control |
| [Home page statistics](./docs/stats.md) | Reading and writing statistics, what is recorded and when |
| [Levels](./docs/levels.md) | Reader and author levels (新月 → 月冠): how 月光 points are earned and counted |
| [Rankings](./docs/rankings.md) | 排行區: 書月榜 (the novel ranking: 最多人讀 and 評分最高) and the author and reader rankings by level, and which names other members see (never a username) |
| [Bookshelf](./docs/shelf.md) | 我的書架: adding novels before or after reading, groups, reading progress and unread chapters, shelf counts |
| [Legal](./docs/legal.md) | Terms of service, privacy policy and copyright notice: the pages, agreeing on registration and to new terms, the operator config |
| [Ratings](./docs/ratings.md) | 評分: 1 to 5 stars per member and novel, who may rate, where the average shows, the 評分最高 board |
| [Comments](./docs/comments.md) | 評論: comment sections of every listed novel and published chapter, replies, who may edit and delete, the rate limit |
| [Platform analytics](./docs/analytics.md) | 平台統計: page views, visitors, online now, reading time, retention for managers (and advertisers); what is counted and kept |
| [Backup and restore](./docs/backup.md) | Backup zip format, restoring and its safety checks |
| [Maintenance lock](./docs/maintenance.md) | 版本更新: locking the platform for a version update, what stays available, the version info |
| [Theme](./docs/theme.md) | Brand colors, design tokens and artwork |
| [Languages](./docs/i18n.md) | Language detection, dictionaries and adding a language |
| [TODO](./docs/todo.md) | Known work left, such as the remaining security items |

Project conventions for contributors (and AI agents) are in [CLAUDE.md](./CLAUDE.md).

## License

[Functional Source License 1.1, Apache 2.0 Future License (FSL-1.1-ALv2)](./LICENSE).

You may use, modify and share the code for any purpose except a competing commercial product or service. Each version becomes available under the [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0) two years after it is released. Versions released before this change remain under the Apache License 2.0.

The names Artemis and 書月閣 and the logo are protected by the Trademarks clause of the FSL: the license gives no right to use them except to identify this project as the origin of the code. This continues after a version becomes Apache 2.0, whose section 6 grants no trademark rights either. The artwork in `assets/` and `web/frontend/public/` is not covered by either license; all rights reserved.
