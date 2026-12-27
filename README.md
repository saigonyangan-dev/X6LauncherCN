<p align="center"><img src="docs/hero.png" alt="X6 启动器（国内版）. 登录国内站，在本地 Agent 里使用 X6 模型。" width="1200"></p>

<p align="right"><strong>简体中文</strong> · <a href="README.en.md">English</a></p>

<div align="center">

把这台电脑上已经装好的编程应用，接到 [X6 国内站](https://x6.huibuluo.com) 账户。

点一次登录，再对每个应用点一次连接。请求走本机网关 `127.0.0.1:3427`。

</div>

## 构建

这个仓库是国内版启动器，地址是 [saigonyangan-dev/X6LauncherCN](https://github.com/saigonyangan-dev/X6LauncherCN)。发行文件在 [Releases](https://github.com/saigonyangan-dev/X6LauncherCN/releases)。Windows 安装包和便携包用 `sh build/windows/package-relay.sh` 生成，产物在 `dist/`。Linux 命令行：

```bash
go build -tags 'nogui relayonly grpcnotrace' -trimpath -o x6-launcher-cn .
```

macOS 的 `.app` 和 `.dmg` 要在 Mac 上用 `sh build/darwin/package-relay.sh` 打包。本机构建的程序没有代码签名。Windows 安装包和便携包目前也没有代码签名，首次运行时 SmartScreen 可能会警告。请从 [Releases](https://github.com/saigonyangan-dev/X6LauncherCN/releases) 下载 `SHA256SUMS.txt`，用 `Get-FileHash .\\X6LauncherCN-Setup.exe -Algorithm SHA256`（或 `certutil -hashfile X6LauncherCN-Setup.exe SHA256`）核对。

站点默认是 `https://x6.huibuluo.com`。开发站用 `X6_CN_SITE_URL` 覆盖，必须是 `https://`；仅本机测试可用 `http://127.0.0.1`、`http://localhost` 或 `http://[::1]`。网关地址以登录后 bootstrap 返回的 `base_url` 为准，不写死，同样要求 https（本机回环除外）。

本版本检查已签名的国内更新清单（`relay-release` 分支上的 `relay/update.json`，以及 jsDelivr 镜像）。`RELAY_UPDATE_FEED` 可以改指向另一份已签名清单。

## 登录

窗口里可以直接登录，不用打开浏览器：

1. 手机号短信。先完成人机验证，再获取验证码。新手机号会自动注册。这里不收集邀请码或优惠码。
2. 邮箱和密码。若账户开了二次验证，再填验证器里的 6 位码。
3. 无法登录时，可以粘贴已有的 API Key。网关地址来自站点公开设置里的 `api_base_url`。

登录成功后，启动器为这台设备领取一把 API Key，并把模型列表写入本机。模型 id 保持站点返回的原样，例如 `zhipu/glm-5.4-discount`。

## 主界面

v0.1.24d 的主窗口。已连接的应用直接打开；已安装的点连接；没安装的给出厂商下载页。

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="X6 启动器（国内版） 0.1.24d 简体中文主窗口"> | <img src="docs/relay/main-en.png" width="420" alt="X6 启动器（国内版） 0.1.24d English main window"> |

## 怎么用

1. 打开 X6 启动器（国内版），用手机号、邮箱或 API Key 登录国内站。
2. 先装好要用的编程应用。主界面「未安装」里的应用，点 **下载** 会打开厂商自己的页面。
3. 对「已安装，未连接」里的应用点 **连接**。它把该应用的配置指到本机网关 `127.0.0.1:3427`，之后这个应用用的是你登录的国内站账户。
5. 连接时如果该应用正开着，启动器会直接结束它再重新打开（命令行会开一个新终端），正在进行的对话会被中断。已连接的应用点 **打开**。配置若在别处被改过，按钮变成 **重新接入**。

关掉窗口不会退出。Windows 上关闭收到托盘；macOS 上关闭收到菜单栏图标，最小化进程序坞。退出在托盘或菜单里。

## 一键连接的应用

主界面按「已连接 / 已安装，未连接 / 未安装」分组。每张卡标明 **CLI** 或 **桌面应用**；CLI 和桌面端共用同一份配置的，标 **CLI · 桌面应用通用**，装了任何一端都算已安装，连接一次两端都生效。

除 Cherry Studio 外每一张都能一键连接：Cherry Studio 打开的是它自己的导入链接，不写数据库。

| 应用 | 类型 | 在哪里能找到 | 点「连接」之后 |
| --- | --- | --- | --- |
| Codex | CLI · 桌面应用通用 | 桌面版：Windows 微软商店里的 Codex；macOS `ChatGPT.app` 或 `Codex.app`（`com.openai.codex`）。命令行：PATH 上的 `codex`。 | 写入 `~/.codex/config.toml`，两端共用。装了桌面版时只显示一张卡。 |
| Claude | 桌面应用 | Windows：微软商店 / MSIX 里的 Claude。macOS：`Claude.app`。 | 把 Claude 桌面版接到本机网关。 |
| Claude Code | CLI | PATH 上的 `claude`。 | 写入 `~/.claude/settings.json`。 |
| Hermes Agent | CLI · 桌面应用通用 | PATH 上的 `hermes`。 | 写入 Hermes 的配置，CLI 与桌面端共用。 |
| Pi | CLI | PATH 上的 `pi`。 | 写入 Pi 的模型配置。 |
| Antigravity | 桌面应用 | Windows：用户目录下的安装。macOS：`Antigravity.app`。 | 把网关地址改到本机。 |
| WorkBuddy | 桌面应用 | macOS：`WorkBuddy.app`（`com.tencent.workbuddy.mac`）。Windows：数据文件夹 `~/.workbuddy`（或 `WORKBUDDY_CONFIG_DIR`）。 | 写入模型列表，请求走本机网关。 |
| DeepSeek Harness | CLI · 桌面应用通用 | Windows：用户安装目录。macOS：`DeepSeek Harness.app`。 | 写入它的路由，默认走 Chat Completions。 |
| Gemini CLI | CLI | PATH 上的 Gemini CLI。 | 写入 `~/.gemini/settings.json`。 |
| Kimi Code | CLI · 桌面应用通用 | PATH 上的 Kimi Code。 | 写入 `~/.kimi/config.toml`。 |
| OpenCode | CLI · 桌面应用通用 | PATH 上的 OpenCode。 | 写入 `opencode.json`（常见位置 `~/.config/opencode/`）。 |
| Cherry Studio | 桌面应用 | 一直显示。macOS 上是 `Cherry Studio.app`。 | **不写数据库。** 打开导入链接 `cherrystudio://providers/api-keys`。 |
| Grok Build CLI | CLI | `~/.grok/bin` 里的 `grok`，或 PATH 上的这个命令。不是 Grok 聊天应用。只有配置、没有程序时不算已连接。 | 写入 `~/.grok/config.toml`。 |
| ZCode | 桌面应用 | Windows：`%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`。macOS：`ZCode.app`。 | 写入 `~/.zcode/v2/config.json` 和 `provider_config.json`。 |
| Cline | CLI | PATH 上的 `cline`，数据目录 `~/.cline`。 | 写入 `~/.cline/data/settings/providers.json` 和 `models.json`。 |
| Qoder CLI | CLI | PATH 上的 Qoder 命令，或 `~/.qoder`。 | 写入 `~/.qoder/settings.json`。 |
| Qoder CN CLI | CLI | `qoderclicn` 命令。只有 `~/.qoder-cn` 文件夹不算已安装。 | 写入 `~/.qoder-cn/settings.json`。 |
| Qwen Code | CLI | PATH 上的 `qwen`。 | 写入 `~/.qwen/settings.json`。 |
| Droid | CLI · 桌面应用通用 | PATH 上的 `droid`（Factory）。 | 写入 `~/.factory/settings.json`。 |

从访达或程序坞打开时，macOS 会再读一次登录 shell 的 PATH，所以 Homebrew 或 npm 装的命令行也能被找到。

## 语言

系统语言是任意 `zh-*` 时，窗口用中文：`zh-TW`、`zh-HK`、`zh-Hant` 用繁体，其他中文用简体。其余系统语言用英文。设置 → 语言 可以改成 **跟随系统**、**简体中文**、**繁體中文** 或 **English**。

## 文件放在哪

| | Windows | macOS |
| --- | --- | --- |
| 设置 | `%USERPROFILE%\.config\x6-launcher-cn` | `~/.config/x6-launcher-cn` |
| 日志 | `%LOCALAPPDATA%\x6-launcher-cn\logs` | `~/Library/Logs/x6-launcher-cn` |
| 网关 | `127.0.0.1:3427` | `127.0.0.1:3427` |

能力规则带签名。校验通过后新规则立即生效，不用重装。程序会检查已签名的国内更新清单；校验失败的清单不会安装。

---

Built on magpie (MIT), © yetone.

能力规则包含 ZCode（Apache-2.0），© Z.ai。
