# Deployment

## Configuration

Local runs read [`config.yaml`](../config.yaml); the Docker image uses [`docker/config.yaml`](../docker/config.yaml). Keep both in sync with `web/backend/config/config.go`.

| Key | Meaning |
| - | - |
| `backend.username` / `backend.password` | Initial platform manager, created on the first start only. Changing them later does not touch the existing account; change its password from the Settings page. |
| `backend.port` | Port serving both the API and the frontend (default 8888) |
| `backend.jwt.secret` / `backend.jwt.expiresIn` | Signing secret and lifetime of sign-in tokens. **Change the secret before deploying.** |
| `backend.db.type` / `backend.db.path` | Database (`bbolt`) and its file |
| `backend.frontendFilePath` | Directory of the built frontend |
| `logger.level` | Log level |

## Docker image

```bash
make docker   # builds alonza0314/artemis:latest
```

## Docker Compose

1. Check the config

    Modify the settings at `./docker/config.yaml`, e.g. the initial platform manager account:

    ```yaml
    username: "admin"
    password: "0000"
    ```

    It is created on the first start only; change its password from the Settings page afterwards.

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
