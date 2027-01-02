# Integration tests

The integration tests run the real docker image (`alonza0314/artemis:test`) and call its HTTP API from Go, like a client would. Unit tests in `web/backend` cover the code; these cover the shipped image.

```
integration-test/
├── test.sh               manual entry point
├── docker-compose.yaml   the test stack (image under test, port, config)
├── config.yaml           its config (fresh database on every start)
├── scripts/
│   ├── lib.sh            shared: compose up, wait, go test, logs on failure, compose down
│   └── <name>.sh         one script per test
└── gotest/               Go module with the tests, all in one package
    ├── helpers_test.go   shared client (github.com/free-ran-ue/util SendHttpRequest)
    └── <name>_test.go    the tests of one area, named Test<Name>...
```

## Running them

Requirements: Docker with Compose, Go, curl.

```bash
cd integration-test
./test.sh build          # build the image under test: docker/build_image.sh test
./test.sh all            # run every test
./test.sh admin backup   # run some tests
./test.sh build all      # build, then run everything
./test.sh list           # list the tests
```

Each test script starts a fresh container (and so an empty database), waits for the backend, runs `go test -run '^Test<Name>'` in `gotest/`, prints the container logs if anything failed, and always stops the stack. A script can also be run on its own: `./integration-test/scripts/account.sh`.

| Variable | Default | Meaning |
| - | - | - |
| `ARTEMIS_IMAGE` | `alonza0314/artemis:test` | Image under test |
| `ARTEMIS_TEST_PORT` | `18080` | Host port of the stack |
| `ARTEMIS_TEST_HTTPS_PORT` | `18443` | Host port of Caddy's HTTPS (the proxy test) |
| `ARTEMIS_WAIT_SECONDS` | `60` | How long to wait for the backend |
| `GO_TEST_FLAGS` | `-v` | Extra `go test` flags |

## Tests

