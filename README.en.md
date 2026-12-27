<p align="center"><img src="docs/hero.png" alt="X6 启动器（国内版）. Sign in to the domestic station and use X6 models in local agents." width="1200"></p>

<p align="right"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<div align="center">

Connect the coding apps already installed on this computer to one [X6 domestic station](https://x6.huibuluo.com) account.

Sign in once, then click Connect on each app. Requests go through the local gateway at `127.0.0.1:3427`.

</div>

## Build

This repository is the domestic launcher, [saigonyangan-dev/X6LauncherCN](https://github.com/saigonyangan-dev/X6LauncherCN). Release files are on [Releases](https://github.com/saigonyangan-dev/X6LauncherCN/releases). `sh build/windows/package-relay.sh` writes the Windows installer and zip under `dist/`. The Linux command-line build is:

```bash
go build -tags 'nogui relayonly grpcnotrace' -trimpath -o x6-launcher-cn .
```

The macOS `.app` and `.dmg` have to be packaged on a Mac with `sh build/darwin/package-relay.sh`. A local build is not code-signed. Published Windows binaries are unsigned as well, so SmartScreen may warn. Download `SHA256SUMS.txt` from [Releases](https://github.com/saigonyangan-dev/X6LauncherCN/releases) and compare with `Get-FileHash .\\X6LauncherCN-Setup.exe -Algorithm SHA256` or `certutil -hashfile X6LauncherCN-Setup.exe SHA256`.

The default station is `https://x6.huibuluo.com`. `X6_CN_SITE_URL` overrides it for a development host and must be `https://`, except `http://127.0.0.1`, `http://localhost`, or `http://[::1]` for local tests. The model gateway comes from the `base_url` bootstrap returns, which is checked the same way.

This build checks the signed domestic update manifest on the `relay-release` branch (`relay/update.json`, plus the jsDelivr mirror). `RELAY_UPDATE_FEED` can point at another signed manifest.

## Sign in

The window signs in directly:

1. Phone and SMS code. Finish the captcha, then request the code. A new number is registered. This launcher does not ask for an invite or promo code.
2. Email and password. If the account has two-factor authentication, enter the 6-digit authenticator code.
3. If you cannot sign in, paste an API key. The gateway comes from the public `api_base_url`.

After sign-in the launcher claims a device API key and stores the model list. Model ids stay exactly as the station returns them, for example `zhipu/glm-5.4-discount`.

## Main window

The v0.1.24d main window. Connected apps open directly; installed ones connect with one click; missing ones link to their vendor's download page.

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="X6 启动器（国内版） 0.1.24d Simplified Chinese main window"> | <img src="docs/relay/main-en.png" width="420" alt="X6 启动器（国内版） 0.1.24d English main window"> |

## How to

1. Open X6 启动器（国内版） and sign in to the domestic station with a phone number, email, or API key.
2. Install the coding apps you want first. Under Not installed, **Download** opens the vendor's own page.
3. Click **Connect** on an app under Installed, not connected. It points that app's config at the local gateway `127.0.0.1:3427`, and from then on the app uses the domestic-station account you signed in with.
5. If the app is running when you connect it, the launcher ends it and opens it again (a CLI gets a new terminal); a session in progress is interrupted. Click **Open** on a connected app. If its config was changed elsewhere, the button becomes **Reconnect**.

Closing the window does not quit. On Windows it goes to the tray; on macOS to the menu bar icon, and minimize goes to the Dock. Quit is in the tray or menu.

## Apps you can connect

The main window groups apps as Connected / Installed, not connected / Not installed. Every card says **CLI** or **Desktop app**; apps whose CLI and desktop app share one config are marked **CLI · Desktop app**, count as installed when either is present, and one Connect covers both.

Every card connects in one click except Cherry Studio, which opens its own import link and does not write its database.

| App | Type | Where it is found | What Connect does |
| --- | --- | --- | --- |
| Codex | CLI · Desktop app | Desktop: Codex from the Microsoft Store on Windows; `ChatGPT.app` or `Codex.app` (`com.openai.codex`) on macOS. CLI: `codex` on `PATH`. | Writes `~/.codex/config.toml`, shared by both. One card when the desktop app is installed. |
| Claude | Desktop app | Windows: Claude from the Microsoft Store / MSIX. macOS: `Claude.app`. | Points Claude Desktop at the local gateway. |
| Claude Code | CLI | `claude` on `PATH`. | Writes `~/.claude/settings.json`. |
| Hermes Agent | CLI · Desktop app | `hermes` on `PATH`. | Writes Hermes's config, shared by the CLI and desktop app. |
| Pi | CLI | `pi` on `PATH`. | Writes Pi's model config. |
| Antigravity | Desktop app | Windows: the per-user install. macOS: `Antigravity.app`. | Points its gateway address at this computer. |
| WorkBuddy | Desktop app | macOS: `WorkBuddy.app` (`com.tencent.workbuddy.mac`). Windows: the data folder `~/.workbuddy` (or `WORKBUDDY_CONFIG_DIR`). | Writes its model list; requests go through the local gateway. |
| DeepSeek Harness | CLI · Desktop app | Windows: the per-user install. macOS: `DeepSeek Harness.app`. | Writes its routes, Chat Completions by default. |
| Gemini CLI | CLI | Gemini CLI on `PATH`. | Writes `~/.gemini/settings.json`. |
| Kimi Code | CLI · Desktop app | Kimi Code on `PATH`. | Writes `~/.kimi/config.toml`. |
| OpenCode | CLI · Desktop app | OpenCode on `PATH`. | Writes `opencode.json` (usually `~/.config/opencode/`). |
| Cherry Studio | Desktop app | Always shown. On macOS, `Cherry Studio.app`. | **Does not write its database.** Opens `cherrystudio://providers/api-keys`. |
| Grok Build CLI | CLI | `grok` in `~/.grok/bin` or on `PATH`. Not the Grok chat app. A config with no program does not count as connected. | Writes `~/.grok/config.toml`. |
| ZCode | Desktop app | Windows: `%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`. macOS: `ZCode.app`. | Writes `~/.zcode/v2/config.json` and `provider_config.json`. |
| Cline | CLI | `cline` on `PATH`, data folder `~/.cline`. | Writes `~/.cline/data/settings/providers.json` and `models.json`. |
| Qoder CLI | CLI | The Qoder command on `PATH`, or `~/.qoder`. | Writes `~/.qoder/settings.json`. |
| Qoder CN CLI | CLI | The `qoderclicn` command. A `~/.qoder-cn` folder alone does not count as installed. | Writes `~/.qoder-cn/settings.json`. |
| Qwen Code | CLI | `qwen` on `PATH`. | Writes `~/.qwen/settings.json`. |
| Droid | CLI · Desktop app | `droid` on `PATH` (Factory). | Writes `~/.factory/settings.json`. |

Opened from the Finder or the Dock, the Mac app also reads the login shell's `PATH`, so a CLI installed with Homebrew or npm is still found.

## Language

When the system language is any `zh-*`, the window is Chinese: `zh-TW`, `zh-HK` and `zh-Hant` are Traditional, other Chinese tags Simplified. Every other system language is English. Settings → Language can set **Follow system**, **简体中文**, **繁體中文** or **English**.

## Where files live

| | Windows | macOS |
| --- | --- | --- |
| Settings | `%USERPROFILE%\.config\x6-launcher-cn` | `~/.config/x6-launcher-cn` |
| Log | `%LOCALAPPDATA%\x6-launcher-cn\logs` | `~/Library/Logs/x6-launcher-cn` |
| Gateway | `127.0.0.1:3427` | `127.0.0.1:3427` |

Capability rules are signed. A file that verifies takes effect at once, with no reinstall. The program checks the signed domestic update manifest; a manifest that does not verify is not installed.

---

Built on magpie (MIT), © yetone.

Capability rules include ZCode (Apache-2.0), © Z.ai.
