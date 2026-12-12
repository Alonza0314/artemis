# Artemis 書月閣

![Artemis](./assets/artemis-en.png)

Artemis (書月閣) is a web app for writing novels. Authors organize and write their stories in the browser.

It is a Go (gin) backend serving a React (Vite, TypeScript) frontend from a single binary.

## Develop Environment

| DevOpts | Version |
| - | - |
| OS | Ubuntu 25.04 |
| go | 1.26.2 |
| nodejs | v22.23.3 |
| yarn | 1.22.22 |

## Make

| Type | Command |
| - | - |
| Make all | `make` |
| Backend | `make backend` |
| Frontend | `make frontend` |
| Run | `make run` |
| Tidy | `make tidy` |
| Lint | `make lint` |
| Generate frontend openapi | `make openapi` |
| Docker image | `make docker` |
| Clean (build + db) | `make clean` |

`make` builds the backend binary and the frontend resources under the `build` directory.

## Execute

Setup the configuration file: [config.yaml](./config.yaml)

And run:

```bash
make run
```

## Install - Docker Compose

1. Check the config

    Modify the settings at `./docker/config.yaml`, e.g. the default login credential:

    ```yaml
    username: "admin"
    password: "0000"
    ```

    For other settings, make sure the change is reflected in `docker-compose.yaml` too.

2. Up the compose

    ```bash
    cd docker
    docker compose up -d
    ```

    The default db is stored at `/var/lib/artemis/db`, mounted in the compose file.

3. Down the compose

    ```bash
    docker compose down
    ```

## Theme

A light theme: warm paper on a mint desk, with teal for the brand.

| Token | Color | Use |
| - | - | - |
| `--artemis-background` | `#E6F5F3` | light mint, page background |
| `--artemis-primary` | `#1BA396` | teal, wordmark, icon, indicators |
| `--artemis-moon` | `#29B3A1` | crescent-moon teal, focus and highlights |
| `--artemis-paper` | `#F1F0EE` | warm white, paper surfaces |

`#1BA396` is only 3.1:1 on white, so small text and button fills use the deeper `--color-accent-strong` (`#14857A`) to stay readable.

All design tokens live in [`web/frontend/src/index.css`](./web/frontend/src/index.css); components use the tokens, never raw colors. The source artwork is in [`assets/`](./assets), web-sized copies are in `web/frontend/public/`.

## Languages

The UI follows the browser's language (`navigator.languages`), falling back to English; the switcher in the sidebar and on the login page overrides it and is remembered.

| Locale | Dictionary |
| - | - |
| English (default) | [`web/frontend/src/i18n/locales/en.ts`](./web/frontend/src/i18n/locales/en.ts) |
| 繁體中文 | [`web/frontend/src/i18n/locales/zh-TW.ts`](./web/frontend/src/i18n/locales/zh-TW.ts) |

To add a language, copy `en.ts`, translate it, and register it in `web/frontend/src/i18n/locales.ts`. Any `zh-*` browser currently gets 繁體中文.

## Develop Steps

`web/openapi.yaml` is the single source of truth for the API.

1. Add or change the paths and schemas in `web/openapi.yaml`.
2. Run `make openapi` to regenerate the typescript client in `web/frontend/src/api` (never edit it by hand).
3. Implement the routes in the backend (`web/backend/internal/api_xxx.go` + `processor`).
4. Call them from the frontend through `api` in `web/frontend/src/apiClient.ts`.
5. Go to make!

For frontend development with hot reload, run the backend (`make backend && make run`) and then `yarn dev` in `web/frontend`: Vite proxies `/api` to `http://localhost:8888`, or to `VITE_DEV_API_TARGET` if set.

See [CLAUDE.md](./CLAUDE.md) for the project conventions.
