# AI assistant (MCP)

Authors can connect their own AI agent (Claude Code, Claude Desktop, Cursor, or any client that speaks the [Model Context Protocol](https://modelcontextprotocol.io)) to Artemis. The AI then works on their novels as an **assistant**: it reads the notes (隨筆), plans the outline, builds the character database, drafts and revises chapters, refines the novel info and writes notes, so the author can concentrate on the story they want to tell.

The author area has a page for it: **作者區 → AI 協作（MCP）** (`/author/mcp`), with a step-by-step guide, the connection settings for each client, and the token management.

## Connecting

1. **Create a token** on the page: a name, which novels it may work on (all of them, which also allows creating novels, or selected ones), and when it expires. The secret (`artm_...`) is shown only once.
2. **Add the server to your AI client.** The endpoint is `<your Artemis URL>/mcp` (Streamable HTTP transport) with the header `Authorization: Bearer artm_...`. For example, Claude Code:

   ```bash
   claude mcp add --transport http artemis https://artemis.example.com/mcp --header "Authorization: Bearer artm_..."
   ```

   The page has ready-to-copy settings for Claude Code, Claude Desktop (through `mcp-remote`) and Cursor.
3. **Ask for help**, e.g. 「讀《書名》的所有隨筆，幫我規劃大綱」. The prompts below show up as slash commands in most clients.

Use HTTPS when Artemis is reached over a network you do not fully trust: the token is sent with every request.

## What the assistant can do

| Area | Tools |
| - | - |
| Novels | `list_novels`, `get_novel_overview` (info, notes, characters and outline stats in one call), `create_novel` (tokens for all novels only), `update_novel` |
| Manuscript | `get_manuscript`, `get_chapter`, `create_volume`, `update_volume`, `delete_volume` (empty volumes only), `create_chapter`, `update_chapter`, `delete_chapter`, `reorder_manuscript` |
| Notes | `list_notes`, `get_note`, `create_note`, `update_note`, `delete_note` |
| Characters | `list_characters`, `get_character`, `create_characters` (several at once), `update_character`, `delete_character` |
| Outline | `get_outline`, `apply_outline_changes` |

| Prompt | What it asks the AI to do |
| - | - |
| `plan_outline_from_notes` | Read the notes and lay out the outline: main events on the timeline, side plots as branches, places and rules as world nodes |
| `build_characters_from_notes` | Build the character database from the notes |
| `draft_chapter` | Write a draft of one chapter from the outline, notes, characters and earlier chapters (the author decides when to submit it for review) |
| `revise_from_review` | Revise the chapters a reviewer rejected, following the reviewer's feedback (`review.feedback`), for the author to submit again |
| `check_consistency` | Look for contradictions between the notes, the outline and the characters and write the findings into a new note |

Chapters follow the [review workflow](./novel.md#review-and-publishing) like in the app: `get_chapter` shows a chapter's status and the reviewer's feedback, `update_chapter` has no status (only the workflow sets it), a chapter waiting for review is locked (`CHAPTER_IN_REVIEW`, with a hint that the author can withdraw the submission), and changing an approved or published chapter makes it a draft that needs a new review (readers keep the published version meanwhile).

Updates are partial: fields left out keep their value. The same rules apply as in the app (lengths, at most 5 genres, the node limits, ...), and a validation error tells the AI which field is wrong.

`apply_outline_changes` edits the outline in one batch, all or nothing: add, update and remove nodes and lines. New nodes get a `ref` that later operations in the same batch can use, so "add ten events and connect them as a timeline" is one call. Nodes without a position are laid out automatically (the timeline left to right, branches below it, world nodes above, character nodes in a column). Like every outline save it carries the version it is based on, so it never overwrites what the author changed in the meantime (`OUTLINE_CONFLICT`); notes work the same way (`NOTE_CONFLICT`).

## What it can never do

The assistant only works inside the novels of the token's owner: every tool runs as that author, and another author's novels, and their volumes, chapters, notes and characters, do not exist for it (`NOVEL_NOT_FOUND`, `CHAPTER_NOT_FOUND`, ...), even when several authors' assistants are connected at the same time. It cannot submit chapters for review, withdraw a submission, review or publish (that is the author's and the reviewers' decision), and it cannot touch the account (password, settings, the author area switch), the author profile or pen name, the cover, platform administration or backups, create or revoke tokens, or delete a whole novel. A token stops working at once when it is revoked or expires, when the author area is turned off, or when the account is disabled.

## Staying in control

- **History**: every change, by the author or the AI, is recorded in the novel's **紀錄** tab with who made it (and through which token). Any change can be undone (「還原到這次修改之前」), and everything one AI session did can be undone at once. See [Novels → History](./novel.md#history).
- **AI marks**: what the AI created or changed carries an **AI** mark (volumes, chapters, notes, characters, outline nodes, the novel info) until the author edits it or marks it seen; the workspace header counts them.
- **Live updates**: an open workspace notices AI changes within seconds and reloads what is shown, or offers to reload when the author has unsaved edits.

## API

| Endpoint | Description |
| - | - |
| `GET`, `POST /api/me/ai-tokens` | List my tokens (without secrets), create one (the secret is in this answer only) |
| `DELETE /api/me/ai-tokens/{tokenId}` | Revoke a token |
| `POST /mcp` | The MCP endpoint (Streamable HTTP), authenticated with `Authorization: Bearer artm_...` |

While a platform manager has locked the platform for a version update, `/mcp` answers HTTP 503 with `{"code": "MAINTENANCE", ...}` before the token is checked: AI clients get a clear "platform under maintenance" error and should retry later (see [Maintenance lock](./maintenance.md#mcp)). A scheduled lock changes nothing until it starts.

An IP that sends too many rejected tokens (401; default 30 per 15 minutes, `backend.rateLimit.mcpFailuresPerIP`) gets HTTP 429 `TOO_MANY_REQUESTS` with `Retry-After` before its token is even looked up (see [Security](./security.md#rate-limits)). Valid tokens are never limited. Changing the account password or 登出所有裝置 does not revoke AI tokens; revoke those here.

Tokens are author-only (`NOT_AUTHOR` otherwise). At most 20 per account (`AI_TOKEN_LIMIT`); validation errors are `INVALID_AI_TOKEN` with the bad `field`. Only a SHA-256 hash of each secret is stored. See [`web/openapi.yaml`](../web/openapi.yaml).
