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

Build the image and push it to Docker Hub (on a build machine, not the server):

```bash
make docker                          # builds alonza0314/artemis:latest
docker push alonza0314/artemis:latest
```

Servers only pull it (`docker compose pull`), so they need no source checkout.

The build records its version (`git describe`), commit and build time, shown on the 版本更新 page (`GET /api/version`).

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

    The default db is stored at `/var/lib/artemis/db`, mounted in the compose file (`db.path: "./db/artemis.db"` in `docker/config.yaml` is inside that volume), so the data, and a [maintenance lock](./maintenance.md), survive a new container.

3. Down the compose

    ```bash
    docker compose down
    ```

## 版本更新（滾動更新）流程

Roll out a new version with the [maintenance lock](./maintenance.md), so nobody changes anything while the container is replaced. The same steps, with copy buttons, are on **平台管理 → 版本更新** (`/admin/maintenance`).

1. **排定或立即鎖定**: on the 版本更新 page, schedule a lock time (members see a notice until then) or lock now.
2. **等到「鎖定完成」**: the state goes from 鎖定中… (requests that started before the lock are finishing) to 鎖定完成.
3. **下載備份**: the page's download button (or 備份與還原) still works while locked.
4. **Deploy**, on the server, in the folder of `docker-compose.yaml`, once the new image has been pushed to Docker Hub:

    ```bash
    docker compose pull
    docker compose up -d
    ```

    `docker compose pull` fetches the new `alonza0314/artemis` image from Docker Hub; `docker compose up -d` replaces the container and keeps the database volume. The server needs no source checkout or build.
5. **重新整理此頁，確認版本已更新**: the running version (version, commit, build time, server start) must be the new one.
6. **解除鎖定**: members' pages come back by themselves, and edits they made during the lock are saved.

**The lock persists across restarts and must be lifted by hand.** It is stored in the database, so the new container starts locked; if you skip step 6, the platform stays locked. The lock can be lifted early at any time (解除鎖定 / 取消排程).

There is no Docker health check: `GET /api/maintenance` answers 200 even while locked, so a locked platform would count as healthy anyway.
