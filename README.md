# Pauta

Workspace-based work chat: channels, direct messages, threads, search and files, with administration of people, groups and access profiles (RBAC). Field teams join with an access code sent to their e-mail, without a corporate account.

You run it on your own server. The same site is also a desktop and phone app.

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/channel-dark.webp"><img src="docs/images/channel-light.webp" alt="A channel with pinned messages, reactions, a code block and a thread open on the side" width="100%"></picture>

## Screens

The interface is in Brazilian Portuguese. These screens show the sample company that `laravel db:seed` creates.

### On the phone

<p align="center">
  <picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/phone-home-dark.webp"><img src="docs/images/phone-home-light.webp" alt="Channels and direct messages on a phone" width="300"></picture>
  &nbsp;&nbsp;
  <picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/phone-channel-dark.webp"><img src="docs/images/phone-channel-light.webp" alt="A channel on a phone" width="300"></picture>
</p>

### Search

Press <kbd>Ctrl</kbd> <kbd>K</kbd> to find messages, files, people and channels, and filter by person, place, date or type.

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/search-dark.webp"><img src="docs/images/search-light.webp" alt="Search results over a channel, with the filters above them" width="100%"></picture>

### Access profiles

Each profile sets what its people can do, from field teams that only send messages to administrators.

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/roles-dark.webp"><img src="docs/images/roles-light.webp" alt="The access profile for field teams, with a switch for each permission" width="100%"></picture>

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

Download Pauta for Windows, macOS, Linux and Android from the [latest release](https://github.com/gabrzb/pauta/releases/latest). [`CHANGELOG.md`](CHANGELOG.md) tells what each version brings.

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
