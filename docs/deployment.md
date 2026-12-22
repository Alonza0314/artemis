# Deployment

## Configuration

Local runs read [`config.yaml`](../config.yaml); the Docker image uses [`docker/config.yaml`](../docker/config.yaml). Keep both (and `integration-test/config.yaml`) in sync with `web/backend/config/config.go`.

| Key | Meaning |
| - | - |
| `backend.username` / `backend.password` | Initial platform manager, created on the first start only. Changing them later does not touch the existing account; change its password from the Settings page. The server logs a `SECURITY` warning on every start while the account still signs in with this password. |
| `backend.port` | Port serving both the API and the frontend (default 8888) |
| `backend.jwt.secret` / `backend.jwt.expiresIn` / `backend.jwt.refreshExpiresIn` | Signing secret, lifetime of access tokens (short, default configs 15m) and of refresh tokens (default 720h: a session ends after 30 days without use; see [Security](./security.md#sessions-and-csrf)). The environment variable **`ARTEMIS_JWT_SECRET` overrides the secret**; the server refuses to start with an empty, default or placeholder secret, or one shorter than 32 bytes (see [Security](./security.md#jwt-secret)). `docker/config.yaml` leaves it empty, so Docker needs the variable. |
| `backend.trustedProxies` | Reverse proxies (IPs / CIDRs) whose `X-Forwarded-For` / `X-Forwarded-Proto` are believed, for the client IP of the rate limits and for HSTS. Default: none. Set it when running behind a proxy (see [Security](./security.md#reverse-proxy-and-https)). |
| `backend.rateLimit.*` | Sign-in, registration, password change and `/mcp` rate limits; missing values take the defaults (see [Security](./security.md#rate-limits)). |
| `backend.google.clientId` / `clientSecret` / `redirectUrl` | Google sign-in, off while `clientId` is empty. The environment variables `ARTEMIS_GOOGLE_CLIENT_ID`, `ARTEMIS_GOOGLE_CLIENT_SECRET` and `ARTEMIS_GOOGLE_REDIRECT_URL` override them; Docker Compose sets the redirect URL from `ARTEMIS_DOMAIN`. See [Accounts](./accounts.md#setting-it-up). (`issuer` is for the integration tests only.) |
| `backend.backup.maxUploadSize` / `backend.backup.maxUncompressedSize` | Largest restore upload (default `4GiB`) and the zip-bomb limit of restores (default `16GiB`); see [Backup](./backup.md#limits) |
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

The stack is two containers: **Caddy** on ports 80 and 443 (HTTPS, see [HTTPS](#https)) and the **backend**, which only Caddy reaches over the compose network (no host port).

1. Set the JWT secret and the domain

    The container refuses to start without a real signing secret, and `docker-compose.yaml` refuses to start without `ARTEMIS_JWT_SECRET` and `ARTEMIS_DOMAIN`. Keep them in a `.env` file next to `docker-compose.yaml` (compose reads it by itself; keep it out of git and readable only by the deploying user):

    ```bash
    cd docker
    echo "ARTEMIS_JWT_SECRET=$(openssl rand -base64 48)" > .env
    echo "ARTEMIS_DOMAIN=artemis.example.com" >> .env
    chmod 600 .env
    ```

    Or export them in the shell that runs `docker compose`. Keep the same secret across deploys: a new one signs everyone out. Since compose reads the variable for every command, `docker compose pull` / `down` need it too (the `.env` file takes care of that).

2. Check the config

    Modify the settings at `./docker/config.yaml`, e.g. the initial platform manager account:

    ```yaml
    username: "admin"
    password: "0000"
    ```

    It is created on the first start only; **sign in and change its password from the Settings page right away** (at least 8 characters). Until then the server logs a `SECURITY` warning on every start.

    `backend.trustedProxies` already names Caddy (`172.30.250.10`, its fixed address in `docker-compose.yaml`); change both together if the compose network `172.30.250.0/24` overlaps another network on the host.

    For other settings, make sure the change is reflected in `docker-compose.yaml` too.

3. Up the compose

    ```bash
    cd docker
    docker compose up -d
    ```

    The default db is stored at `/var/lib/artemis/db`, mounted in the compose file (`db.path: "./db/artemis.db"` in `docker/config.yaml` is inside that volume), so the data, and a [maintenance lock](./maintenance.md), survive a new container.

    Then open `https://<ARTEMIS_DOMAIN>`. The first start takes a few seconds while Caddy gets the certificate (`docker compose logs caddy`).

4. Down the compose

    ```bash
    docker compose down
    ```

### Logs

Both services write their logs to docker's `json-file` driver, capped at 5 files of 10 MB per container (`x-logging` in `docker/docker-compose.yaml`), so they can't fill the disk. `docker compose logs [-f] artemis` / `caddy` shows the recent ones; older lines are dropped. The cap applies to containers created with it: after updating the compose file, `docker compose up -d` recreates them. Ship the logs elsewhere (a logging driver or a collector) if you need to keep them longer.

## HTTPS

Caddy (`docker/Caddyfile`) gets a free certificate from Let's Encrypt for `ARTEMIS_DOMAIN`, renews it before it expires and redirects HTTP to HTTPS. Nothing to run by hand, but before the first `docker compose up -d`:

- **DNS:** an `A` record (and `AAAA` for IPv6) of the domain points at the host's public IP. Check it with `getent hosts artemis.example.com`.
- **Ports 80 and 443** are reachable from the internet: open them in the host firewall and any network firewall in front of it. Let's Encrypt checks the domain over port 80 (or 443); if they are blocked, no certificate is issued and `docker compose logs caddy` shows the error.
- **Keep the `caddy_data` volume.** It holds the certificate and the account key; without it Caddy asks for a new certificate on every start and can hit Let's Encrypt's rate limits (5 certificates for the same domain per week).

Caddy passes the client IP and the scheme on in `X-Forwarded-For` / `X-Forwarded-Proto` (it replaces whatever the client sent), and the backend believes them only from Caddy's address in `trustedProxies`. So the rate limits see each visitor's own IP and the backend sends HSTS. Responses are compressed (zstd / gzip) except `/mcp`. Authors connect their AI to `https://<ARTEMIS_DOMAIN>/mcp`.

To use another proxy (nginx, Cloudflare) instead, see [Security](./security.md#reverse-proxy-and-https).

## Backups from the command line

The download on **平台管理 → 備份與還原** works while the server runs. To back up or restore without the web page (a backup larger than `backend.backup.maxUploadSize`, a cron job, a restore onto a new server), run the binary's `backup` / `restore` commands in a one-off container with the server stopped (the database can be open in one process only), in the folder of `docker-compose.yaml`:

```bash
mkdir -p backups
docker compose stop artemis
docker compose run --rm -v "$PWD/backups:/backups" artemis ./artemis -c config.yaml backup /backups/
# or: ... ./artemis -c config.yaml restore /backups/artemis-backup-20260101-000000.zip
docker compose start artemis
```

`docker compose run` uses the same image, config and database volume as the service, without its ports. It needs `ARTEMIS_JWT_SECRET` like every compose command (`docker/.env`). Files written into `backups/` belong to root with mode 0600. Details: [Backup](./backup.md#command-line-backup-and-restore).

Downloads and uploads of backups pass through a temporary file in the container's `/tmp`: leave room for one backup there.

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
