#!/usr/bin/env python3
"""Share NSGo 0.7.0's GTK desktop implementation with FreeBSD.

Pass the root of a private writable copy as for gtk-port.py.
The Go compiler targets freebsd throughout. No foreign GOOS or global
linux tag is set, so Go and its standard library retain the FreeBSD ABI.
"""
from pathlib import Path
import re
import subprocess
import os
import sys

if len(sys.argv) != 2:
    raise SystemExit('Usage: framework-port.py PATH-TO-NSGO')
os.chdir(sys.argv[1])

if not Path('go.mod').read_text().startswith('module github.com/nsgo-dev/nsgo\n'):
    raise SystemExit('Run at the root of the NSGo v0.7.0 source tree')

changed = []


def write(path, text):
    if not path.exists() or path.read_text() != text:
        path.write_text(text)
        changed.append(str(path))


# A _linux.go name adds a GOOS constraint independently of //go:build.
# Make separate FreeBSD files from those sources, leaving upstream intact.
for name in (
    'internal/backend/run',
    'internal/backend/view',
    'internal/backend/testhost',
    'internal/platform/icu/load',
    'internal/platform/vkgpu/loader',
    'nsgotest/render',
):
    src = Path(name + '_linux.go')
    tag, body = src.read_text().split('\n', 1)
    if not tag.startswith('//go:build linux '):
        raise SystemExit('Unexpected build constraint in ' + str(src))
    write(Path(name + '_freebsd.go'), tag.replace('linux', 'freebsd') + '\n' + body)


# FreeBSD shares Unix sockets, flock, ICU and the GTK renderer. Keep
# platform-specific facilities such as crash capture on their fallback.
for name in (
    'internal/backend/run_other',
    'internal/backend/view_other',
    'internal/backend/updates',
    'internal/backend/updates_schedule',
    'internal/backend/updates_steam',
    'internal/platform/icu/load_other',
    'internal/platform/unixinstance/instance',
    'internal/platform/vkgpu/loader_other',
    'gpu/pipeline_translate_gles',
    'gpu/pipeline_translate_gles_off',
    'gpu/pipeline_translate_glsl',
    'gpu/pipeline_translate_glsl_off',
    'gpu/pipeline_translate_glsl_shared',
    'nsgotest/render_other',
):
    path = Path(name + '.go')
    tag, body = path.read_text().split('\n', 1)
    if not tag.startswith('//go:build ') or 'linux' not in tag:
        raise SystemExit('Unexpected build constraint in ' + str(path))
    if 'freebsd' not in tag:
        tag = re.sub(r'\blinux\b', '(linux || freebsd)', tag)
        write(path, tag + '\n' + body)


# ResolveLinux is the name of a shared GTK hook. No upstream package
# targets FreeBSD, so skip all manifest checks and package selection.
write(Path('internal/platform/updates/resolve_freebsd.go'), '''package updates

import "github.com/nsgo-dev/nsgo/internal/driver"

// ResolveLinux leaves FreeBSD installations on the local build channel.
func ResolveLinux(c Config, exe, _, _ string, _ func(driver.UpdateOrigin) driver.UpdateAction) Config {
    c.Origin = driver.UpdateOrigin{Path: exe}
    c.Channel = "none"
    c.Automatic, c.AutomaticDownloads = false, false
    c.Manifest, c.Feeds = "", nil
    return c
}
''')

if changed:
    subprocess.run(['gofmt', '-w', *changed], check=True)
