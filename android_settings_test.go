package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
)

func TestAndroidSettingsEditors(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	env := core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "en-US", ReduceMotion: true}
	app := androidApp(t, settings{Alias: "Pixel", ReceivePIN: "1234", Port: 53317, Locale: "en"},
		nsgotest.Size(320, 640), nsgotest.Environment(env))
	app.Press("id:open-settings")
	app.Press("id:settings-alias")
	app.Clear("id:settings-alias-input")
	app.Type("id:settings-alias-input", "Unsaved")
	app.Press("id:settings-alias-cancel")
	app.Press("id:settings-alias")
	if value := app.Find("id:settings-alias-input").Text; value != "Pixel" {
		t.Fatalf("cancelled edit reopened with %q", value)
	}
	app.Clear("id:settings-alias-input")
	app.Type("id:settings-alias-input", "Pixel 10")
	app.Press("id:settings-alias-apply")
	app.Find("id:settings-alias >> text:Pixel 10")

	app.Press("id:settings-port")
	env.KeyboardHeight = 300
	app.SetEnvironment(env)
	for _, id := range []string{"settings-port-input", "settings-port-apply", "settings-port-cancel"} {
		b := app.Find("id:" + id).Bounds()
		if b.Origin.Y < 0 || b.Size.Height < 48 || b.Origin.Y+b.Size.Height > 640-env.KeyboardHeight {
			t.Fatalf("%s obscured by the keyboard or too small: %v", id, b)
		}
	}
	app.Clear("id:settings-port-input")
	app.Type("id:settings-port-input", "65536")
	app.Submit("id:settings-port-input")
	app.Find("text:Enter a port from 1 to 65535.")
	if s := storedSettings(t, app); s.Port != 53317 {
		t.Fatalf("invalid port was saved: %d", s.Port)
	}
	app.Clear("id:settings-port-input")
	app.Type("id:settings-port-input", "4321")
	app.Submit("id:settings-port-input")
	app.Find("id:settings-port >> text:4321")
	env.KeyboardHeight = 0
	app.SetEnvironment(env)

	app.Find("id:settings-pin >> text:PIN required")
	app.Press("id:settings-pin")
	app.Clear("id:settings-pin-input")
	app.Press("id:settings-pin-apply")
	app.Find("id:settings-pin >> text:None")
	if s := storedSettings(t, app); s.Alias != "Pixel 10" || s.Port != 4321 || s.ReceivePIN != "" {
		t.Fatalf("unexpected saved settings: %+v", s)
	}
}

func TestAndroidSettingsChoices(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	app := androidApp(t, settings{Locale: "en", Protocol: localsend.ProtocolHTTPS, VerifyChecksums: true},
		nsgotest.Size(320, 640), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en-US", ReduceMotion: true}))
	app.Press("id:open-settings")
	if app.Exists("id:settings-dynamic-color") {
		t.Fatal("dynamic color shown without a system palette")
	}
	app.SetDynamicColors(&handoColors)
	for _, id := range []string{"settings-dynamic-color", "settings-dynamic-color-row", "settings-theme", "settings-send-dir", "settings-receive-dir"} {
		if size := app.Find("id:" + id).Frame.Size; size.Width < 48 || size.Height < 48 {
			t.Errorf("%s touch target: %v", id, size)
		}
	}
	app.Press("id:settings-dynamic-color-row")
	if s := storedSettings(t, app); !s.DynamicColorOff {
		t.Fatal("row did not turn off system colors")
	}
	app.Emit("id:settings-dynamic-color", "change", true)
	app.SetDynamicColors(nil)
	if app.Exists("id:settings-dynamic-color") || storedSettings(t, app).DynamicColorOff {
		t.Fatal("switch did not keep the preference when the palette went away")
	}
	app.Press("id:settings-theme")
	app.Press("id:settings-theme-2")
	app.Press("id:settings-protocol")
	app.Press("id:settings-protocol-1")
	app.Press("id:settings-quick-save-row")
	app.Press("id:settings-verify-checksums-row")
	app.Press("id:settings-usage-stats-row")
	app.Press("id:settings-language")
	app.Press("id:settings-language-2")
	app.WaitFor("text:收发文件夹", time.Second)
	app.Find("id:settings-theme >> text:深色")
	if s := storedSettings(t, app); s.Appearance != "dark" || s.Protocol != localsend.ProtocolHTTP ||
		!s.QuickSave || s.VerifyChecksums || !s.StatsOff || s.Locale != "zh-Hans" {
		t.Fatalf("unexpected settings: %+v", s)
	}
}
