# Development

## Environment

| DevOpts | Version |
| - | - |
| OS | Ubuntu 25.04 |
| go | 1.26.2 |
| nodejs | v22.23.3 |
| pnpm | 12.30.1 (through corepack, pinned by `packageManager` in `web/frontend/package.json`) |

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

`make` builds the backend binary and the frontend resources under the `build` directory. `make run` starts `./build/artemis -c config.yaml`, serving both the API (under `/api`) and the frontend on `backend.port` (default 8888).

## Tests and lint

```bash
cd web/backend && go test ./...   # backend tests
make lint                         # backend lint (golangci-lint)
cd web/frontend && pnpm build     # type-check and build the frontend
cd web/frontend && pnpm lint      # frontend lint (eslint)
cd integration-test && ./test.sh build all   # integration tests against the docker image
```

See [Integration tests](./integration-test.md).

## Adding an API

[`web/openapi.yaml`](../web/openapi.yaml) is the single source of truth for the API.

1. Add or change the paths and schemas in `web/openapi.yaml`.
2. Run `make openapi` to regenerate the typescript client in `web/frontend/src/api` (never edit it by hand).
3. Implement the routes in the backend (`web/backend/internal/api_xxx.go` + `processor`).
4. Call them from the frontend through `api` in `web/frontend/src/apiClient.ts`.
5. Go to make!

## Frontend dependencies

The frontend uses pnpm, run through corepack at the version pinned by `packageManager` in `web/frontend/package.json` (corepack checks its checksum). Once per machine: `corepack enable pnpm`.

| Task | Command (in `web/frontend`) |
| - | - |
| Install exactly what is locked | `pnpm install --frozen-lockfile` (what `make`, the Dockerfile and CI run) |
| Add / upgrade a dependency | `pnpm add <name>@<version>` (`-D` for build tools), then commit `package.json` and `pnpm-lock.yaml` together |
| Why is a package here | `pnpm why <name>` |

**TypeScript 7 next to TypeScript 6.** TypeScript 7 has no JavaScript API yet, which typescript-eslint needs, so `package.json` installs both through npm aliases, as the [TypeScript 7 announcement](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/#running-side-by-side-with-typescript-60) recommends: `@typescript/native` is TypeScript 7 and gives the `tsc` that `pnpm build` runs, while `typescript` is `@typescript/typescript6` (the TypeScript 6 API, with a `tsc6` command) for ESLint and editors. Upgrade TypeScript through `@typescript/native`; once typescript-eslint supports TypeScript 7, point `typescript` back at TypeScript 7 and drop the alias.

`node_modules` is strict: code can only import packages listed in `package.json`, so a package used directly must be added even if something else already pulls it in. Settings live in `web/frontend/pnpm-workspace.yaml`; see [security](./security.md#frontend-dependencies) for why they are set.

## Frontend hot reload

Run the backend (`make backend && make run`), then `pnpm dev` in `web/frontend`: Vite proxies `/api` to `http://localhost:8888`, or to `VITE_DEV_API_TARGET` if set.

See [CLAUDE.md](../CLAUDE.md) for the project conventions.
