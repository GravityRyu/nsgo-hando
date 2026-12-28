package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFreeBSDDesktop(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	downloads := filepath.Join(home, "Downloads")
	if err := os.Mkdir(downloads, 0o700); err != nil {
		t.Fatal(err)
	}
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		if alias := defaultAlias(cx); alias != "My FreeBSD" {
			t.Errorf("alias = %q", alias)
		}
		if model, typ := deviceProfile(cx); model != "FreeBSD" || typ != localsend.DeviceDesktop {
			t.Errorf("profile = %q, %v", model, typ)
		}
		if !hasFileManager(cx) || defaultReceiveDir(cx) != filepath.Join(downloads, "Hando") {
			t.Errorf("file manager = %t, receive folder = %q", hasFileManager(cx), defaultReceiveDir(cx))
		}
		if agent := statsAgent(cx.Env().OS()); !strings.Contains(agent, "FreeBSD") {
			t.Errorf("agent = %q", agent)
		}
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux, Locale: "en-US"}))
}
