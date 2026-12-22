# Theme

A calm, neutral interface: white surfaces on a light cool gray, thin borders instead of shadows, and the brand teal as a sparing accent (the primary action, active navigation, links, focus rings and data highlights).

All design tokens live in [`web/frontend/src/index.css`](../web/frontend/src/index.css); components use the tokens, never raw colors.

| Token | Value | Use |
| - | - | - |
| `--color-bg` | `#F6F7F7` | app background |
| `--color-surface` | `#FFFFFF` | cards, sidebar, inputs |
| `--color-surface-raised` | `#FAFBFB` | table heads, footers, inset areas |
| `--color-border` / `-strong` | `#E3E6E6` / `#D0D5D5` | borders and dividers / input borders |
| `--color-text` / `-muted` / `-subtle` | `#111B1A` / `#55605F` / `#68716F` | text, all at least 4.5:1 on the background |
| `--color-accent` | `#14857A` | primary buttons, bars, indicators (white text on it is 4.5:1) |
| `--color-accent-stronger` | `#117A70` | accent text and links |
| `--color-accent-soft` | `#E9F3F1` | selected states only (active nav item) |

Status colors come in `-strong` (text), `-soft` (fill) and `-border` triples: success, danger, warning, info and the AI violet. Radii are 6 / 8 / 12px (`--radius-sm/md/lg`); only popovers, menus, toasts and modals get a shadow (`--shadow-md`, `--shadow-lg`). Spacing follows a 4px grid (`--space-1` ... `--space-10`, `--page-padding`, `--card-padding`), controls are 36px (`--control-md`) or 30px (`--control-sm`) high.

## Brand colors

| Token | Color | Use |
| - | - | - |
| `--artemis-background` | `#E6F5F3` | light mint of the key visual |
| `--artemis-primary` | `#1BA396` | teal wordmark and icon |
| `--artemis-moon` | `#29B3A1` | crescent-moon teal |
| `--artemis-paper` | `#F1F0EE` | warm white book pages |

They belong to the logo and artwork (the login brand panel, cover placeholders); the UI uses the tokens above. The outline canvas keeps the earlier mint look through [`outline-legacy-theme.module.css`](../web/frontend/src/page/novel/outline-legacy-theme.module.css).

## Reading backgrounds

The chapter page offers five more papers (米黃, 護眼綠, 淺灰, 粉紅, 夜間, see [Explore and reading](./novel.md#explore-and-reading)). Each is a set of the same tokens (`--color-bg`, `--color-page`, `--color-surface`, borders, text, and the accent text where needed) in `index.css` under `main:has([data-reading-theme=...])`, so components keep using `var(--color-*)` and need no theme code. Every text color is at least 4.5:1 on that paper.

## Fonts

The UI uses one sans (`--font-sans`): Inter for Latin, then PingFang TC, Noto Sans TC or the system font for Chinese. Inter, Noto Sans TC (variable fonts) and Lato (the outline canvas) are self-hosted from `@fontsource` packages imported in `web/frontend/src/main.tsx`; never link a font from a third-party host (the CSP allows fonts from the site only). The manuscript and the reading pages use the serif `--font-reading`. Scale: page title 24px/600, section title 15px/600, body 14px, small 12-13px (`--text-xs` ... `--text-3xl`).

## Icons

Icons come from [`lucide-react`](https://lucide.dev) (ISC license), drawn through `components/icon/Icon` at 16px with a 1.75 stroke. They are decorative (`aria-hidden`); a text label or `aria-label` always goes with them.

The one exception is Google's "G" mark on the Google sign-in buttons (`components/googleButton/GoogleButton`), drawn in Google's own colours as its sign-in branding asks.

## Artwork

The source artwork is in [`assets/`](../assets):

| File | Use |
| - | - |
| `artemis-en.png` | Key visual with the English wordmark |
| `artemis-zh.png` | Key visual with the Chinese wordmark (書月閣) |
| `artemis-favicon.png` | Square app icon |

Web-sized copies (favicons, app icon, the key visual without the wordmark) are in `web/frontend/public/`.
