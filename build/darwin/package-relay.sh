#!/bin/sh
# macOS customer build of X6 启动器（国内版）: a real .app (WebKit via Wails),
# a disk image, and a zip of the app. Run on macOS, from anywhere:
#   sh build/darwin/package-relay.sh
# GitHub Actions runs this on macos-latest. A Linux machine cannot link the
# Mac GUI, and this script refuses to pretend it did.
set -eu
cd "$(dirname "$0")/../.."

if [ "$(uname -s)" != "Darwin" ]; then
  echo "X6 启动器（国内版）'s Mac app links WebKit and is built on macOS. This machine is $(uname -s)." >&2
  exit 1
fi

VERSION_INFO=$(sh build/relay-version.sh)
VER=$(printf '%s\n' "$VERSION_INFO" | sed -n '1p')
SHORT=$(printf '%s\n' "$VERSION_INFO" | sed -n '2p')
ROOT="$(pwd)"
WORK="$ROOT/dist/relay-macos"
APP="$WORK/X6 Launcher CN.app"
STAGE="$WORK/stage"

rm -rf "$WORK"
mkdir -p "$WORK"

go run ./build/assetpack internal/gui/assets internal/gui/assets.zip
F=$(sh build/darwin/footprint-overlay.sh .overlay)
export CGO_ENABLED=1
export CGO_CFLAGS="-mmacosx-version-min=12.0"
export CGO_LDFLAGS="-mmacosx-version-min=12.0"

build_arch() {
  arch=$1
  echo "  darwin/$arch"
  GOOS=darwin GOARCH="$arch" go build $F \
    -tags "production,relayonly,packedassets,grpcnotrace" \
    -trimpath -buildvcs=false \
    -ldflags "-s -w -X main.version=$VER" \
    -o "$WORK/X6LauncherCN-$arch" .
}

build_arch arm64
# A failing amd64 link must not abort the arm64 package. set -e would
# leave the script on a failed command inside the function on some sh.
ARCH=arm64
set +e
build_arch amd64
amd64_status=$?
set -e
if [ "$amd64_status" -eq 0 ]; then
  lipo -create -output "$WORK/X6LauncherCN" "$WORK/X6LauncherCN-arm64" "$WORK/X6LauncherCN-amd64"
  ARCH=universal
else
  echo "amd64 cgo build failed; the package is arm64 only" >&2
  cp "$WORK/X6LauncherCN-arm64" "$WORK/X6LauncherCN"
fi

# Finder's icon. The Dock and the window use the same tile, embedded in
# the binary. Assets.car is the upstream bird and is not copied: with it
# present the Dock would draw that bird and ignore this tile.
SET="$WORK/X6LauncherCN.iconset"
mkdir -p "$SET"
SRC="$ROOT/internal/gui/relayicon/icon-1024.png"
sips -z 16 16 "$SRC" --out "$SET/icon_16x16.png" >/dev/null
sips -z 32 32 "$SRC" --out "$SET/icon_16x16@2x.png" >/dev/null
sips -z 32 32 "$SRC" --out "$SET/icon_32x32.png" >/dev/null
sips -z 64 64 "$SRC" --out "$SET/icon_32x32@2x.png" >/dev/null
sips -z 128 128 "$SRC" --out "$SET/icon_128x128.png" >/dev/null
sips -z 256 256 "$SRC" --out "$SET/icon_128x128@2x.png" >/dev/null
sips -z 256 256 "$SRC" --out "$SET/icon_256x256.png" >/dev/null
sips -z 512 512 "$SRC" --out "$SET/icon_256x256@2x.png" >/dev/null
sips -z 512 512 "$SRC" --out "$SET/icon_512x512.png" >/dev/null
cp "$SRC" "$SET/icon_512x512@2x.png"
iconutil -c icns "$SET" -o "$WORK/X6LauncherCN.icns"

mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$WORK/X6LauncherCN" "$APP/Contents/MacOS/X6LauncherCN"
chmod 755 "$APP/Contents/MacOS/X6LauncherCN"
cp "$WORK/X6LauncherCN.icns" "$APP/Contents/Resources/X6LauncherCN.icns"
cp "$ROOT/THIRD_PARTY_NOTICES" "$APP/Contents/Resources/THIRD_PARTY_NOTICES"
cp "$ROOT/rules/relay-rules.json" "$ROOT/rules/relay-rules.json.sig" "$APP/Contents/Resources/"
sed "s/@VERSION@/$SHORT/g" "$ROOT/build/darwin/Info-relay.plist" > "$APP/Contents/Info.plist"

# Ad-hoc signature so Apple Silicon will run the binary. This is not a
# Developer ID signature and it is not notarized. Gatekeeper will warn.
codesign --force --sign - "$APP/Contents/MacOS/X6LauncherCN"
codesign --force --sign - "$APP"

cat > "$WORK/README.txt" << EOF
X6 启动器（国内版） $VER ($ARCH)

English
Drag X6 启动器（国内版） into Applications, or unzip the zip and move X6 Launcher CN.app there.
This build is ad-hoc signed so Apple Silicon can run it. It is not Developer ID signed and it is not notarized. Gatekeeper will warn. The first time, right-click X6 启动器（国内版） and choose Open.
Close (the red button) hides the window and leaves the menu bar icon. Minimize (the yellow button) puts the window in the Dock. The header drags the window. Quit is the menu.
Settings stay in ~/.config/x6-launcher-cn. The log is ~/Library/Logs/x6-launcher-cn.
The gateway listens on 127.0.0.1:3427.
The window follows the Mac's preferred language: any Chinese (zh-*) is Chinese, and every other language is English. Settings can switch that: Follow system / 简体中文 / 繁體中文 / English.
relay-rules.json in the app is the signed rules copy shipped with this build. The launcher uses the copy embedded in the binary, then a newer signed copy from GitHub when that file verifies, then the jsDelivr mirror.
This build checks the signed domestic update manifest. RELAY_UPDATE_FEED can point at another signed manifest.
Built on magpie (MIT), © yetone.

简体中文
把 X6 启动器（国内版） 拖进“应用程序”，或解压 zip 后把 X6 Launcher CN.app 移到那里。
此版本只有临时签名，以便 Apple 芯片能够运行。它没有 Developer ID 签名，也没有公证。Gatekeeper 会警告。第一次请按住 Control 点按 X6 启动器（国内版），再选择“打开”。
关闭（红按钮）会隐藏窗口，菜单栏图标还在。最小化（黄按钮）把窗口收到程序坞。标题栏可以拖动窗口。退出在菜单里。
设置保存在 ~/.config/x6-launcher-cn。日志在 ~/Library/Logs/x6-launcher-cn。
网关监听 127.0.0.1:3427。
窗口跟随 Mac 的首选语言：任何中文（zh-*）显示中文，其他语言显示英文。可以在设置里切换：跟随系统 / 简体中文 / 繁體中文 / English。
应用里的 relay-rules.json 是随此版本附带的已签名规则。启动器使用嵌在程序里的副本，校验通过后使用 GitHub 上更新的签名副本，再使用 jsDelivr 镜像。
此版本检查已签名的国内更新清单。可用 RELAY_UPDATE_FEED 指向另一份已签名清单。
基于 magpie（MIT），© yetone。

