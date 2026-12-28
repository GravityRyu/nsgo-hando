package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
)

func checkTransferTargets(t *testing.T, app *nsgotest.App, ids ...string) {
	t.Helper()
	for _, id := range ids {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Size.Width < 48 || frame.Size.Height < 48 || frame.Origin.X < 0 || frame.Origin.X+frame.Size.Width > 320 {
			t.Errorf("target %s on a 320dp phone: %+v", id, frame)
		}
	}
}

func TestAndroidDialogSystemInsets(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	env := core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "en-US", ReduceMotion: true,
		SafeArea: core.Edges{Top: 24, Bottom: 48}}
	app := androidApp(t, settings{Locale: "en"}, nsgotest.Size(360, 800), nsgotest.Environment(env))
	check := func(id string) {
		t.Helper()
		frame := app.Find("id:" + id).WindowFrame()
		want := 800 - max(env.SafeArea.Bottom, env.KeyboardHeight) - 16
		if got := frame.Origin.Y + frame.Size.Height; got != want {
			t.Errorf("%s bottom = %v, want %v with navigation %v and keyboard %v", id, got, want, env.SafeArea.Bottom, env.KeyboardHeight)
		}
	}
	app.Press("id:open-settings")
	app.Press("id:settings-theme")
	check("settings-theme-cancel")
	app.Press("id:settings-theme-cancel")
	app.Press("id:settings-alias")
	for _, height := range []core.Points{0, 340, 0} {
		env.KeyboardHeight = height
		app.SetEnvironment(env)
		check("settings-alias-apply")
		frame := app.Find("id:settings-alias-input").Bounds()
		if frame.Size.Height < 56 || frame.Origin.Y < env.SafeArea.Top || frame.Origin.Y+frame.Size.Height > app.Find("id:settings-alias-apply").Bounds().Origin.Y {
			t.Errorf("input clipped at keyboard height %v: %+v", height, frame)
		}
	}
}

func TestAndroidSendSheetFitsPhone(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	app := androidApp(t, settings{Locale: "en"}, nsgotest.Size(320, 640),
		nsgotest.Storage(map[string]string{"favorites": `[{"alias":"A phone with a long name","fingerprint":"0123","protocol":"http"}]`}))
	app.PickFiles = func(nsgotest.FilePick) []core.File {
		return []core.File{{Name: strings.Repeat("x", 60) + ".txt", Path: "example.txt", Size: 5}}
	}
	app.Press("id:device-0123")
	app.Advance(time.Second)
	checkTransferTargets(t, app, "choose-files", "choose-folder", "send-message", "send-cancel", "send-submit")
	if app.Find("id:send-submit").Style.Transition.Duration == 0 {
		t.Error("send button has no press feedback")
	}
	app.SetEnvironment(core.Environment{OS: core.OSAndroid, Locale: "en-US", ReduceMotion: true})
	if app.Find("id:send-submit").Style.Transition.Duration != 0 {
		t.Error("send button still animates with reduced motion")
	}
	app.Press("id:choose-files")
	app.Advance(time.Second)
	checkTransferTargets(t, app, "clear-files", "remove-file")
	app.Press("id:remove-file")
	app.Find("text:No files chosen yet")
}

func TestAndroidReceiveOnlyCheckedFiles(t *testing.T) {
	port := freePort(t)
	dir := t.TempDir()
	app := androidApp(t, settings{Locale: "en", Port: port, Protocol: localsend.ProtocolHTTP, ReceiveDir: dir},
		nsgotest.Size(320, 640), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en-US", ReduceMotion: true}))
	waitServer(t, port)
	client := localsend.NewClient(nil)
	defer client.Close()
	to := localsend.Device{IP: "127.0.0.1", Protocol: localsend.ProtocolHTTP, Port: port}
	from := newPeer(t).self()
	files := []localsend.File{{ID: "yes", FileName: "yes.txt", Size: 2}, {ID: "no", FileName: "no.txt", Size: 7}}
	answered := make(chan prepared, 1)
	go func() {
		res, err := client.PrepareUpload(t.Context(), to, from, files, "")
		answered <- prepared{response: res, err: err}
	}()
	app.WaitFor("id:incoming-dialog", 5*time.Second)
	checkTransferTargets(t, app, "incoming-decline", "incoming-accept", "incoming-favorite", "incoming-file-no >> id:incoming-check")
	app.Press("id:incoming-favorite")
	if !app.Find("id:incoming-favorite").Props.Selected || app.Find("id:incoming-file-no").Style.Transition.Duration != 0 {
		t.Error("selection should still update with motion disabled")
	}
	app.Press("id:incoming-file-no >> id:incoming-check")
	app.Press("id:incoming-file-yes >> id:incoming-check")
	app.Find("text:No files selected.")
	if !app.Find("id:incoming-accept").Props.Disabled {
		t.Fatal("accepting an empty selection would save every file")
	}
	app.Press("id:incoming-file-yes >> id:incoming-check")
	app.Find("text:1 of 2 selected")
	app.Press("id:incoming-accept")
	answer := waitPrepared(t, answered)
	if answer.err != nil || len(answer.response.Files) != 1 || answer.response.Files["yes"] == "" {
		t.Fatalf("accepted the wrong files: %+v", answer)
	}
	app.Emit("id:tab-bar", "change", 1)
	app.WaitFor("id:transfer-progress", time.Second)
	checkTransferTargets(t, app, "cancel-transfer")
	if app.Find("id:transfer-progress").Children[0].Children[0].Style.Transition.Duration != 0 {
		t.Error("progress still animates with reduced motion")
	}
	if err := client.Upload(t.Context(), to, answer.response.SessionID, "yes", answer.response.Files["yes"], io.NopCloser(strings.NewReader("ok")), 2, nil); err != nil {
		t.Fatal(err)
	}
	app.WaitFor("text:Completed", 5*time.Second)
	checkTransferTargets(t, app, "open-received")
	if data, err := os.ReadFile(filepath.Join(dir, "yes.txt")); err != nil || string(data) != "ok" {
		t.Fatalf("saved %q: %v", data, err)
	}
}
