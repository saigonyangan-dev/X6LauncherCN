#!/bin/sh
# Windows customer build of X6 启动器（国内版）: GUI exe (WebView2, no cgo, so
# it cross-compiles), an NSIS installer, and a portable zip.
# Run from anywhere:  sh build/windows/package-relay.sh
set -eu
cd "$(dirname "$0")/../.."

mkdir -p dist/relay
boot=build/windows/MicrosoftEdgeWebview2Setup.exe
if [ ! -s "$boot" ]; then
  curl -fsSL -L --retry 2 -o "$boot" "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
fi
python3 - << 'PY'
from pathlib import Path
p = Path("build/windows/MicrosoftEdgeWebview2Setup.exe")
b = p.read_bytes()
if b[:2] != b"MZ" or len(b) < 100_000:
    raise SystemExit(f"WebView2 bootstrapper is not usable ({len(b)} bytes)")
print(f"WebView2 bootstrapper bytes {len(b)}")
PY
cp "$boot" internal/gui/webview2bootstrap.exe
go run ./build/assetpack internal/gui/assets internal/gui/assets.zip
VERSION_INFO=$(sh build/relay-version.sh)
VER=$(printf '%s\n' "$VERSION_INFO" | sed -n '1p')
SHORT=$(printf '%s\n' "$VERSION_INFO" | sed -n '2p')
FILEVER=$(printf '%s\n' "$VERSION_INFO" | sed -n '3p')
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
  -tags relayonly -ldflags="-s -w" -o internal/update/launcher-amd64.com ./internal/update/launcher
go run github.com/tc-hib/go-winres@v0.3.3 make --in build/windows/winres-relay.json \
  --arch amd64 --out rsrc --file-version "$FILEVER" --product-version "$FILEVER"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false \
  -tags "production,relayonly,comlauncher,packedassets,grpcnotrace" \
  -trimpath -ldflags "-s -w -X main.version=$VER -H windowsgui" \
  -o dist/relay/X6LauncherCN.exe .
python3 - "$VER" << 'PY'
import sys
from pathlib import Path
ver = sys.argv[1].encode()
blob = Path("dist/relay/X6LauncherCN.exe").read_bytes()
if ver not in blob:
    raise SystemExit(f"embedded version {ver.decode()!r} is missing from X6LauncherCN.exe")
print("embedded version", ver.decode())
PY
rm -f rsrc_windows_*.syso
# X6LauncherCN.com runs the program named in its trailer. Named this way,
# a terminal's X6LauncherCN resolves to the console helper, which starts
# X6LauncherCN.exe.
python3 - << 'PY'
from pathlib import Path
launcher = Path("internal/update/launcher-amd64.com").read_bytes()
magic = b"\x00x6-launcher-cn-com-target"
Path("dist/relay/X6LauncherCN.com").write_bytes(launcher + b"\x00X6LauncherCN.exe" + magic)
PY
cat > dist/relay/README.txt << 'EOF'
X6 启动器（国内版）

English
Double-click X6LauncherCN.exe, or use the Start menu shortcut from the installer.
In a terminal, X6LauncherCN.com beside it runs that program. Settings stay in %USERPROFILE%\.config\x6-launcher-cn.
Opening X6LauncherCN.exe installs Microsoft Edge WebView2 when it is missing, then opens the window.
The installer does the same before it copies the program.
This build checks the signed domestic update manifest. RELAY_UPDATE_FEED can point at another signed manifest. Windows binaries are not code-signed; SmartScreen may warn. Verify the SHA-256 of the download against SHA256SUMS.txt on the GitHub release.
relay-rules.json is the signed rules copy shipped with this installer. The launcher uses a newer signed copy from GitHub when that file verifies, then from the jsDelivr mirror; every copy must verify, and an older one never replaces newer rules. A failed fetch is retried after 1, 2, 5 and then every 10 minutes, and each fetch is noted in app.log.
The window follows the Windows display language: any Chinese (zh-*) is Chinese, and every other language is English. Settings can switch that.
Built on magpie (MIT), © yetone.

简体中文
双击 X6LauncherCN.exe，或使用安装程序创建的开始菜单快捷方式。
在终端中，旁边的 X6LauncherCN.com 会启动这个程序。设置保存在 %USERPROFILE%\.config\x6-launcher-cn。
打开 X6LauncherCN.exe 时，如果缺少 Microsoft Edge WebView2，会先自动安装再打开窗口。安装程序在复制程序之前也会这样做。
此版本检查已签名的国内更新清单。可用 RELAY_UPDATE_FEED 指向另一份已签名清单。Windows 程序尚未代码签名，SmartScreen 可能会警告。请用 GitHub Release 中的 SHA256SUMS.txt 核对下载文件的 SHA-256。
relay-rules.json 是随安装程序附带的已签名规则。启动器会在校验通过后使用 GitHub 上更新的签名副本，其次是 jsDelivr 镜像；每一份都必须验签通过，较旧的副本不会覆盖较新的规则。拉取失败会在 1、2、5 分钟后及之后每 10 分钟重试，每次拉取结果写入 app.log。
窗口跟随 Windows 显示语言：任何中文（zh-*）显示中文，其他语言显示英文。可以在设置里切换。
基于 magpie（MIT），© yetone。

