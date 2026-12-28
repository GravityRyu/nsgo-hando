#!/bin/sh
# Build from an unmodified Go module cache. Framework changes stay in .nsgo/.
set -eu

die() {
    echo "$*" >&2
    exit 1
}

[ "$#" -eq 0 ] || { [ "$#" -eq 1 ] && [ "$1" = install ]; } || die "Usage: $0 [install]"
[ "$(uname -s)" = FreeBSD ] && [ "$(uname -m)" = amd64 ] || die "Build on FreeBSD amd64."
[ "$(id -u)" -ne 0 ] || die "Run this script as your desktop user."
cd "$(dirname "$0")/.."
export CGO_ENABLED=1 GOOS=freebsd GOARCH=amd64 GOWORK=off GOTOOLCHAIN=local
goroot=$(go env GOROOT)
export PATH="$goroot/bin:$PATH"

mkdir -p .nsgo dist
tmp=$(mktemp -d .nsgo/build.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM

mod=.nsgo/port.mod
framework=.nsgo/nsgo-0.7.0
cp go.mod "$mod"
cp go.sum .nsgo/port.sum
if ! go mod download -modfile="$mod" -json github.com/nsgo-dev/nsgo@v0.7.0 > "$tmp/module.json"; then
    cat "$tmp/module.json" >&2
    exit 1
fi
source_dir=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["Dir"])' < "$tmp/module.json")
cp -R "$source_dir" "$tmp/nsgo"
chmod -R u+w "$tmp/nsgo"
python3 freebsd/framework-port.py "$tmp/nsgo"
python3 freebsd/gtk-port.py "$tmp/nsgo"
touch "$tmp/nsgo/.hando-cache"
if [ -e "$framework" ] || [ -L "$framework" ]; then
    [ -f "$framework/.hando-cache" ] && [ ! -L "$framework" ] || die "Unexpected directory at $framework"
    mv "$framework" "$tmp/previous"
fi
mv "$tmp/nsgo" "$framework"
go mod edit -modfile="$mod" -replace="github.com/nsgo-dev/nsgo=./$framework"

core=github.com/nsgo-dev/nsgo/core
version=$(awk '$1 == "version:" { print $2; exit }' nsgo.yaml)
go build -modfile="$mod" -mod=readonly -tags nsgo_noupdates -trimpath -buildvcs=false \
    -ldflags "-s -w -X $core.appID=me.oneo.hando -X $core.appName=Hando -X $core.appVersion=$version" \
    -o dist/hando .
echo "Built $PWD/dist/hando"
[ "$#" -eq 1 ] || exit 0

binary="$HOME/.local/libexec/hando"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
icon="$data/icons/me.oneo.hando.png"
launcher="$data/applications/me.oneo.hando.desktop"
desktop="$tmp/me.oneo.hando.desktop"
cat > "$desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Hando
Comment=Share files and messages with nearby devices
Comment[zh_CN]=与附近设备分享文件和消息
Exec="$binary"
Icon=$icon
Terminal=false
Categories=Network;FileTransfer;
EOF
if command -v desktop-file-validate >/dev/null; then
    desktop-file-validate "$desktop"
fi
for dest in "$binary" "$icon" "$launcher"; do
    if [ -e "$dest" ] || [ -L "$dest" ]; then
        die "Already present: $dest. Move the existing files aside before installing."
    fi
done
mkdir -p "$(dirname "$binary")" "$data/icons" "$data/applications"
install -m 755 dist/hando "$binary"
install -m 644 assets/Icon.png "$icon"
install -m 644 "$desktop" "$launcher"
printf 'Installed %s\n' "$binary" "$icon" "$launcher"
