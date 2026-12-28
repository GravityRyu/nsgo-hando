#!/bin/sh
# Launch the actual Hando app inside an isolated KWin session. The app uses
# its normal LAN discovery. The probe contacts only the local receiver.
set -eu
umask 077
ulimit -c 0
PATH=/usr/local/bin:/usr/bin:/bin
export PATH
[ "$(id -u)" -ne 0 ] || { echo "Run as your desktop user." >&2; exit 2; }
for cmd in dbus-run-session dbus-update-activation-environment kwin_wayland timeout pkg-config openssl sockstat python3; do
    command -v "$cmd" >/dev/null || { echo "Missing $cmd. See freebsd/README.md." >&2; exit 2; }
done
pkg-config --atleast-version=4.14 gtk4 || { echo "GTK 4.14 or newer is required." >&2; exit 2; }
self=$(realpath "$0")
if [ "${HANDO_SMOKE_INNER:-}" = 1 ]; then
    cd "$HOME"
    [ -S "$XDG_RUNTIME_DIR/$WAYLAND_DISPLAY" ] || exit 3
    dbus-update-activation-environment WAYLAND_DISPLAY
    openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -x509 \
        -subj '/CN=FreeBSD local check' -days 1 -keyout peer.key -out peer.crt \
        >/dev/null 2>&1
    python3 - <<'PY'
from http.client import HTTPSConnection
from pathlib import Path
import hashlib
import json
import os
import re
import ssl
import subprocess
import time

report = Path("report")
trace = Path("wayland-client.log")
checks = {"Wayland title": False, "Wayland configure": False,
          "Wayland buffer commit": False, "TCP 53317": False, "UDP 53317": False,
          "LocalSend mTLS /info": False, "FreeBSD desktop": False}


def frame():
    # Resolve the titled toplevel back to its own wl_surface. Cursor buffers
    # and other surfaces are not evidence of a rendered application window.
    data = trace.read_text(errors="replace").replace("@", "#")
    for top in re.findall(r'xdg_toplevel#(\d+)\.set_title\("Hando[^"]*"\)', data):
        checks["Wayland title"] = True
        role = re.search(r'xdg_surface#(\d+)\.get_toplevel\(new id xdg_toplevel#' + top + r'\)', data)
        if not role:
            continue
        xdg = role[1]
        surf = re.search(r'get_xdg_surface\(new id xdg_surface#' + xdg + r', wl_surface#(\d+)\)', data)
        if not surf:
            continue
        ack = re.search(r'xdg_surface#' + xdg + r'\.ack_configure\(', data)
        if not ack:
            continue
        checks["Wayland configure"] = True
        surface = "wl_surface#" + surf[1]
        attach = data.find(surface + ".attach(wl_buffer#", ack.end())
        if attach >= 0 and data.find(surface + ".commit(", attach) >= 0:
            checks["Wayland buffer commit"] = True
            return


def sockets(pid):
    rows = subprocess.check_output(["sockstat", "-46l", "-p", "53317"], text=True)
    for row in rows.splitlines():
        fields = row.split()
        if len(fields) < 6 or fields[2] != str(pid) or not fields[5].endswith(":53317"):
            continue
        if fields[4].startswith("tcp"):
            checks["TCP 53317"] = True
        if fields[4].startswith("udp"):
            checks["UDP 53317"] = True


def probe():
    # Trust only the certificate this copy generated in the temporary
    # profile. LocalSend identities use a fingerprint, not a DNS name.
    crt = next(Path.cwd().parent.rglob("identity.crt"))
    expected = ssl.PEM_cert_to_DER_cert(crt.read_text())
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.load_verify_locations(cafile=str(crt))
    ctx.load_cert_chain("peer.crt", "peer.key")
    conn = HTTPSConnection("127.0.0.1", 53317, context=ctx, timeout=0.8)
    try:
        conn.connect()
        if conn.sock.getpeercert(binary_form=True) != expected:
            return
        conn.request("GET", "/api/localsend/v2/info")
        response = conn.getresponse()
        body = json.loads(response.read(8192))
        checks["LocalSend mTLS /info"] = (response.status == 200 and
            body.get("fingerprint", "").lower() == hashlib.sha256(expected).hexdigest())
        checks["FreeBSD desktop"] = (body.get("deviceModel") == "FreeBSD" and
                                     body.get("deviceType") == "desktop")
    finally:
        conn.close()


error = ""
with trace.open("wb") as out:
    app = subprocess.Popen([os.environ["HANDO_SMOKE_BIN"]],
                           env=dict(os.environ, WAYLAND_DEBUG="client"),
                           stdout=subprocess.DEVNULL, stderr=out)
    try:
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline and app.poll() is None:
            frame()
            sockets(app.pid)
            if checks["TCP 53317"]:
                deadline = min(deadline, time.monotonic() + 1.6)
            if checks["Wayland buffer commit"] and checks["TCP 53317"] and checks["UDP 53317"]:
                probe()
                break
            time.sleep(0.06)
    except Exception as exc:
        error = type(exc).__name__
    finally:
        app.terminate()
        try:
            app.wait(1)
        except subprocess.TimeoutExpired:
            app.kill()
            app.wait()

with report.open("w") as log:
    for name, ok in checks.items():
        print("PASS" if ok else "FAIL", name, file=log)
    if error:
        print("Probe exception", error, file=log)
raise SystemExit(0 if all(checks.values()) and not error else 1)
PY
    touch "$HOME/passed"
    exit 0
fi

if [ $# -ne 1 ] || [ ! -x "$1" ] || [ ! -f "$1" ]; then
    echo "Usage: smoke-hando.sh /absolute/path/to/hando" >&2
    exit 2
fi
case "$1" in /*) ;; *) echo "Absolute path required" >&2; exit 2 ;; esac
if sockstat -46l -p 53317 | grep -q ':53317[[:space:]]'; then
    echo "Close any existing receiver using TCP or UDP port 53317." >&2
    exit 2
fi
run=$(mktemp -d /tmp/hando-smoke.XXXXXXXX)
trap 'rm -rf -- "$run"' EXIT
trap 'exit 130' INT HUP TERM
install -m 700 "$self" "$run/session.sh"
mkdir "$run/home" "$run/runtime" "$run/tmp"
status=0
env -i PATH=/usr/local/bin:/usr/bin:/bin LANG=en_US.UTF-8 USER="$(id -un)" LOGNAME="$(id -un)" \
    HOME="$run/home" TMPDIR="$run/tmp" XDG_RUNTIME_DIR="$run/runtime" \
    XDG_DATA_HOME="$run/home/.local/share" XDG_CONFIG_HOME="$run/home/.config" \
    XDG_CACHE_HOME="$run/home/.cache" XDG_STATE_HOME="$run/home/.local/state" \
    XDG_SESSION_TYPE=wayland GDK_BACKEND=wayland GTK_A11Y=none \
    HANDO_SMOKE_INNER=1 HANDO_SMOKE_BIN="$1" \
    timeout -k 4 30 dbus-run-session -- kwin_wayland --virtual --width 1280 --height 900 \
    --no-lockscreen --no-global-shortcuts --no-kactivities --socket wayland-hando \
    --exit-with-session "$run/session.sh" > "$run/session.log" 2>&1 || status=$?
if [ -f "$run/home/report" ]; then
    cat "$run/home/report"
else
    echo "FAIL no smoke report (session exit $status)"
fi
[ "$status" -eq 0 ] && [ -f "$run/home/passed" ]
