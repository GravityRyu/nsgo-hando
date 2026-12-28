package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-hando/internal/localsend"
)

func TestAndroidFolderSettings(t *testing.T) {
	t.Setenv("LOCALSEND_OFFLINE", "1")
	tree := newDocumentTree(t)
	app := androidApp(t, settings{Locale: "en"})
	skipIfNoSidebar(t, app)
	app.Press("id:nav-settings")
	app.WaitFor("id:settings-send-dir >> text:System default", 2*time.Second)
	app.WaitFor("id:settings-receive-dir >> text:App folder", 2*time.Second)

	dir := tree.directory(false)
	app.PickDirectories = func(r nsgotest.DirectoryPick) []core.Directory {
		if !r.Persist || r.Limit != 1 || r.Write != dir.Writable {
			t.Errorf("unexpected pick %+v", r)
		}
		return []core.Directory{dir}
	}
	app.Press("id:settings-send-dir")
	app.WaitFor("id:settings-send-dir >> text:Download", 2*time.Second)
	if s := storedSettings(t, app); s.SendFolder != dir.Token || s.SendFolderName != dir.Name || s.ReceiveFolder != "" {
		t.Fatalf("settings %+v", s)
	}

	// The system may withhold a persistent grant or the user may cancel.
	old := dir
	dir.Token = ""
	app.Press("id:settings-send-dir")
	app.WaitFor("text:That folder cannot be used on this platform.", 2*time.Second)
	pick := app.PickDirectories
	app.PickDirectories = nil
	app.Press("id:settings-send-dir")
	if s := storedSettings(t, app); s.SendFolder != old.Token || len(app.ReleasedDirectories) != 0 {
		t.Fatalf("lost the previous folder %+v, released %v", s, app.ReleasedDirectories)
	}
	app.PickDirectories = pick

	// Both settings may use a single system grant, with different NSGo tokens.
	dir = tree.directory(true)
	app.Press("id:settings-receive-dir")
	app.WaitFor("id:settings-receive-dir >> text:Download", 2*time.Second)
	app.Press("id:settings-reset-send-folder")
	app.WaitFor("id:settings-send-dir >> text:System default", 2*time.Second)
	if s := storedSettings(t, app); s.SendFolder != "" || s.SendFolderName != "" || s.ReceiveFolder != "rw:"+dir.Token || len(app.ReleasedDirectories) != 0 {
		t.Fatalf("resetting send affected receive %+v, released %v", s, app.ReleasedDirectories)
	}
	dir = tree.directory(false)
	app.Press("id:settings-send-dir")
	app.Press("id:settings-reset-folder")
	app.WaitFor("id:settings-receive-dir >> text:App folder", 2*time.Second)
	if s := storedSettings(t, app); s.SendFolder != dir.Token || s.ReceiveFolder != "" || len(app.ReleasedDirectories) != 0 {
		t.Fatalf("resetting receive affected send %+v, released %v", s, app.ReleasedDirectories)
	}
	dir.Name, dir.Token = "Pictures", "content://tree/pictures"
	app.Press("id:settings-send-dir")
	app.WaitFor("id:settings-send-dir >> text:Pictures", 2*time.Second)
	if got := app.ReleasedDirectories; len(got) != 1 || got[0] != old.Token {
		t.Fatalf("replaced send grant, released %v", got)
	}
}

func TestAndroidSendPickerUsesSavedFolder(t *testing.T) {
	port := freePort(t)
	tree := newDocumentTree(t)
	dir := tree.directory(false)
	if err := os.WriteFile(filepath.Join(tree.dir, "private.txt"), []byte("never selected"), 0o600); err != nil {
		t.Fatal(err)
	}
	app := androidApp(t, settings{Port: port, Protocol: localsend.ProtocolHTTP, Locale: "en",
		SendFolder: dir.Token, SendFolderName: dir.Name},
		func(app *nsgotest.App) { app.PersistedDirectories = map[string]core.Directory{dir.Token: dir} })
	p := newPeer(t)
	p.registerWith(t, port)
	app.WaitFor("text:Phone", 5*time.Second)
	app.Press("id:device-" + shortFingerprint(p.fingerprint))
	app.WaitFor("id:send-dialog", 2*time.Second)
	app.Press("id:choose-folder")
	app.Press("id:choose-files")
	app.WaitFor("text:No files chosen yet", 2*time.Second)
	if got := app.DirectoryPicks; len(got) != 1 || got[0].Start != dir.Token || got[0].Write || got[0].Persist {
		t.Fatalf("folder picker %+v", got)
	}
	if got := app.FilePicks; len(got) != 1 || got[0].Start != dir.Token {
		t.Fatalf("file picker %+v", got)
	}

	// Losing the starting folder must not block an explicit selection elsewhere.
	delete(app.PersistedDirectories, dir.Token)
	chosen := filepath.Join(t.TempDir(), "chosen.txt")
	if err := os.WriteFile(chosen, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	app.PickFiles = func(pick nsgotest.FilePick) []core.File {
		if pick.Start != "" {
			t.Errorf("picker still starts in %q after revocation", pick.Start)
		}
		return []core.File{{Name: "chosen.txt", Path: chosen, Size: 5}}
	}
	app.Press("id:choose-files")
	app.WaitFor("text:chosen.txt", 2*time.Second)
	app.WaitFor("text:Hando can no longer open this folder. Choose it again in Settings.", 2*time.Second)
	app.Press("id:send-submit")
	app.Press("id:nav-transfers")
	app.WaitFor("text:Completed", 5*time.Second)
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.offered) != 1 || len(p.files) != 1 {
		t.Fatalf("offered %+v, got %+v", p.offered, p.files)
	}
	for id, f := range p.offered {
		if f.FileName != "chosen.txt" || string(p.files[id]) != "hello" {
			t.Fatalf("peer got %q with %q", f.FileName, p.files[id])
		}
	}
}
