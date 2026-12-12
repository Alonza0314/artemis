# Development

## Environment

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

`make` builds the backend binary and the frontend resources under the `build` directory. `make run` starts `./build/artemis -c config.yaml`, serving both the API (under `/api`) and the frontend on `backend.port` (default 8888).

## Tests and lint

```bash
cd web/backend && go test ./...   # backend tests
make lint                         # backend lint (golangci-lint)
cd web/frontend && yarn build     # type-check and build the frontend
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

## Frontend hot reload

Run the backend (`make backend && make run`), then `yarn dev` in `web/frontend`: Vite proxies `/api` to `http://localhost:8888`, or to `VITE_DEV_API_TARGET` if set.

See [CLAUDE.md](../CLAUDE.md) for the project conventions.
