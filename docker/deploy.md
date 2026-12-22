# Deploy

Run every command in the `docker/` folder.

## Prerequisites

- The domain's A record points at the host's public IP.
- Ports 80 and 443 on the host are reachable from the internet.
- Docker and Docker Compose are installed.

## First deploy

1. Create `.env`:

    ```bash
    echo "ARTEMIS_JWT_SECRET=$(openssl rand -base64 48)" > .env
    echo "ARTEMIS_DOMAIN={YOUR DOMAIN}" >> .env
    chmod 600 .env
    ```

2. Set the initial platform manager in `config.yaml` (`backend.username` / `backend.password`).

3. Start:

    ```bash
    docker compose pull
    docker compose up -d
    docker compose logs -f caddy   # done when it logs "certificate obtained successfully"
    ```

4. Open `https://<YOUR DOMAIN>`, sign in as the initial manager and change its password in Settings.

5. Optional, Google sign-in: create a Google OAuth client (Web application) with the redirect URI `https://<YOUR DOMAIN>/api/auth/google/callback` (see [docs/accounts.md](../docs/accounts.md#setting-it-up)), then:

    ```bash
    echo "ARTEMIS_GOOGLE_CLIENT_ID={CLIENT ID}" >> .env
    echo "ARTEMIS_GOOGLE_CLIENT_SECRET={CLIENT SECRET}" >> .env
    docker compose up -d
    ```

## Update

1. Lock the platform on **平台管理 → 版本更新** and wait for 鎖定完成.
2. Download a backup.
3. Update:

    ```bash
    docker compose pull
    docker compose up -d
    ```

4. Reload the 版本更新 page and check the version is the new one.
5. Unlock.

## Backup and restore (command line)

```bash
mkdir -p backups
docker compose stop artemis
docker compose run --rm -v "$PWD/backups:/backups" artemis ./artemis -c config.yaml backup /backups/
# restore: ... ./artemis -c config.yaml restore /backups/<file>.zip
docker compose start artemis
```

## Stop

```bash
docker compose down
```

## Notes

- Never commit `.env`. Changing `ARTEMIS_JWT_SECRET` signs everyone out.
- Don't delete the `caddy_data` volume (it holds the certificate).
- The database is on the host at `/var/lib/artemis/db`.
- Container logs are capped at 5 × 10 MB each (`docker compose logs` shows the recent ones).
