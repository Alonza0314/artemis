# Theme

A light theme: warm paper on a mint desk, with teal for the brand.

| Token | Color | Use |
| - | - | - |
| `--artemis-background` | `#E6F5F3` | light mint, page background |
| `--artemis-primary` | `#1BA396` | teal, wordmark, icon, indicators |
| `--artemis-moon` | `#29B3A1` | crescent-moon teal, focus and highlights |
| `--artemis-paper` | `#F1F0EE` | warm white, paper surfaces |

`#1BA396` is only 3.1:1 on white, so small text and button fills use the deeper `--color-accent-strong` (`#14857A`) to stay readable.

All design tokens live in [`web/frontend/src/index.css`](../web/frontend/src/index.css); components use the tokens, never raw colors.

## Fonts

Headings and the wordmark use Lato, body text uses Inter, and Chinese falls back to PingFang TC, Microsoft JhengHei or Noto Sans TC (loaded from Google Fonts in `web/frontend/index.html`).

## Artwork

The source artwork is in [`assets/`](../assets):

| File | Use |
| - | - |
| `artemis-en.png` | Key visual with the English wordmark |
| `artemis-zh.png` | Key visual with the Chinese wordmark (書月閣) |
| `artemis-favicon.png` | Square app icon |

Web-sized copies (favicons, app icon, the key visual without the wordmark) are in `web/frontend/public/`.