繁體中文
按兩下 X6LauncherCN.exe，或使用安裝程式建立的開始功能表捷徑。
在終端機中，旁邊的 X6LauncherCN.com 會啟動這個程式。設定保存在 %USERPROFILE%\.config\x6-launcher-cn。
打開 X6LauncherCN.exe 時，如果缺少 Microsoft Edge WebView2，會先自動安裝再打開視窗。安裝程式在複製程式之前也會這樣做。
此版本檢查已簽名的國內更新清單。可用 RELAY_UPDATE_FEED 指向另一份已簽名清單。Windows 程式尚未程式碼簽名，SmartScreen 可能會警告。請用 GitHub Release 中的 SHA256SUMS.txt 核對下載檔案的 SHA-256。
relay-rules.json 是隨安裝程式附帶的已簽名規則。啟動器會在驗證通過後使用 GitHub 上更新的簽名複本，其次是 jsDelivr 鏡像；每一份都必須驗證通過，較舊的複本不會覆蓋較新的規則。拉取失敗會在 1、2、5 分鐘後及之後每 10 分鐘重試，每次拉取結果寫入 app.log。
視窗跟隨 Windows 顯示語言：任何中文（zh-*）顯示中文，其他語言顯示英文。可以在設定裡切換。
基於 magpie（MIT），© yetone。
EOF
cp rules/relay-rules.json rules/relay-rules.json.sig dist/relay/
node build/check-relay-visible.mjs dist/relay/X6LauncherCN.exe
# The published setup is the slim installer. It carries the Evergreen
# bootstrapper and runs it when WebView2 is missing. RELAY_OFFLINE=1 also builds
# Setup-Offline.exe, which embeds the standalone runtime. That file is
# not part of the release.
makensis -DROOT="$(pwd)" build/windows/x6-launcher-cn.nsi
if [ "${RELAY_OFFLINE:-}" = 1 ]; then
WV2=dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe
if [ ! -s "$WV2" ]; then
  curl -fsSL -o "$WV2" -L "https://go.microsoft.com/fwlink/p/?LinkId=2124701"
fi
python3 - << 'PY'
from pathlib import Path
p = Path("dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe")
size = p.stat().st_size
if p.read_bytes()[:2] != b"MZ" or size < 50_000_000:
    raise SystemExit(f"WebView2 offline installer is not usable ({size} bytes)")
print(f"WebView2 offline installer bytes {size}")
PY
makensis -DROOT="$(pwd)" -DOFFLINE build/windows/x6-launcher-cn.nsi
python3 - << 'PY'
import struct, zlib
from pathlib import Path
setup_path = Path("dist/X6LauncherCN-Setup-Offline.exe")
wv = Path("dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe")
setup = setup_path.read_bytes()
sig = struct.pack("<I", 0xDEADBEEF) + b"NullsoftInst"
at = setup.find(sig)
if at < 0 or at + 28 > len(setup):
    raise SystemExit("setup has no NSIS header")
hdr_len = struct.unpack_from("<I", setup, at + 24)[0]
compressed = hdr_len & 0x80000000
hdr_len &= 0x7FFFFFFF
blob = setup[at + 28:at + 28 + hdr_len]
header = zlib.decompress(blob, -15) if compressed else blob
text = header.decode("utf-16le", "replace")
need = [
    r"SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}",
    r"Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}",
    "Installing WebView2 runtime…",
    "MicrosoftEdgeWebView2RuntimeInstallerX64.exe",
    "/silent /install",
    "0.0.0.0",
]
for s in need:
    if s not in text:
        raise SystemExit(f"NSIS header missing {s}")
if setup_path.stat().st_size < wv.stat().st_size + 20_000_000:
    raise SystemExit("setup is not large enough to contain the offline installer")
print("offline setup bytes", setup_path.stat().st_size)
PY
fi
python3 - << 'PY'
import struct, zlib
from pathlib import Path
slim_path = Path("dist/X6LauncherCN-Setup.exe")
slim = slim_path.read_bytes()
if slim_path.stat().st_size > 80_000_000:
    raise SystemExit("slim setup is too large to be without the offline runtime")
sig = struct.pack("<I", 0xDEADBEEF) + b"NullsoftInst"
at = slim.find(sig)
hdr_len = struct.unpack_from("<I", slim, at + 24)[0] & 0x7FFFFFFF
blob = slim[at + 28:at + 28 + hdr_len]
header = zlib.decompress(blob, -15)
text = header.decode("utf-16le", "replace")
for s in ("MicrosoftEdgeWebview2Setup.exe", "/silent /install", "Installing Microsoft Edge WebView2"):
    if s not in text:
        raise SystemExit(f"slim setup missing {s}")
if "fwlink" in text or "developer.microsoft.com" in text:
    raise SystemExit("slim setup still sends the user to download WebView2")
if "MicrosoftEdgeWebView2RuntimeInstallerX64.exe" in text:
    raise SystemExit("slim setup still embeds the offline installer")
print("slim setup bytes", slim_path.stat().st_size)
PY
rm -f dist/X6LauncherCN-windows-amd64.zip
( cd dist/relay && zip -q ../X6LauncherCN-windows-amd64.zip X6LauncherCN.exe X6LauncherCN.com README.txt relay-rules.json relay-rules.json.sig )
echo "dist/X6LauncherCN-Setup.exe"
echo "dist/X6LauncherCN-windows-amd64.zip"
