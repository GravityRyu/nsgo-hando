# Hando for FreeBSD amd64

If starting from upstream, check out commit `349809ca4e40af8d9694640dd26df0dd4f6864d7` and run `git apply /path/to/hando-freebsd.patch` from the repository root. Skip this step if you already have the patched sources.

Build as your desktop user with Go 1.27.5 or newer first on `PATH`, a C compiler, Python 3.9 or newer and GTK 4.14 or newer. Run these commands from the repository root.

```sh
sh freebsd/build.sh
CGO_ENABLED=1 GOWORK=off go test -modfile=.nsgo/port.mod -tags nsgo_noupdates ./...
./dist/hando
```

The script uses a temporary Go module file and regenerates `.nsgo/nsgo-0.7.0` from the pinned module. It leaves Go's module cache and the project's dependency files intact. This local build uses GTK 4, with automatic updates and usage reporting disabled.

To build and install a menu entry, run `sh freebsd/build.sh install`. It stops if any destination exists. To remove or replace this installation, move these three files aside. If you set `XDG_DATA_HOME`, use that directory in place of `~/.local/share`.

- `~/.local/libexec/hando`
- `~/.local/share/applications/me.oneo.hando.desktop`
- `~/.local/share/icons/me.oneo.hando.png`

Start **Hando** from the desktop menu. All builds use the same settings and device identity for the current user. Quit the previous copy before starting a new build. The default name is **My FreeBSD**. If `~/Downloads` exists, files arrive in `~/Downloads/Hando`. Choose another folder in Settings.

## Optional window tests

Tested on FreeBSD 15.1 amd64 with Go 1.27.5, GTK 4.20.4 and KWin 6.7.5. Install `plasma6-kwin`, `wayland-utils`, `dbus` and `pkgconf` for these checks. The smoke test also uses Python 3 and the base system's OpenSSL and sockstat. After building, quit Hando and free TCP and UDP port 53317.

```sh
CGO_ENABLED=1 GOWORK=off go test -c -modfile=.nsgo/port.mod -tags nsgotest,nsgo_noupdates -o dist/hando.test .
sh freebsd/verify-gui.sh
sh freebsd/smoke-hando.sh "$PWD/dist/hando"
```

Each check uses a temporary home, a private D-Bus session and a virtual Wayland display. Pass individual test names to `verify-gui.sh` to select cases. Logs go to `dist/verify-logs.*`. The smoke test checks the first frame, both sockets and the local HTTPS receiver with mutual TLS. Hando starts normal LAN discovery during this check.
