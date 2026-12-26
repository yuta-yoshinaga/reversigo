package web

import (
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRemoveExpiredSessions(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	ttl := 24 * time.Hour
	for name, age := range map[string]time.Duration{"session_expired": ttl + time.Nanosecond, "session_boundary": ttl, "session_fresh": ttl - time.Nanosecond, "other_old": ttl + time.Hour} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("session"), 0o600); err != nil {
			t.Fatal(err)
		}
		stamp := now.Add(-age)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	oldDir := filepath.Join(dir, "session_directory")
	if err := os.Mkdir(oldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	stamp := now.Add(-ttl - time.Hour)
	if err := os.Chtimes(oldDir, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "link-target")
	if err := os.WriteFile(target, []byte("target"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(target, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "session_link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(link, stamp, stamp); err != nil {
		t.Fatal(err)
	}

	removed, err := removeExpiredSessions(dir, now, ttl)
	if err != nil || removed != 1 {
		t.Fatalf("removeExpiredSessions() = (%d, %v), want (1, nil)", removed, err)
	}
	for _, name := range []string{"session_expired"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s still exists, stat error=%v", name, err)
		}
	}
	for _, name := range []string{"session_boundary", "session_fresh", "other_old", "session_directory", "session_link", "link-target"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s was changed or removed: %v", name, err)
		}
	}
}

func TestRemoveExpiredSessionsMissingDirectory(t *testing.T) {
	if _, err := removeExpiredSessions(filepath.Join(t.TempDir(), "missing"), time.Now(), time.Hour); err == nil {
		t.Fatal("removeExpiredSessions() error=nil, want missing directory error")
	}
}

func TestNewReversiWebDefaultSessionDirectory(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	app, err := NewReversiWeb("../../../public", "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(os.TempDir(), "reversigo-sessions")
	if app.sessionDir != want {
		t.Fatalf("sessionDir=%q, want %q", app.sessionDir, want)
	}
	info, err := os.Stat(want)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("session directory permissions=%#o, want 0700", info.Mode().Perm())
	}
	entries, err := os.ReadDir(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("probe files remain: %v", entries)
	}
}

func TestNewServerTimeouts(t *testing.T) {
	app, err := NewReversiWeb("../../../public", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := app.newServer(":0")
	if server.ReadHeaderTimeout != 10*time.Second || server.ReadTimeout != 30*time.Second || server.WriteTimeout != 60*time.Second || server.IdleTimeout != 180*time.Second {
		t.Fatalf("server timeouts = (%v, %v, %v, %v)", server.ReadHeaderTimeout, server.ReadTimeout, server.WriteTimeout, server.IdleTimeout)
	}
}

func TestServeCleansExpiredSessionsAndStopsWithListener(t *testing.T) {
	dir := t.TempDir()
	app, err := NewReversiWeb("../../../public", dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for name, age := range map[string]time.Duration{"session_old": 25 * time.Hour, "session_recent": 2 * time.Hour} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("session"), 0o600); err != nil {
			t.Fatal(err)
		}
		stamp := now.Add(-age)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- app.serve(ln) }()
	client := &http.Client{Timeout: time.Second}
	res, err := client.Get("http://" + ln.Addr().String() + "/")
	if err != nil {
		_ = ln.Close()
		t.Fatalf("GET /: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET / status=%d, want 200", res.StatusCode)
	}
	oldPath := filepath.Join(dir, "session_old")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(oldPath); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatal("expired session was not removed within 5 seconds")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(dir, "session_recent")); err != nil {
		t.Fatalf("recent session was removed: %v", err)
	}
	_ = ln.Close()
	select {
	case err := <-serveDone:
		if err == nil {
			t.Fatal("serve() error=nil after listener closed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve() did not return after listener closed")
	}
}

func TestNewReversiWebRejectsUnwritableSessionDirectory(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("permission-bit write check is unreliable as root or on Windows")
	}
	dir := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Errorf("restore permissions: %v", err)
		}
	}()
	if _, err := NewReversiWeb("../../../public", dir); err == nil {
		t.Fatal("NewReversiWeb() error=nil for unwritable session directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("probe files remain: %v", entries)
	}
}
