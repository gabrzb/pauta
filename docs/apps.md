# Desktop and phone apps

`client/` is one [MyGo](https://github.com/egoist/mygo) app for Linux, Windows, macOS, iOS and Android.

Its only screen asks for the server's address. From there its window shows that server's own site, so a change to the site reaches the apps without a new version of them. The Go code adds what a browser would: files, downloads, links, notifications and an offline screen.

## Run

```bash
(cd client && npx mygo doctor)   # what this machine still needs
npm run client                   # opens the app and follows your changes
npm run client:android           # same, on a phone connected by USB
npm run client:ios               # same, on the iOS simulator
```

To use it with the local server, connect to `http://127.0.0.1:8000`. Any other address must be https, so a phone needs a server with a real domain.

## Build

```bash
npm run client:build                              # for this system
npm run client:build -- -platform linux/amd64     # for another
```

The packages go to `client/build`.

| Built for | Needs |
| --- | --- |
| Linux, Windows | Any system. Running it on Linux takes WebKitGTK 6 (`sudo dnf install webkitgtk6.0` on Fedora) |
| macOS | Any system for the app; a Mac to make the `.dmg`, sign and notarize |
| Android | The SDK, the NDK and a JDK, on any system |
| iOS | A Mac with Xcode, and an Apple developer account for devices and the App Store |

GitHub Actions also builds all five when a push changes the app or the frontend (`.github/workflows/apps.yml`). The packages stay on the run's page for 14 days.

## How it works

| File | What it does |
| --- | --- |
| `client/src/app.tsx` | The connect screen |
| `client/main.go` | The window: decides what opens inside, in the browser or as a download |
| `client/site.go` | Checks and remembers the address, downloads files, takes files dropped on Linux |

- Before connecting, the app asks `GET /api/v1/server` and only accepts a server that answers as Pauta. [API](api.md) describes that route and everything else an app relies on.
- Links to other sites open in the browser.
- The site knows it is inside the app by the `PautaApp` suffix in the user agent.
- When the server can't be reached, the app goes back to its own screen and offers to try again.
