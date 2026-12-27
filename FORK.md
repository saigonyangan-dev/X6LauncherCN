# X6 启动器（国内版）

Branded fork of [yetone/magpie](https://github.com/yetone/magpie) (MIT). The customer app signs in to the domestic station at `https://x6.huibuluo.com` and sends model calls to the `base_url` that station returns. `X6_CN_SITE_URL` overrides the station for a development host. The override and the bootstrap `base_url` must be `https://`, except `http://127.0.0.1`, `http://localhost`, or `http://[::1]` for local tests.

A `relayonly` build keeps its own files in `~/.config/x6-launcher-cn` (and the cache, state and log folders of that name). It does not read or import `~/.config/magpie`. Its gateway listens on `127.0.0.1:3427` unless `X6_LAUNCHER_CN_ADDR` is set. `MAGPIE_ADDR` and `RELAY_LAUNCHER_ADDR` are ignored. The provider id it writes into agents is `x6-launcher-cn`, and the preset id is `x6-cn`, so connecting or disconnecting it does not treat an upstream magpie or the international Relay Launcher as its own. `LICENSE` and the upstream copyright stay. The only place the word magpie is meant to be read is Settings › About: `Built on magpie (MIT), © yetone.`

## Customer binary

From the repository root, with Go installed:

```bash
# Linux
go build -tags 'nogui relayonly grpcnotrace' -trimpath \
  -ldflags '-s -w -X main.version=relay-dev' -o x6-launcher-cn .

# Windows
GOOS=windows GOARCH=amd64 go build -tags 'nogui relayonly grpcnotrace' -trimpath \
  -ldflags '-s -w -X main.version=relay-dev' -o x6-launcher-cn.exe .
```

`make cli` and `make build` pass `relayonly` as well. `make test` does not.

A desktop build with the window (`make build`, without `nogui`) still needs the platform webview libraries. The commands above are the terminal build.

## Domestic station

`x6-cn` is the only preset a `relayonly` build lists. Its chat, responses, Anthropic and Gemini bases are empty until login. Bootstrap returns `base_url` ending in `/v1`. The launcher derives:

| API | Base | Request |
| --- | --- | --- |
| Chat | bootstrap `base_url` | `POST <base_url>/chat/completions` |
| Responses | the same `base_url` | `POST <base_url>/responses` |
| Anthropic | the origin, without `/v1` | `POST <origin>/v1/messages` |
| Gemini | `<origin>/v1beta` | `POST <origin>/v1beta/models/<id>:generateContent` |
| Model list | bootstrap, then `GET /api/v1/client/models` | ids kept verbatim |

Anthropic's base is the host on purpose. `Provider.Base(Anthropic)` keeps a host that does not already end in `/v1` or `/v1/messages`, and the gateway joins `/v1/messages`. Messages requests also send `anthropic-version: 2023-06-01`.

Which presets the add sheet lists is compile-time:

- `-tags relayonly` (`internal/provider/relay_preset_only.go`) lists only `x6-cn`.
- Any build without that tag, including `go test`, lists `x6-cn` and every upstream preset.

The preset icon is `internal/gui/assets/icons/x6.png`. `build/check-relay-visible.mjs` fails when installer text, locale prose, or a built binary still shows magpie outside the About credit.

## Sign-in

The window signs in on the domestic Desktop Client API (`docs/x6-desktop-client-api-v1.md`):

1. `GET /api/v1/settings/public`
2. SMS: `GET /x6h/challenge`, `POST /x6h/verify` (cookie `x6h`), then `POST /api/v1/auth/sms/send` and `POST /api/v1/auth/sms/login`. Promo and invite fields are not sent. The login form draws the puzzle itself: the 300×220 image is not draggable, a press records a numbered mark, coordinates are mapped from the drawn size back to 300×220, and 获取验证码 stays disabled until verify succeeds.
3. Email: `POST /api/v1/auth/login`, then `POST /api/v1/auth/login/2fa` when the station asks for TOTP.
4. API key fallback uses public `api_base_url`, or the station's `/v1` when that field is empty.
5. `POST /api/v1/client/bootstrap` returns the device API key, `base_url`, models, and balance.

Every station request sends a stable `User-Agent` (`x6-launcher-cn/<version> (<os>)`) and `Accept-Language: zh-CN`. One cookie jar carries `x6h` from verify to SMS send. The session file `x6-session.json` is mode 0600. Access tokens stay in memory. Refresh is single-flight because the station rotates the refresh token on first use. `TOKEN_EXPIRED` refreshes once and retries. `CLIENT_DEVICE_NOT_FOUND` bootstraps again. Logout calls `POST /api/v1/client/logout` and `POST /api/v1/auth/logout`, then clears the local secrets and disconnects wired agents.

HTTP 403 with no `reason` is the captcha gate when the message is empty or names 人机验证. A backend-mode 403 has no `reason` either, and its message is left as the station wrote it. HTTP 429 keeps `Retry-After`. Business errors are identified by `reason`; auth errors use a string `code`.

## Windows package

`sh build/windows/package-relay.sh` cross-compiles the windowed app. It writes `dist/X6LauncherCN-Setup.exe` and `dist/X6LauncherCN-windows-amd64.zip` when `makensis` and `zip` are available. The program file is `X6LauncherCN.exe`. Settings stay in `%USERPROFILE%\.config\x6-launcher-cn`. Publisher is `X6`. The binaries are not signed; SmartScreen may warn. Compare the download's SHA-256 with `SHA256SUMS.txt` on the GitHub release. Published builds are the GitHub releases of [saigonyangan-dev/X6LauncherCN](https://github.com/saigonyangan-dev/X6LauncherCN/releases). The update manifest written by `cmd/relay-release` names `https://github.com/saigonyangan-dev/X6LauncherCN/releases/download/`. Packaging reads the version from `RELAY_VERSION`, a `relay-v*` tag, or `v0.1.30-relay` when the tree is untagged.

macOS packaging needs a Mac. This Linux environment cannot produce the `.app` or `.dmg`.

This build checks the signed domestic update manifest at `https://raw.githubusercontent.com/saigonyangan-dev/X6LauncherCN/relay-release/relay/update.json` and the jsDelivr mirror `https://cdn.jsdelivr.net/gh/saigonyangan-dev/X6LauncherCN@relay-release/relay/update.json`. `RELAY_UPDATE_FEED` can point at another signed manifest. The CLI `update` command and `serve` remote update never contact upstream magpie.

## Signed rules

The launcher applies a signed rules file. `caps.Refresh` tries hosts in this order, and uses a file only after the ed25519 signature matches `internal/caps/rulespub.key`:

1. GitHub, the primary URL in `internal/caps/endpoints.json`.
2. The jsDelivr mirror of the signed rules repository.
3. The last file that verified, in the settings directory.
4. The copy embedded in the binary.

A bad signature or a schema other than 1 leaves the previous document in place. Model ids from the domestic station keep their vendor prefix. Capability matching strips that prefix, a trailing `-discount` or `-default`, and a `[1m]` mark. A model the rules do not name gets a conservative fallback and does not invent reasoning levels.

## What the window says

A `relayonly` build shows X6 启动器（国内版） on the window, the tray tooltip and menu, the header, and the page. The config folder it shows is `~/.config/x6-launcher-cn`. Settings › About starts with X6 启动器（国内版） and the line `Built on magpie (MIT), © yetone.`
