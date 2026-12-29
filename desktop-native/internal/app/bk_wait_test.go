package app

import (
	"errors"
	"image/png"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/api"
)

func TestBkCredentialWaitPanel(t *testing.T) {
	a := New()
	t.Cleanup(a.Close)
	a.SetBackendCredentialWait(true)
	a.bkOverdue.Store(true) // an OS prompt is not a timed-out server
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	for _, s := range []string{"Waiting for system credential-store authorization", "Retry", "Open Log Folder"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q: %v", s, tt.Texts())
		}
	}
	if a.bkStuck() || tt.HasText("The Alma server isn't answering") {
		t.Fatal("authorization wait was mislabeled as a stuck backend")
	}
	bkShot(t, tt, "credential-wait")
}

func TestBkCredentialWaitRestartsServerDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &App{}
		a.BackendDeadline()
		time.Sleep(8 * time.Second)
		a.SetBackendCredentialWait(true)
		time.Sleep(40 * time.Second)
		synctest.Wait()
		if a.bkOverdue.Load() || a.bkStuck() {
			t.Fatal("the server startup deadline ran during authorization")
		}
		a.SetBackendCredentialWait(false)
		time.Sleep(29 * time.Second)
		if a.bkStuck() {
			t.Fatal("the backend did not get a fresh startup budget")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if !a.bkStuck() {
			t.Fatal("the normal backend deadline stopped working after authorization")
		}
	})
}

// X: DgdOahd58462: a backend that never answers ends in a panel with Retry
// and the log folder, not a spinner for good.
func TestBkStuckPanel(t *testing.T) {
	a := New()
	a.current = ""
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if !tt.HasText("Starting the Alma server…") || tt.HasText("Retry") {
		t.Fatalf("before the deadline: %v", tt.Texts())
	}
	a.bkOverdue.Store(true)
	tt.Frame()
	for _, s := range []string{"The Alma server isn't answering", "Retry", "Open log folder"} {
		if !tt.HasText(s) {
			t.Fatalf("no %q: %v", s, tt.Texts())
		}
	}
	bkShot(t, tt, "stuck")

	// Connected, the chat list in: the panel goes, though overdue.
	a.threadsReady = true
	a.client = api.NewClient("http://127.0.0.1:1")
	tt.Frame()
	if tt.HasText("The Alma server isn't answering") {
		t.Fatalf("panel with the chats loaded: %v", tt.Texts())
	}

	// A server that did not start says why, with the same ways out.
	b := New()
	b.SetBackendError(errors.New("alma-server exited during startup: exit status 1"))
	tb := ui.NewTester(b.View, 1200, 800)
	tb.Frame()
	for _, s := range []string{"The Alma server didn't start", "alma-server exited during startup: exit status 1", "Retry", "Open log folder"} {
		if !tb.HasText(s) {
			t.Fatalf("no %q: %v", s, tb.Texts())
		}
	}
	bkShot(t, tb, "error")
}

func bkShot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("ALMA_BK_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(dir + "/bk-" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}
