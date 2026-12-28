#!/bin/sh
# Exercise NSGo's GTK test host on a private FreeBSD Wayland compositor.
# Build dist/hando.test with the nsgotest tag. --probe needs no binary.
set -eu
umask 077
ulimit -c 0
PATH=/usr/local/bin:/usr/bin:/bin
export PATH
[ "$(id -u)" -ne 0 ] || { echo "Run as your desktop user." >&2; exit 2; }
for cmd in dbus-run-session dbus-update-activation-environment kwin_wayland timeout pkg-config wayland-info; do
    command -v "$cmd" >/dev/null || { echo "Missing $cmd. See freebsd/README.md." >&2; exit 2; }
done
pkg-config --atleast-version=4.14 gtk4 || { echo "GTK 4.14 or newer is required." >&2; exit 2; }
self=$(realpath "$0")

if [ "${HANDO_GUI_INNER:-}" = 1 ]; then
    cd "$HOME"
    [ -S "$XDG_RUNTIME_DIR/$WAYLAND_DISPLAY" ] || exit 3
    dbus-update-activation-environment WAYLAND_DISPLAY
    wayland-info > "$HOME/display.txt"
    grep -E 'width: 1280 px, height: 900 px|width: 1280, height: 900' "$HOME/display.txt" | head -1
    if [ "$HANDO_GUI_TEST" = --probe ]; then
        grep -q 'wl_output' "$HOME/display.txt"
        printf '%s\n' 'Virtual Wayland display connected'
    else
        "$HANDO_GUI_BIN" -test.v -test.run "^$HANDO_GUI_TEST\$" -test.count=1 -test.timeout=40s
    fi
    touch "$HOME/passed"
    exit 0
fi

base=$(dirname "$(dirname "$self")")/dist
if [ $# -eq 0 ]; then
    set -- TestDesktopLayout TestLanguageSwitch TestSendMessageToPeer TestReceiveFileFromPeer
fi
for testname in "$@"; do
    case "$testname" in
        --probe) continue ;;
        *[!A-Za-z0-9_]*|'') echo "Invalid test name: $testname" >&2; exit 2 ;;
        Test*) [ -x "$base/hando.test" ] || { echo "Build $base/hando.test as described in freebsd/README.md." >&2; exit 2; } ;;
        *) echo "Expected a Go test name or --probe" >&2; exit 2 ;;
    esac
done

scratch=$(mktemp -d /tmp/hando-gui.XXXXXXXX)
trap 'rm -rf -- "$scratch"' EXIT
trap 'exit 130' INT HUP TERM
install -m 700 "$self" "$scratch/session.sh"
mkdir -p "$base"
logs=$(mktemp -d "$base/verify-logs.XXXXXXXX")
echo "GUI logs: $logs"
failed=0
for testname in "$@"; do
    run=$(mktemp -d "$scratch/run.XXXXXXXX")
    mkdir "$run/home" "$run/runtime" "$run/tmp"
    log="$logs/$testname.log"
    status=0
    env -i PATH=/usr/local/bin:/usr/bin:/bin LANG=en_US.UTF-8 USER="$(id -un)" LOGNAME="$(id -un)" \
        HOME="$run/home" TMPDIR="$run/tmp" XDG_RUNTIME_DIR="$run/runtime" \
        XDG_DATA_HOME="$run/home/.local/share" XDG_CONFIG_HOME="$run/home/.config" \
        XDG_CACHE_HOME="$run/home/.cache" XDG_STATE_HOME="$run/home/.local/state" \
        XDG_SESSION_TYPE=wayland GDK_BACKEND=wayland GTK_A11Y=none \
        HANDO_GUI_INNER=1 HANDO_GUI_BIN="$base/hando.test" HANDO_GUI_TEST="$testname" NSGO_TEST_TARGET=freebsd \
        timeout -k 4 55 dbus-run-session -- kwin_wayland --virtual --width 1280 --height 900 \
        --no-lockscreen --no-global-shortcuts --no-kactivities --socket wayland-hando \
        --exit-with-session "$scratch/session.sh" > "$log" 2>&1 || status=$?
    if [ "$status" -ne 0 ] || [ ! -f "$run/home/passed" ]; then
        echo "FAIL $testname (session exit $status)"
        tail -12 "$log"
        failed=1
    elif [ "$testname" = --probe ]; then
        grep -E 'width: 1280|Virtual Wayland' "$log"
    elif grep -q "^--- SKIP: $testname " "$log"; then
        grep -B 1 "^--- SKIP: $testname " "$log"
    elif ! grep -E "^--- PASS: $testname " "$log"; then
        echo "FAIL $testname did not report a result"
        tail -12 "$log"
        failed=1
    fi
done
exit "$failed"
