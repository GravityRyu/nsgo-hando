package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
)

func TestAndroidPhoneNavigation(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("the headless driver simulates Android tab events")
	}
	t.Setenv("LOCALSEND_OFFLINE", "1")
	app := nsgotest.Start(t, Root, nsgotest.Size(320, 680),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en-US", ReduceMotion: true}),
		nsgotest.Storage(map[string]string{
			"settings":  `{"alias":"My Android phone","locale":"en","appearance":"dark"}`,
			"favorites": `[{"alias":"A phone with a long name","deviceModel":"Example phone","deviceType":"mobile","fingerprint":"0123","protocol":"http"}]`,
		}))
	for _, id := range []string{"refresh", "open-settings", "favorite-device"} {
		if size := app.Find("id:" + id).Frame.Size; size.Width < 48 || size.Height < 48 {
			t.Errorf("%s target: %v", id, size)
		}
	}
	app.Press("id:open-settings")
	app.Find("id:settings-page")
	app.Emit("id:tab-bar", "change", 1)
	app.Press("id:empty-nearby")
	app.Find("id:device-0123 >> text:HTTP")
	app.Press("id:device-0123")
	app.Press("id:send-cancel")
	app.Press("id:favorite-device")
	app.Find("id:nearby-empty")
}

func TestAndroidReceiverStatus(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("the headless driver simulates Android's interface list")
	}
	t.Setenv("LOCALSEND_OFFLINE", "1")
	for _, tc := range []struct {
		name  string
		hosts []string
		want  string
	}{
		{"no address", nil, "Ready to receive · Port 53317"},
		{"known address", []string{"192.168.1.23"}, "Receiving on 192.168.1.23:53317"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phone := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				a := newApp(cx)
				a.offline = false
				a.hosts = core.NewMemoFunc(cx, func() []string { return tc.hosts }, nil)
				a.nodeReady.Set(true)
				return a.view(cx, false)
			}, nsgotest.Size(390, 800), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en-US"}))
			phone.Find("id:this-device >> text:" + tc.want)
			phone.Press("id:open-settings")
			phone.Find("id:settings-page >> text:" + tc.want)
		})
	}
}

func TestAndroidMaterialColors(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	env := core.Environment{OS: core.OSAndroid, Locale: "en-US", ReduceMotion: true}
	phone := androidApp(t, settings{Alias: "Pixel", Locale: "en"}, nsgotest.Size(390, 840), nsgotest.Environment(env))
	home := phone.Find("id:nearby-page").ID
	check := func(want core.ColorScheme) {
		t.Helper()
		if phone.FindMounted("id:nearby-page").ID != home {
			t.Fatal("color change remounted the nearby page")
		}
		if got := phone.FindMounted("id:this-device").Style.Background; got != want.PrimaryContainer {
			t.Errorf("receiver %08x, want %08x", got, want.PrimaryContainer)
		}
		if got := phone.FindMounted("id:this-device-icon").Style.Background; got != want.Primary {
			t.Errorf("primary %08x, want %08x", got, want.Primary)
		}
		if got := phone.FindMounted("id:this-device >> text:Pixel").TextStyle.Color; got != want.OnPrimaryContainer {
			t.Errorf("name %08x, want %08x", got, want.OnPrimaryContainer)
		}
		bar := phone.FindMounted("id:tab-bar").NativeProps
		if bar["indicator"] != float64(want.SecondaryContainer) || bar["activeContent"] != float64(want.OnSecondaryContainer) {
			t.Errorf("native tab colors %v / %v don't follow the scheme", bar["indicator"], bar["activeContent"])
		}
	}
	check(handoColors.Light)
	system := handoColors
	system.Light.Primary, system.Light.PrimaryContainer, system.Light.OnPrimaryContainer = core.RGB(0x4046a1), core.RGB(0xe1e2ff), core.RGB(0x11112a)
	system.Light.SecondaryContainer, system.Light.OnSecondaryContainer = core.RGB(0xd3daff), core.RGB(0x101550)
	system.Dark.Primary, system.Dark.PrimaryContainer, system.Dark.OnPrimaryContainer = core.RGB(0xc4b9ff), core.RGB(0x402786), core.RGB(0xe4dfff)
	phone.SetDynamicColors(&system)
	check(system.Light)
	system.Light.PrimaryContainer = core.RGB(0xffdaed)
	phone.SetDynamicColors(&system)
	check(system.Light)
	phone.Press("id:open-settings")
	phone.Press("id:settings-dynamic-color-row")
	check(handoColors.Light)
	env.DynamicColors, env.Dark = &system, true
	phone.SetEnvironment(env)
	check(handoColors.Dark)
	phone.Press("id:settings-dynamic-color-row")
	check(system.Dark)
	phone.SetDynamicColors(nil)
	check(handoColors.Dark)
}

func TestAndroidDiscoveryAndFavorite(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("simulated discovery and reduced motion")
	}
	t.Setenv("LOCALSEND_OFFLINE", "1")
	env := core.Environment{OS: core.OSAndroid, Locale: "en-US"}
	phone := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a := newApp(cx)
		a.refreshing.Set(true)
		a.networkErr.Set("Wi-Fi")
		a.addDevice(localsend.Device{Alias: "Laptop", Fingerprint: "C0DE", IP: "192.168.1.10", Protocol: localsend.ProtocolHTTPS})
		return a.view(cx, false)
	}, nsgotest.Size(390, 840), nsgotest.Environment(env))
	if size := phone.Find("id:network-warning-close").Frame.Size; size.Width < 48 || size.Height < 48 {
		t.Fatalf("close target %v", size)
	}
	phone.Press("id:network-warning-close")
	if !phone.Find("id:discovery-wave").Style.Animation.Active() {
		t.Error("no active discovery animation")
	}
	button := phone.Find("id:favorite-device").ID
	phone.Press("id:favorite-device")
	phone.Advance(300 * time.Millisecond)
	if v := phone.Find("id:favorite-device"); v.ID != button || !v.Props.Selected {
		t.Error("the favorite star should update in place")
	}
	env.ReduceMotion = true
	phone.SetEnvironment(env)
	if phone.Exists("id:discovery-wave") || !phone.Exists("id:refreshing") {
		t.Error("reduced motion must hide the wave and keep the search status")
	}
	phone.Press("id:favorite-device")
	if phone.Find("id:favorite-device").Props.Selected {
		t.Error("favorite stayed selected with reduced motion")
	}
}
