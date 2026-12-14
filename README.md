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
