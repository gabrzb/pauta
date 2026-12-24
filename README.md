# Pauta

Workspace-based work chat: channels, direct messages, threads, search and files, with administration of people, groups and access profiles (RBAC). Includes code-based access for field teams, who join without a corporate e-mail.

## Stack

- [Laravel Go](https://laravel.com/go) (Go 1.27+) with Inertia, React, TypeScript and Tailwind
- PostgreSQL
- S3-compatible object storage: RustFS by default, or AWS S3 (only `.env` changes)
- Reverb (WebSockets) for real time

## Running locally

```bash
docker compose up -d      # Postgres, RustFS (private "pauta" bucket) and Mailpit
cp .env.example .env
laravel key:generate
npm install
laravel migrate
laravel dev               # app, queue worker and Vite
laravel reverb:start      # WebSockets, in another terminal
```

### Superadmin

Only a superadmin creates workspaces, and only this command makes one. Sign up at `/signup`, confirm the e-mail, then run:

```bash
laravel superadmin you@example.com            # --revoke takes it away
```

A superadmin creates each workspace at `/superadmin` and invites its admin by e-mail, but can't get into any workspace. The account can't be in one already, so use a separate e-mail from the one you chat with. A [self-hosted](#self-hosting) server creates it in `/setup` instead.

The panel also sets the platform's name, logo, limits and mail server, which then replaces the `MAIL_*` host in `.env` while `MAIL_MAILER=smtp`. Logging in on a new browser takes a code by e-mail, so if that server stops working, go back to the one in `.env`:

```bash
laravel mail:reset
```

End-to-end tests (Playwright) run against their own `pauta_e2e` database, rebuilt on every run, and read e-mails from Mailpit:

```bash
docker compose up -d
npx playwright install chromium   # once
npm run test:e2e
```

Local dashboards: RustFS at http://127.0.0.1:9001 (user `pauta`, password `pauta-secret`) and Mailpit at http://127.0.0.1:8025. E-mails (verification codes, password reset) arrive in Mailpit.

With Podman on SELinux, every host folder mounted into a container needs `:Z`.

The app runs at http://127.0.0.1:8000.

## Tests

```bash
go test ./...
npm run check
```

## Self-hosting

One server runs everything: the app, WebSockets, Postgres, files and HTTPS. It needs:

- a Linux server (x86-64 or ARM64) with [Docker Engine](https://docs.docker.com/engine/install/) and Compose v2;
- a domain pointing to it, with ports 80 and 443 free;
- an SMTP server that takes STARTTLS, usually on port 587. Port 465 doesn't work.

```bash
mkdir pauta && cd pauta
docker run --rm ghcr.io/gabrzb/pauta cat deploy/pauta > pauta && chmod +x pauta
./pauta install
```

It asks for the domain and prints a link to `/setup`, where the browser takes over: the superadmin's account, e-mail, a login key, the name and logo, and the first workspace. Until that ends, whoever has the link gets in as the superadmin.

| Command | What it does |
| --- | --- |
| `./pauta install` | Installs, or starts again what stopped. It never changes existing passwords |
| `./pauta backup` | Saves the database, files and passwords to `backups/`. Files are unavailable for a few seconds |
| `./pauta restore <file>` | Replaces the current data with a backup's, here or on a new server |
| `./pauta update [version]` | Backs up and updates. If the new version doesn't start, it shows how to go back |

Backups stay on the same server and hold its passwords, so keep a copy somewhere else and safe. Nothing runs them on a schedule.

### Releasing

Pushing a tag such as `v1.2.0` tests, builds and publishes both images to the GitHub Container Registry, for x86-64 and ARM64. After the first release, make the `pauta` and `pauta-reverb` packages public on GitHub, or no server can download them. A tag with a hyphen, such as `v1.2.0-rc.1`, is only installed by name: `./pauta update 1.2.0-rc.1`.

To try the script itself, with both images built locally:

```bash
docker build -f deploy/Dockerfile -t localhost/pauta:test .
docker build -t localhost/pauta-reverb:test deploy/reverb
deploy/test.sh
```

## Desktop and phone apps

`client/` is one [MyGo](https://github.com/egoist/mygo) app for Linux, Windows, macOS, iOS and Android. Its only screen asks for the server's address; from there its window shows that server's own site, so a change to the site reaches the apps without a new version of them. The Go code adds what a browser would: files, downloads, links, notifications and an offline screen.

```bash
cd client && npx mygo doctor   # what this machine still needs
npm run client                 # opens the app and follows your changes
npm run client:android         # same, on a phone connected by USB
npm run client:ios             # same, on the iOS simulator
npm run client:build           # packages it into client/build
```

| Built for | Needs |
| --- | --- |
| Linux, Windows | Any system. Running it on Linux takes WebKitGTK 6 (`sudo dnf install webkitgtk6.0` on Fedora) |
| macOS | Any system for the app; a Mac to make the `.dmg`, sign and notarize |
| Android | The SDK, the NDK and a JDK, on any system |
| iOS | A Mac with Xcode, and an Apple developer account for devices and the App Store |

To use it with the local server, connect to `http://127.0.0.1:8000`: any other address must be https, so a phone needs a server with a real domain.

## Files on AWS S3

Attachments and photos live in a private bucket. The browser uploads straight to it through a signed URL, and every download goes through the app, which checks access and redirects to a 5-minute link. The code doesn't know whether the bucket is RustFS or AWS: only `.env` and the bucket's settings change.

1. **`.env`:** leave `AWS_ENDPOINT` empty and turn path-style off.

   ```ini
   FILESYSTEM_DISK=s3
   AWS_ENDPOINT=
   AWS_USE_PATH_STYLE_ENDPOINT=false
   AWS_BUCKET=pauta-producao
   AWS_DEFAULT_REGION=sa-east-1
   # Leave the keys out on EC2/ECS: the instance role's credentials are found on their own.
   AWS_ACCESS_KEY_ID=
   AWS_SECRET_ACCESS_KEY=
   ```

2. **Bucket:** block all public access and turn versioning on.
3. **CORS:** the browser's `PUT` comes from the app's origin.

   ```json
   [
       {
           "AllowedOrigins": ["https://pauta.example.com"],
           "AllowedMethods": ["PUT"],
           "AllowedHeaders": ["*"],
           "MaxAgeSeconds": 3000
       }
   ]
   ```

4. **Minimal IAM policy** for the app's role or user. `HeadObject` is covered by `s3:GetObject`; `s3:ListBucket` makes S3 answer 404, not 403, when the app checks an upload that never arrived.

   ```json
   {
       "Version": "2012-10-17",
       "Statement": [
           {
               "Effect": "Allow",
               "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
               "Resource": ["arn:aws:s3:::pauta-producao/workspaces/*", "arn:aws:s3:::pauta-producao/avatars/*"]
           },
           {
               "Effect": "Allow",
               "Action": "s3:ListBucket",
               "Resource": "arn:aws:s3:::pauta-producao",
               "Condition": { "StringLike": { "s3:prefix": ["workspaces/*"] } }
           }
       ]
   }
   ```

The scheduler deletes uploads that no message took within 24 hours, so run `schedule:work` (or `schedule:run` every minute) next to the queue worker.
