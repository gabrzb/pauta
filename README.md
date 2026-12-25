# Pauta

Workspace-based work chat: channels, direct messages, threads, search and files, with administration of people, groups and access profiles (RBAC). Field teams join with an access code sent to their e-mail, without a corporate account.

You run it on your own server. The same site is also a desktop and phone app.

## Documentation

| Read this | To |
| --- | --- |
| [User guide](docs/user-guide.md) | Use the chat every day |
| [Administration](docs/administration.md) | Run a workspace, or the whole platform as a superadmin |
| [Self-hosting](docs/self-hosting.md) | Install, back up, restore and update a server |
| [Configuration](docs/configuration.md) | Set the environment variables, e-mail, Google login and AWS S3 |
| [Development](docs/development.md) | Run it on your machine, test it and release it |
| [Architecture](docs/architecture.md) | Understand how the code is organized and why |
| [Desktop and phone apps](docs/apps.md) | Build and run the app in `client/` |
| [API](docs/api.md) | See what the server offers to the apps |

## Get the apps

Download Pauta for Windows, macOS, Linux and Android from [pauta-releases](https://github.com/gabrzb/pauta-releases/releases/latest). [`CHANGELOG.md`](CHANGELOG.md) tells what each version brings.

## Install on a server

You need a Linux server with Docker, a domain pointing to it and an SMTP server.

```bash
mkdir pauta && cd pauta
docker run --rm ghcr.io/gabrzb/pauta cat deploy/pauta > pauta && chmod +x pauta
./pauta install
```

The details are in [Self-hosting](docs/self-hosting.md).

## Run locally

You need Go 1.27, Node 24, Docker with Compose and the [Laravel CLI](https://laravel.com/go/docs/installation).

```bash
docker compose up -d      # Postgres, RustFS and Mailpit
cp .env.example .env
laravel key:generate
npm install
laravel migrate
laravel db:seed           # optional: a sample company to try
laravel dev               # app, queue worker and Vite
laravel reverb:start      # WebSockets, in another terminal
```

Open http://127.0.0.1:8000 and log in as `gabriel@atlaslog.com.br` with `senha-forte-dev`. The login code arrives in Mailpit, at http://127.0.0.1:8025. [Development](docs/development.md) covers the rest.

## Stack

- [Laravel for Go](https://laravel.com/go) with Inertia, React, TypeScript and Tailwind
- PostgreSQL for data, sessions, cache and the queue
- S3-compatible storage: RustFS by default, or AWS S3
- Reverb (WebSockets) for real time
- [MyGo](https://github.com/egoist/mygo) for the desktop and phone apps

## License

[Apache License 2.0](LICENSE)
