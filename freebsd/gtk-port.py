#!/usr/bin/env python3
"""Adapt the NSGo v0.7.0 GTK4 backend in a private module copy to FreeBSD."""
import subprocess
import sys
from pathlib import Path

if len(sys.argv) != 2:
    sys.exit("usage: gtk-port.py PATH_TO_NSGO")
backend = Path(sys.argv[1]) / "internal/platform/linux"
if not (backend / "linux.go").is_file():
    sys.exit(f"Missing NSGo GTK source directory: {backend}")

tag = "//go:build linux && !android"
special = {
    "audiooutput.go", "compositor_caps_linux.go", "diskspace.go", "env.go",
    "heaptrim_linux.go", "pointerwatch.go", "system.go", "text_dispatch.go",
    "timezone.go", "uilang_linux.go",
}


def replace(text, old, new):
    if old not in text:
        sys.exit(f"Unexpected NSGo v0.7.0 source: missing {old!r}")
    return text.replace(old, new)


def adapt(name, src):
    src = replace(src, tag, "//go:build freebsd")
    if name == "audiooutput.go":
        # FreeBSD's alsa-lib pcm.h aliases ESTRPIPE to EPIPE and EBADFD to EBADF.
        src = replace(src, "syscall.EBADFD", "syscall.EBADF")
        src = replace(src, '\tcase syscall.ESTRPIPE:\n\t\treturn fmt.Errorf("%w: %s", pcmoutput.ErrSuspended, alsaErrorText(code))\n', "")
    if name == "diskspace.go":
        # statvfs on FreeBSD has a different field order. Use the Go binding
        # to statfs and its signed Bavail count for the unprivileged caller.
        src = src[:src.index('\t"fmt"')] + '''    "math"
    "golang.org/x/sys/unix"
    "github.com/nsgo-dev/nsgo/internal/driver"
)

''' + src[src.index("func (w *window) diskSpace"):]
        src = src[:src.index("\tstat := volumeStat()")] + '''    if path == "" {
        return driver.DiskSpace{}, driver.ErrDiskSpaceUnavailable
    }
    var info unix.Statfs_t
    if err := unix.Statfs(path, &info); err != nil {
        return driver.DiskSpace{}, err
    }
    total := bytesInBlocks(info.Blocks, info.Bsize)
    free := bytesInBlocks(uint64(max(0, info.Bavail)), info.Bsize)
''' + src[src.index("\treturn driver.DiskSpace{Total:"):]
    if name == "env.go":
        src = replace(src, '"sync/atomic"', '"sync/atomic"\n    "unsafe"\n\n    "golang.org/x/sys/unix"')
        src = replace(src, 'data, err := os.ReadFile("/proc/meminfo")', 'size, err := unix.SysctlUint64("hw.physmem")')
        src = replace(src, "return parseMemInfoGB(string(data))", "return float32(size) / (1 << 30)")
        src = replace(src, "2<<16 | 41 // D_FMT from Linux langinfo.h", "2 // D_FMT from FreeBSD langinfo.h")
        src = src[:src.index("// hardwareModel is")] + '''// The firmware publishes smbios.system.product in the kernel environment.
var hardwareModel = sync.OnceValue(func() string {
    var product [256]byte
    const kenvGet = 0 // <sys/kenv.h>
    key, _ := unix.BytePtrFromString("smbios.system.product")
    n, _, errno := unix.Syscall6(unix.SYS_KENV, kenvGet, uintptr(unsafe.Pointer(key)),
        uintptr(unsafe.Pointer(&product[0])), uintptr(len(product)), 0, 0)
    if errno != 0 || n == 0 || n > uintptr(len(product)) {
        return ""
    }
    return firmwareModel(string(product[:n]))
})

''' + src[src.index("// firmwareModel trims"):]
    if name in {"heaptrim_linux.go", "uilang_linux.go"}:
        src = replace(src, "libc.so.6", "libc.so.7")
    if name == "uilang_linux.go":
        src = replace(src, "Linux's LC_MESSAGES", "FreeBSD's LC_MESSAGES")
        src = replace(src, "const lcMessages = 5", "const lcMessages = 6")
    if name == "pointerwatch.go":
        src = replace(src, '\t"syscall"\n\t"time"\n\t"unsafe"', '\t"time"\n\n    "golang.org/x/sys/unix"')
        src = replace(src, "\tlinuxClockMonotonic = 1\n", "")
        src = src[:src.index("\tvar ts syscall.Timespec")] + '''    var ts unix.Timespec
    if err := unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts); err != nil {
''' + src[src.index("\t\treturn 0\n", src.index("\tvar ts syscall.Timespec")):]
    if name == "system.go":
        src = replace(src, '\t"syscall"\n', "")
        src = replace(src, '\tvar u syscall.Utsname\n\tif syscall.Uname(&u) != nil {', '''    release, err := unix.Sysctl("kern.osrelease")
    if err != nil {''')
        src = replace(src, '"github.com/ebitengine/purego"', '"github.com/ebitengine/purego"\n    "golang.org/x/sys/unix"')
        src = src[:src.index("\tvar b strings.Builder", src.index("func osVersion()"))] + '''    version, _, _ := strings.Cut(release, "-")
    major, rest, _ := strings.Cut(version, ".")
''' + src[src.index("\tminor, _, _ := strings.Cut(rest", src.index("func osVersion()")):]
    if name == "text_dispatch.go":
        src = replace(src, '"syscall"', '"syscall"\n    "unsafe"')
        src = replace(src, "Linux TID", "FreeBSD TID")
        src = replace(src, "int64(syscall.Gettid())", "gtkCurrentThreadID()")
        src += '''
// thr_self writes a C long. A process ID cannot distinguish the GTK and
// layout threads, and Pango operations must stay on the GTK thread.
func gtkCurrentThreadID() int64 {
    var tid int
    _, _, errno := syscall.RawSyscall(syscall.SYS_THR_SELF, uintptr(unsafe.Pointer(&tid)), 0, 0)
    if errno != 0 {
        panic(errno)
    }
    return int64(tid)
}
'''
    if name == "timezone.go":
        src = replace(src, '\t"syscall"\n', "")
        src = replace(src, '"github.com/ebitengine/purego"', '"github.com/ebitengine/purego"\n    "golang.org/x/sys/unix"')
        src = replace(src, "startInotifyTimeZoneWatcher", "startTimeZoneWatcher")
        src = replace(src, "tzStopInotify", "tzStopKqueue")
        src = replace(src, "inotify and D-Bus watchers", "kqueue and D-Bus watchers")
        src = src[:src.index("// Go reads the local zone")] + src[src.index("var linuxTimeZone"):]
        src = src[:src.index("// startTimeZoneWatcher watches")] + '''// Track replacements of /etc/localtime. Refresh compares the file's
// contents with the last value, so other changes in /etc have no effect.
func startTimeZoneWatcher(targetPath string, _ []string, onChange func()) (func(), error) {
    dir, err := os.Open(filepath.Dir(targetPath))
    if err != nil { return nil, err }
    kq, err := unix.Kqueue()
    if err != nil {
        dir.Close()
        return nil, err
    }
    unix.CloseOnExec(kq)
    changes := []unix.Kevent_t{
        {Ident: uint64(dir.Fd()), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE},
        {Ident: 1, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD | unix.EV_CLEAR},
    }
    if _, err := unix.Kevent(kq, changes, nil, nil); err != nil {
        dir.Close()
        unix.Close(kq)
        return nil, err
    }
    done := make(chan struct{})
    go func() {
        defer close(done)
        events := make([]unix.Kevent_t, 2)
        for {
            n, err := unix.Kevent(kq, nil, events, nil)
            if err == unix.EINTR { continue }
            if err != nil { return }
            for _, ev := range events[:n] {
                if ev.Filter == unix.EVFILT_USER { return }
                onChange()
            }
        }
    }()
    return sync.OnceFunc(func() {
        signal := []unix.Kevent_t{{Ident: 1, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}}
        for {
            if _, err := unix.Kevent(kq, signal, nil, nil); err != unix.EINTR { break }
        }
        <-done
        unix.Close(kq)
        dir.Close()
    }), nil
}
'''
    return src


