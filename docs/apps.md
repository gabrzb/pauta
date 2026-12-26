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

## Test

`client/e2e` uses the app as a person would, against a real server: it connects, logs in, exchanges messages with someone else, sends and downloads a file, reopens the app and takes the server away. The same test runs on the five platforms.

```bash
E2E_SEED=1 E2E_LISTEN_PORT=8002 e2e/serve.sh      # the server, in another terminal
cd client
GOFLAGS=-tags=e2e npx mygo build -debug -o build-e2e -platform linux/amd64
PAUTA_APP=$PWD/build-e2e/linux-amd64/pauta go test -tags e2e -count=1 -run TestJourney ./e2e
```

For a phone, build for `android/amd64` or `ios/simulator`, start the emulator or simulator, set `PAUTA_PLATFORM` to `android` or `ios` and `PAUTA_APP` to the `.apk` or `.app`. The Android run **erases the app's data** on that device. On macOS and Windows the test uses your own Pauta settings, so run it there only on a machine without the app.

The `e2e` tag adds MyGo's automation, which lets another program control the app. Never ship a build that has it.

GitHub Actions runs this on every pull request to `develop` or `main` and before every release (`.github/workflows/apps.yml`). It also installs the final package and checks that it opens, except on iOS, where an unsigned app can't be installed. The packages stay on the run's page for 14 days.

## Signing

| System | Today | What is missing |
| --- | --- | --- |
| Android | Signed with Pauta's own key | Nothing |
| Windows | Not signed: SmartScreen warns | A code signing certificate |
| macOS | Not signed: the first opening takes an extra step | An Apple developer account |
| iOS | Tested, not released | An Apple developer account |

The Android key is in the `ANDROID_KEYSTORE` (base64) and `ANDROID_KEYSTORE_PASSWORD` secrets. Only the `sign` job reads them, and only on a tag: every other build, on GitHub or on your machine, is signed with a debug key and can't update an installed release. **Keep a copy outside GitHub.** Without this key, nobody who installed the app can update it.

For the Play Store, upload this same key when Play App Signing asks for one, instead of letting Google create another. Otherwise the store can't update an app installed from the APK. The identifier `app.pauta.client` can't change after the first release either.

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
