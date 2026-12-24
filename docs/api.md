# API

What a server offers to the desktop and phone apps.

The API is small on purpose. The apps open the server's own site in a window, so login, conversations and administration are web pages, not endpoints. **There is no JSON API to read or send messages**, and there are no API tokens.

## Endpoints

The base path is `/api/v1`. Responses are JSON, and no login is needed.

### `GET /api/v1/server`

Says that this address is a Pauta server. An app calls it before connecting, so a mistyped address isn't opened as if it were the company's.

```bash
curl https://chat.example.com/api/v1/server
```

```json
{ "product": "pauta" }
```

Accept the server only when `product` is `pauta`. Ignore fields you don't know: new ones may be added.

### Errors

Every error has a `message`:

```json
{ "message": "Not Found" }
```

| Status | When |
| --- | --- |
| `404` | The endpoint doesn't exist |
| `405` | The method isn't accepted. `Allow` lists those that are |
| `429` | More than 60 requests in a minute. Wait the seconds in `Retry-After` |

`X-RateLimit-Limit` and `X-RateLimit-Remaining` come with every answer from `/server`.

## What an app does

These are not API endpoints, but the apps depend on them. [`client/`](apps.md) is the reference.

### Connect

1. Take the address the person typed, adding `https://` when it has no scheme. Accept plain `http` only for `localhost` and `127.0.0.1`.
2. Call `/api/v1/server`, following redirects. Keep the scheme and host of the final address.
3. Open that address in the web view and remember it.

### Identify itself

Add `PautaApp` to the web view's user agent. The site then shows **Trocar de servidor** (change server) on the login page and adapts how links and files open.

### Handle addresses

| Address | What the app does |
| --- | --- |
| `/connect` on the server | Shows its own connect screen. The site has no such page |
| `/w/{workspace}/files/{id}` on the server | Downloads the file, as below |
| Anything else on the server | Opens it in the window |
| Any other site | Opens it in the system's browser |

### Download a file

`GET /w/{workspace}/files/{id}` uses the session cookies of the web view.

| Answer | Meaning |
| --- | --- |
| `302` to the storage | A signed link, valid for 5 minutes. Download it without sending the cookies |
| `302` to `/login` | The session ended |
| `404` | The file doesn't exist, or the person may not see it |

Don't follow the redirect automatically, or the login page may be saved as if it were the file. On phones, `#share` at the end of the address asks for the system's share sheet instead of saving.

## Change the API

Installed apps are updated on their own time, so an old one may talk to a new server.

- Never remove `/api/v1/server` or change what `product` says.
- Adding fields or endpoints is fine. A change that breaks an app needs a new version of the path, with `v1` still working.
- Routes go in `routes/api.go`. One that needs no login also goes in the list in `tests/feature/security/routes_test.go`, which fails without it.
- Describe every new endpoint here.
