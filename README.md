# Pauta

Workspace-based work chat: channels, direct messages, threads, search and files, with administration of people, groups and access profiles (RBAC). Includes code-based access for field teams, who join without a corporate e-mail.

## Stack

- [Laravel Go](https://laravel.com/go) (Go 1.27+) with Inertia, React, TypeScript and Tailwind
- PostgreSQL
- S3-compatible object storage: MinIO in development, AWS S3 in production (only `.env` changes)
- Reverb (WebSockets) for real time

## Running locally

```bash
docker compose up -d      # Postgres, MinIO (private "pauta" bucket) and Mailpit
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

A superadmin creates each workspace at `/superadmin` and invites its admin by e-mail, but can't get into any workspace. The account can't be in one already, so use a separate e-mail from the one you chat with. In production, run it (`./app superadmin you@example.com`) right after the first deploy: until then nobody can create a workspace.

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

Local dashboards: MinIO at http://127.0.0.1:9001 (user `pauta`, password `pauta-secret`) and Mailpit at http://127.0.0.1:8025. E-mails (verification codes, password reset) arrive in Mailpit.

With Podman on SELinux, every host folder mounted into a container needs `:Z`.

The app runs at http://127.0.0.1:8000.

## Tests

```bash
go test ./...
npm run check
```

## Files on AWS S3

Attachments and photos live in a private bucket. The browser uploads straight to it through a signed URL, and every download goes through the app, which checks access and redirects to a 5-minute link. The code doesn't know whether the bucket is MinIO or AWS: only `.env` and the bucket's settings change.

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
