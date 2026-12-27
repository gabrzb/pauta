# Development

## Set up

You need Go 1.27, Node 24, Docker with Compose and the [Laravel CLI](https://laravel.com/go/docs/installation). Without the CLI, `go run . <command>` runs the app's own commands, and `npm run dev` replaces `laravel dev`.

```bash
docker compose up -d      # Postgres, RustFS (private "pauta" bucket) and Mailpit
cp .env.example .env
laravel key:generate
npm install
laravel migrate
laravel dev               # app, queue worker and Vite
laravel reverb:start      # WebSockets, in another terminal
```

| Address | What is there |
| --- | --- |
| http://127.0.0.1:8000 | The app |
| http://127.0.0.1:8025 | Mailpit, where every e-mail arrives |
| http://127.0.0.1:9001 | RustFS (user `pauta`, password `pauta-secret`) |

Mention digests and the cleanup of uploads need `laravel schedule:work` too.

With Podman on SELinux, every host folder mounted into a container needs `:Z`.

## Sample data

`laravel db:seed` fills an empty database with a company, its channels, messages, groups and employees. Every account's password is `senha-forte-dev`:

- `gabriel@atlaslog.com.br` owns the workspaces;
- `carla@atlaslog.com.br` is a member;
- `superadmin@pauta.app` is the superadmin.

It is for development only. To start over, `laravel migrate:fresh` **erases the database** and runs every migration; seed it again after.

## Superadmin without the sample data

Only a superadmin creates workspaces. Sign up at `/signup`, confirm the e-mail and run:

```bash
laravel superadmin you@example.com            # --revoke takes it away
```

The account can't be in a workspace. A self-hosted server creates its superadmin in `/setup` instead.

## Test

```bash
go vet ./... && go test ./...                 # needs Postgres running
go test ./tests/feature/messaging -run Delete # one package, filtered by name
npm run check                                 # format and lint; check:fix corrects
npm run types:check
(cd client && go vet . && go test .)
```

Go tests use their own databases (`pauta_test_1` and so on), never yours.

The end-to-end tests drive a browser against their own `pauta_e2e` database, rebuilt on every run, and read e-mails from Mailpit:

```bash
npx playwright install chromium               # once
npm run test:e2e
npx playwright test e2e/chat.spec.ts          # one file
```

They build the assets with their own Reverb key. If you serve the built assets, run `npm run build` afterwards.

GitHub Actions runs all of these on every pull request to `develop` or `main` and before every release (`.github/workflows/server.yml`).

Behavior goes in a feature test under `tests/feature/<domain>`. Use end-to-end tests for whole journeys and for what only a browser shows.

## Make a change

Read [Architecture](architecture.md) first. [`AGENTS.md`](../AGENTS.md) has the code conventions, and `.agents/skills/` has a guide for each area.

A new action on a resource usually touches:

1. `routes/web.go`, for the route;
2. `handlers/<resource>`, to validate the input and answer;
3. `services/<domain>`, for the rule;
4. `policies/`, if not everyone may do it;
5. `resources/js/pages/<Domain>`, for the screen;
6. `tests/feature/<domain>`.

For a table change, run `laravel make:migration` and write a new migration. Never edit one that has shipped.

Interface text is [in three languages](#translate); code, documentation, commits and branches are in English.

The apps have their own end-to-end test, on the five platforms: see [Desktop and phone apps](apps.md#test).

## Translate

Everything Pauta says is in Portuguese, English and Spanish. A person sees the language they picked (`users.language`, or a cookie before the login), or else the platform's (`settings.language`).

On the pages, the texts are in `resources/js/lang/<language>/<area>.ts` and used as `t.<area>.<key>`. The English files set the keys: a text missing in another language fails `npm run types:check`. Only the active language is loaded, so changing it reloads the page.

On the server, write the text in English and add its translations to `lang/pt/<area>.json` and `lang/es/<area>.json`, with the English text as the key:

- `lang.T(r, "Message sent")` for what the person sees now: flash messages, denials, exports.
- `lang.In(lang.General(ctx), "general")` for what is stored and seen by everyone, like a channel's name.
- `{{.T "Accept invite"}}` in an e-mail, which goes in its recipient's language.
- Validation messages need only the translation, because `security.TranslateErrors` handles them. Laravel's own messages are in `lang/pt.json` and `lang/es.json`, with the names of the fields they mention: add a new field's name there. After upgrading Laravel, run `laravel lang:publish pt` and `laravel lang:publish es`, and translate what they add.

The apps' few warnings are in `client/lang.go`.

To add a language, copy the folder of another one in both places and `lang/<language>.json`, and add it to `lang.All`, `resources/js/lang/index.ts`, `vite.config.ts`, `client/src/main.tsx`, the `Language` type and `translations` in `client/lang.go`.

## Release

The server and the apps share one version.

1. Set `version` in `client/mygo.config.ts`.
2. In [`CHANGELOG.md`](../CHANGELOG.md), write what changed for people and put the date on the version's title.
3. Merge to `main` and push the tag:

```bash
git tag v1.2.0 && git push origin v1.2.0
```

The tag must match the version and have its section in the changelog, or the release stops there. Then the server's tests, the browser tests and the apps' tests run. If all pass, both images go to the GitHub Container Registry, for x86-64 and ARM64, and the apps go to a **draft** in this repository's [releases](https://github.com/gabrzb/pauta/releases). Read the draft and publish it.

A tag with a hyphen, such as `v1.2.0-rc.1`, rehearses everything and drafts no release. Its images are only installed by name: `./pauta update 1.2.0-rc.1`.

Set up once:

- The `pauta` and `pauta-reverb` packages must be public on GitHub, or no server can download them.
- The Android key: see [Signing](apps.md#signing).

To try the install script itself, with both images built locally:

```bash
docker build -f deploy/Dockerfile -t localhost/pauta:test .
docker build -t localhost/pauta-reverb:test deploy/reverb
deploy/test.sh
```