繁體中文
把 X6 启动器（国内版） 拖進「應用程式」，或解壓 zip 後把 X6 Launcher CN.app 移到那裡。
此版本只有臨時簽名，以便 Apple 晶片能夠執行。它沒有 Developer ID 簽名，也沒有公證。Gatekeeper 會警告。第一次請按住 Control 點一下 X6 启动器（国内版），再選擇「打開」。
關閉（紅按鈕）會隱藏視窗，選單列圖示還在。最小化（黃按鈕）把視窗收到 Dock。標題列可以拖移視窗。結束在選單裡。
設定保存在 ~/.config/x6-launcher-cn。日誌在 ~/Library/Logs/x6-launcher-cn。
閘道監聽 127.0.0.1:3427。
視窗跟隨 Mac 的偏好語言：任何中文（zh-*）顯示中文，其他語言顯示英文。可以在設定裡切換：跟隨系統 / 简体中文 / 繁體中文 / English。
應用程式裡的 relay-rules.json 是隨此版本附帶的已簽名規則。啟動器使用嵌在程式裡的複本，驗證通過後使用 GitHub 上更新的簽名複本，再使用 jsDelivr 鏡像。
此版本檢查已簽名的國內更新清單。可用 RELAY_UPDATE_FEED 指向另一份已簽名清單。
基於 magpie（MIT），© yetone。
EOF

# The bundle must be the real app before it is packed.
BIN="$APP/Contents/MacOS/X6LauncherCN"
file "$BIN" | grep -q "Mach-O"
lipo -info "$BIN"
plutil -lint "$APP/Contents/Info.plist" >/dev/null
name=$(plutil -extract CFBundleDisplayName raw "$APP/Contents/Info.plist")
exe=$(plutil -extract CFBundleExecutable raw "$APP/Contents/Info.plist")
bid=$(plutil -extract CFBundleIdentifier raw "$APP/Contents/Info.plist")
[ "$name" = "X6 启动器（国内版）" ]
[ "$exe" = "X6LauncherCN" ]
[ "$bid" = "x6.x6-launcher-cn" ]
[ ! -e "$APP/Contents/Resources/Assets.car" ]
[ -s "$APP/Contents/Resources/X6LauncherCN.icns" ]
# The embedded tile is the one the window and Dock draw. A text search
# of the binary is enough to see the version that was stamped.
strings "$BIN" | grep -q "$VER"
codesign -dv "$APP" 2>"$WORK/codesign.txt" || true
grep -q "Signature=adhoc" "$WORK/codesign.txt"
if grep -q "Developer ID" "$WORK/codesign.txt"; then
  echo "unexpected Developer ID signature" >&2
  exit 1
fi
echo "arch $ARCH" | tee "$WORK/arch.txt"
cat "$WORK/codesign.txt"

rm -rf "$STAGE"
mkdir -p "$STAGE"
cp -R "$APP" "$STAGE/"
ln -s /Applications "$STAGE/Applications"
cp "$WORK/README.txt" "$STAGE/README.txt"
hdiutil create -volname "X6 启动器（国内版）" -srcfolder "$STAGE" -ov -format UDZO "$ROOT/dist/X6LauncherCN-macos.dmg"
ZIP="$WORK/zip"
rm -rf "$ZIP"
mkdir -p "$ZIP"
cp -R "$APP" "$ZIP/"
cp "$WORK/README.txt" "$ZIP/README.txt"
ditto -c -k "$ZIP" "$ROOT/dist/X6LauncherCN-macos.zip"

{
  echo "X6 启动器（国内版） $VER"
  echo "arch: $ARCH"
  echo "min: macOS 12.0"
  echo "signing: ad-hoc (codesign --sign -). Not Developer ID signed. Not notarized. Gatekeeper will warn; right-click Open the first time."
  echo "built-on: $(uname -m) / $(sw_vers -productVersion)"
  echo
  shasum -a 256 "$ROOT/dist/X6LauncherCN-macos.dmg" "$ROOT/dist/X6LauncherCN-macos.zip"
  echo
  echo "X6LauncherCN-macos.dmg bytes $(stat -f%z "$ROOT/dist/X6LauncherCN-macos.dmg")"
  echo "X6LauncherCN-macos.zip bytes $(stat -f%z "$ROOT/dist/X6LauncherCN-macos.zip")"
} | tee "$ROOT/dist/X6LauncherCN-macos-SHA256SUMS.txt"

echo "dist/X6LauncherCN-macos.dmg"
echo "dist/X6LauncherCN-macos.zip"
