# Novels

Authors write novels in the author area (**作者區 → 我的作品**, `/works`). A novel is created with just a title; everything else is filled in later. Only its author can see or edit it: to anyone else (including other authors) it does not exist (`NOVEL_NOT_FOUND`).

Each novel has a workspace with four tabs:

| Tab | Path | What it is |
| - | - | - |
| 資訊 Info | `/works/:novelId/info` | Title, synopsis, genres, tags, status; deleting the novel |
| 隨筆 Notes | `/works/:novelId/notes` | Free-form Markdown notes for ideas before outlining |
| 大綱 Outline | `/works/:novelId/outline` | The node canvas for the world and the timelines |
| 角色 Characters | `/works/:novelId/characters` | The novel's character database |

## Info

| Field | Rules |
| - | - |
| 書名 Title | Required, 1–100 characters |
| 簡介 Synopsis | At most 2000 characters |
| 分類 Genres | At most 5, from the same list as the author profile |
| 標籤 Tags | At most 10, each 1–20 characters, no duplicates (ignoring case) |
| 狀態 Status | 草稿 draft, 連載中 serializing, 已完結 completed, 暫停 hiatus |

Deleting a novel deletes its notes, characters and outline with it.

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

## API

All under `/api/me/novels`, for authors only (`NOT_AUTHOR` otherwise):

| Endpoint | Description |
| - | - |
| `GET`, `POST /api/me/novels` | List my novels (most recently updated first), create one with a title |
| `GET`, `PUT`, `DELETE /api/me/novels/{novelId}` | Read, update the info, delete |
| `GET`, `POST /api/me/novels/{novelId}/characters` | List, add characters |
| `PUT`, `DELETE /api/me/novels/{novelId}/characters/{characterId}` | Update, delete a character |
| `GET`, `POST /api/me/novels/{novelId}/notes` | List notes (without content), add one |
| `GET`, `PUT`, `DELETE /api/me/novels/{novelId}/notes/{noteId}` | Read, replace (`version` must match), delete a note |
| `GET`, `PUT /api/me/novels/{novelId}/outline` | Read, replace the outline (`version` must match) |

Validation errors (`INVALID_NOVEL`, `INVALID_NOTE`, `INVALID_CHARACTER`, `INVALID_OUTLINE`) name the bad `field`. See [`web/openapi.yaml`](../web/openapi.yaml) for every rule.
