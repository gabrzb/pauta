# Self-hosting

One server runs everything: the app, WebSockets, Postgres, files and HTTPS.

## What you need

- A Linux server (x86-64 or ARM64) with [Docker Engine](https://docs.docker.com/engine/install/) and Compose v2.
- A domain pointing to it, with ports 80 and 443 free.
- An SMTP server that takes STARTTLS, usually on port 587. Port 465 doesn't work.

## Install

```bash
mkdir pauta && cd pauta
docker run --rm ghcr.io/gabrzb/pauta cat deploy/pauta > pauta && chmod +x pauta
./pauta install
```

The script asks for the domain, writes the passwords to `.env`, starts the services and prints a link to `/setup`. The browser takes over from there:

1. the superadmin's account;
2. the mail server, tested before it is saved;
3. the code sent to the superadmin's e-mail;
4. a login key, which gets you in when e-mail is down, so keep it somewhere safe;
5. the platform's name and logo, and the first workspace.

Until that ends, whoever has the link gets in as the superadmin. Don't share it. Opening it again picks up where you stopped.

Keep a copy of `.env` as well. Without its `APP_KEY`, the saved mail password and authenticators can't be read.

## Commands

Run them in the folder of the install.

| Command | What it does |
| --- | --- |
| `./pauta install` | Installs, or starts again what stopped. It never changes existing passwords |
| `./pauta backup` | Saves the database, files and passwords to `backups/`. Files are unavailable for a few seconds |
| `./pauta restore <file>` | Replaces the current data with a backup's, here or on a new server |
| `./pauta update [version]` | Backs up and updates. If the new version doesn't start, it shows how to go back |

## Back up

Backups stay on the same server and hold its passwords, so keep a copy somewhere else and safe. Nothing runs them on a schedule. To do it every night at 3, add a line like this with `crontab -e`:

```cron
0 3 * * * /srv/pauta/pauta backup
```

Old backups are never deleted, so clear them out from time to time.

## Move to another server

1. Run `./pauta backup` on the old server and copy the file to the new one.
2. Point the domain to the new server.
3. Get the script there, as in [Install](#install), and run `./pauta restore <file>` in place of `install`.

The backup brings its own `.env`, so the domain and passwords stay the same.

## What runs

| Service | Role |
| --- | --- |
| `caddy` | HTTPS, and the only one with open ports |
| `app` | The site |
| `worker` | The queue: new messages on everyone's screen, e-mails, avatars, file cleanup |
| `scheduler` | Mention digests and the removal of abandoned uploads |
| `reverb` | WebSockets |
| `postgres` | Data |
| `rustfs` | Files |

`migrate` and `rustfs-bucket` run once at each start and exit.

To change a setting, such as [Google login](configuration.md#google-login), edit `.env` and run `./pauta install` again. Don't edit `compose.yml` or `Caddyfile`: `install` and `update` replace them.

## When something goes wrong

Start with the logs:

```bash
docker compose ps
docker compose logs --tail 100 app worker
```

### The page has no HTTPS or doesn't open

Check that the domain points to the server and that ports 80 and 443 are reachable from the internet. `docker compose logs caddy` shows why a certificate wasn't issued.

### Nobody receives e-mails

`docker compose logs worker` shows the mail server's answer, and `docker compose exec app ./app queue:failed` lists what wasn't sent.

A superadmin with a login key or authenticator can still get in and fix the server under **E-mail**. Without one, put a working server in `.env`:

```ini
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=user
MAIL_PASSWORD=secret
MAIL_FROM_ADDRESS=chat@example.com
```

Then apply it and drop the one saved in the panel:

```bash
./pauta install
docker compose exec app ./app mail:reset
```

### New messages only show after a reload

The WebSocket isn't connecting. See `docker compose logs reverb`. If another proxy sits in front of the server, it has to allow WebSockets.

### An update didn't start

The script prints the exact `./pauta restore` command that brings back the previous version and its data.