# Reuse GTK's platform-independent code. Keep incompatible implementations
# separate, preserving the original backend and all of its build constraints.
for path in sorted(backend.glob("*.go")):
    if path.name.endswith(("_test.go", "_freebsd.go")) or path.name in {"updates.go", "updates_steam.go"}:
        continue
    source = path.read_text()
    if path.name in special:
        output = path.with_name(path.stem.removesuffix("_linux") + "_freebsd.go")
        code = adapt(path.name, source)
        formatted = subprocess.run(["gofmt"], input=code, text=True, capture_output=True)
        if formatted.returncode:
            sys.exit(f"{output}: {formatted.stderr}")
        output.write_text(formatted.stdout)
    elif path.name == "updates_none.go":
        new = source.replace(tag + " && !nsgo_steam && nsgo_noupdates",
                             "//go:build !nsgo_steam && (freebsd || (linux && !android && nsgo_noupdates))", 1)
        if source != new:
            path.write_text(new)
    elif source.startswith(tag):
        result = source.replace(tag, "//go:build (freebsd || (linux && !android))", 1)
        path.write_text(result.replace("//go:build (freebsd || (linux && !android))\n",
                                       "//go:build freebsd || (linux && !android)\n", 1))


tests = '''package linux

import (
    "os"
    "path/filepath"
    "runtime"
    "testing"
    "time"
)

func TestFreeBSDThreadIDs(t *testing.T) {
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    main := gtkCurrentThreadID()
    other := make(chan int64, 1)
    go func() { other <- gtkCurrentThreadID() }()
    if tid := <-other; main == 0 || tid == 0 || tid == main {
        t.Fatalf("expected distinct thread IDs, got %d and %d", main, tid)
    }
    if main != gtkCurrentThreadID() {
        t.Fatal("thread ID changed on locked OS thread")
    }
}

func TestFreeBSDSystemQueries(t *testing.T) {
    info, err := volumeDiskSpace(t.TempDir())
    if err != nil || info.Total <= 0 || info.Available < 0 || info.Available > info.Total {
        t.Fatalf("invalid disk space: %+v (%v)", info, err)
    }
    if v := osVersion(); v.Major == 0 {
        t.Fatalf("invalid kernel version: %+v", v)
    }
    if linuxMonotonicNow() <= 0 {
        t.Fatal("cannot read CLOCK_MONOTONIC")
    }
    if physicalMemoryGB() <= 0 {
        t.Fatal("cannot read hw.physmem")
    }
    // A firmware model is optional on VMs and in jails.
    t.Logf("firmware model: %q", hardwareModel())
}

func TestFreeBSDZoneWatcher(t *testing.T) {
    target := filepath.Join(t.TempDir(), "localtime")
    changed := make(chan struct{}, 1)
    stop, err := startTimeZoneWatcher(target, nil, func() {
        select {
        case changed <- struct{}{}:
        default:
        }
    })
    if err != nil { t.Fatal(err) }
    defer stop()
    if err := os.WriteFile(target, []byte("test"), 0600); err != nil { t.Fatal(err) }
    select {
    case <-changed:
    case <-time.After(3 * time.Second):
        t.Fatal("kqueue missed timezone file creation")
    }
    stop()
}
'''
(backend / "port_freebsd_test.go").write_text(
    subprocess.run(["gofmt"], input=tests, text=True, capture_output=True, check=True).stdout)