| Test | Covers |
| - | - |
| `smoke` | The frontend, static files and client routes are served; the API needs a token; the bootstrap manager can sign in |
| `account` | Registration, sign-in, logout, bad tokens, profile, author opt-in, password change, readers locked out of admin APIs |
| `auth` | Authentication hardening: password rules (8 characters, 72 bytes, Chinese counted per character, `WEAK_PASSWORD` / `PASSWORD_TOO_LONG` with `field`), the per-username login limit (429 `TOO_MANY_REQUESTS` with `Retry-After`, any case, unknown usernames too, the right password refused once locked, a success resetting the count), the change-password limit (429 never signing out), change password and 登出所有裝置 revoking every older token while the returned one works, disabling revoking tokens, a token without the version claim still accepted, the security headers on API responses, `index.html`, client routes and static files, and no HSTS over plain http |
| `admin` | Reviewer vs manager permissions, role changes taking effect on existing tokens, self-modification, the last-manager rule under concurrent demotions, disabling accounts |
| `backup` | Backup contents, manager-only access, restore round trip, invalid backups changing nothing, restoring away the caller's own account, the download's length and covers, the upload limit (`maxUploadSize` is 16MiB in `integration-test/config.yaml`), and the command line `backup` / `restore` in one-off `docker compose run` containers on the stack's db volume (refused while the server runs; a round trip with the HTTP download, the same content). This one stops and starts the server |
| `author` | Author profile: author-only access, set up and update, every validation rule, unique pen names (also under concurrent saves), the public author page, turning the author area off, disabled accounts, backup and restore of profiles |
| `novel` | Covers (upload, replace by content type, validation, size and dimension limits, privacy, backup), the manuscript (volumes and chapters: CRUD, word counts, reordering and mismatches, validation, version conflicts, privacy, history and restore, backup), notes (隨筆: CRUD, untrimmed Markdown, list order and excerpts, validation, version conflicts, privacy, cascade, backup), novels (author-only, ownership isolation, create with a title, info validation, ordering, delete cascade), the character database (CRUD, validation), the outline (round trip of every node and line kind, version conflicts including concurrent saves, every validation rule, the 500-node limit, cleanup when a character is deleted), backup and restore; the history (recording, merged autosaves, paging and polling, restoring notes / characters / outlines, privacy) and AI-mark validation; review and publishing (the full path from 10 chapters to a listed novel, the first-10 rule, rejection with feedback and resubmission, pending chapters locked, edits sending approved / published chapters back to draft while readers keep the published copy, withdrawing, reviewer permissions including their own novels, backup of submissions) |
| `explore` | The reader side: only listed novels of enabled authors, search / genre / author filters, paging and order, parameter validation, unlisted novels and unpublished chapters 404, the published table of contents across volumes, previous / next chapter, public covers |
| `stats` | Home page statistics: reading records progress, words and continue-reading, re-reads not double counted, one's own novel not counted, unpublished / unlisted / disabled-author chapters 404, words written counting only the author's saves (not shrinking, restores or MCP / AI writes), author counts (review, readers, notes, characters), no author block for readers or with the author area off, `days` validation, `readerCount` in explore, backup round trip |
| `levels` | Reader and author levels: a new member at 新月 0, a first read earning words / 20 plus a reading day once (re-reads and one's own novel nothing), approve / publish / listed / distinct-reader / writing-day author points, republishing counting only growth (never less), deleting a published chapter or turning the author area off keeping points, separate tracks, the author level on the public author page, explore and the novel page with no reader level exposed, backup round trip and a refused tampered `levels.json` |
| `legal` | `GET /api/legal` public (version is a date), registering without `acceptTerms` (`TERMS_NOT_ACCEPTED`, no account created) and with it (`termsVersion` on the user and `GET /api/me`), accepting the terms (signed in, `TERMS_OUTDATED` for another or no version, again is fine) |
| `ratings` | 評分: rating 1 to 5 stars (signed in, a chapter read first, never one's own novel, `INVALID_RATING` with `field`), changing and removing (also nothing), the summary on the novel page (`average`, `count`, `stars`, `myRating`, `canRate`) and on explore cards, no rater ids, only listed novels (unlisted, unknown, a disabled author's, deleted), the 評分最高 board (at least 3 ratings, highest average first, equal average and count sharing a rank, leaving the board below 3, unknown board 400, signed in only), rating values on the readers board, backup round trip and refused tampered `ratings.json` |
| `rankings` | 排行區: the reader ranking (display names, equal points sharing a rank, who reached them first ahead, the own row and rank, members without points or disabled left out, a display name equal to the username shown as no name, paging), the author ranking (pen names linked by author id, authors without a profile or with the author area off left out) and 書月榜 最多人讀 (novels by distinct readers, own reads not counted, ties sharing a rank in listing order, unlisted / disabled-author / zero-reader novels left out, only rank / novel / author name / reader count / rating in a row, paging, unknown board 400), only rank / name / level / isMe in a reader row, parameter validation and sign-in; no username field or value in the rankings, explore, the novel page, a chapter, the shelf, the home statistics, the review queue and submission, the review decision and the author's chapter review |
| `shelf` | The bookshelf: adding a novel before and after reading (progress, unread count, next chapter, order by recent activity), idempotent adds, removing; group create / rename / delete / reorder with name rules, case-insensitive uniqueness, the 50-group limit and order mismatches; moving between groups and to ungrouped, unknown or other members' groups refused, deleting a group ungrouping its novels; unlisted and unknown novels 404; shelves private to their member; deleting a novel removing its entries; a disabled author's novel staying as unavailable; `inShelf` / `shelfGroupId` on the novel detail; `shelfCount` on the detail and explore, `shelvedBy` and top-novel shelf counts in the author's stats; backup round trip and refused tampered `shelf.json` / counts |
| `comments` | 評論: the novel's and each published chapter's threads (newest first, replies oldest first under their comment, paging and its validation, `total` / `commentCount`), public names only (pen name with the author badge, display name, none for a display name equal to the username; no usernames or user ids), one-level replies in the same thread, content rules with `field`, only listed novels and published chapters (unlisted, unpublished, unknown, a disabled author's novel), signed in only, editing one's own only, deleting by the writer / the novel's author / reviewers / managers (`canDelete`) with a top-level comment taking its replies, a disabled member's comments hidden with their replies and back when enabled, the per-member rate limit (`commentsPerUser` is 8 in `integration-test/config.yaml`; refused comments not counted, `Retry-After`, no sign-out), threads deleted with their chapter and novel, backup round trip and refused tampered `comments.json` / counts |
| `mcp` | AI tokens (lifecycle, validation, the 20-token limit, ownership), isolation between authors (two assistants writing at once; every tool refused on another author's novel or ids), MCP authentication (bad, revoked, JWT, author area off, disabled account), the tool and prompt lists, planning an outline from notes with automatic layout, notes / characters / info through MCP with partial updates and conflicts, token scope and ownership, AI history and undoing a session, AI marks, backup of tokens, writing the manuscript through MCP, the review workflow through MCP (no workflow tools, pending chapters locked, revising rejected chapters) |
| `maintenance` | The maintenance lock: only managers schedule, lock, unlock and read the version (reviewers and members 403, signed out 401); a scheduled lock changes nothing; locked: members' reads and writes, register, MCP and other manager routes 503 `MAINTENANCE` with `Retry-After`, while sign-in, `GET /api/me`, the status (`locked`, `inFlight` 0), backup download and the version work; unlock; cancel and reschedule; invalid times and messages; a schedule a few seconds ahead locking itself; the lock surviving `docker compose restart`. Every test unlocks in `t.Cleanup` |
| `proxy` | The production `docker/Caddyfile` in front of the backend (Caddy serving `localhost` with its local CA): HSTS and the security headers through the trusted proxy, no HSTS when calling the backend directly, signing in and calling the API, the frontend compressed, `/mcp` passed through uncompressed, plain HTTP on the HTTPS port refused |

## Rules

- **Every feature has integration tests**: a new or changed feature or API comes with tests here covering the happy path, the permission boundaries and the error codes.
- **Keep the stack in sync with the deployment**: a config change also goes into `integration-test/config.yaml`, and a change to `docker/docker-compose.yaml` is mirrored in `integration-test/docker-compose.yaml`. The only intended differences are listed at the top of that file (image tag, host port, read-only config, a named database volume of the test project instead of the host directory (removed with the stack, so every test starts empty), a fixed test `ARTEMIS_JWT_SECRET` default instead of a required one). `integration-test/config.yaml` also sets the per-IP rate limits very high, since every suite calls from the same IP; the per-username and per-user limits keep their defaults, and the `auth` test exercises them with its own accounts. `backend.backup.maxUploadSize` is 16MiB there, so the `backup` test checks the limit with a quick upload.

## Adding a test

1. Write `gotest/<name>_test.go` (`package integrationtest`) with tests named `Test<Name>...`, using the helpers in `helpers_test.go`.
2. Add `scripts/<name>.sh` (copy an existing one and change the name).
3. Add a step for it in `.github/workflows/integration-test.yaml`.

Tests of one area share one stack, so use `UniqueName` for accounts and leave the bootstrap admin as a manager.

## CI

`.github/workflows/integration-test.yaml` builds the test image, calls every `scripts/<name>.sh` directly (a failing test does not stop the others), and finally runs `docker system prune --all --volumes --force` to leave the runner clean.
