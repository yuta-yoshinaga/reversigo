package web

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	assetTag = regexp.MustCompile(`<(?:script|link|img)\b[^>]*?\b(?:src|href)="([^"]+)"`)
	cssURL   = regexp.MustCompile(`url\(\s*["']?([^"')]+)["']?\s*\)`)
)

// localPath resolves ref against the file that contains it. It reports false
// for data URIs and files on other hosts.
func localPath(t *testing.T, base, ref string) (string, bool) {
	t.Helper()
	baseURL, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse %q: %v", base, err)
	}
	target, err := baseURL.Parse(ref)
	if err != nil {
		t.Fatalf("parse %q: %v", ref, err)
	}
	return target.Path, target.Scheme == "" && target.Host == ""
}

// TestIndexPageAssetsExist checks every local file the page's tags load, the
// files its style sheets load, and the theme style sheets that func.js builds
// from the setting dialog's values. Files loaded by a theme are not checked.
func TestIndexPageAssetsExist(t *testing.T) {
	server := newTestServer(t)
	fetch := func(path string) string {
		t.Helper()
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer func() { _ = response.Body.Close() }()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if response.StatusCode != http.StatusOK || len(body) == 0 {
			t.Errorf("GET %s = %d with %d bytes, want 200 with content", path, response.StatusCode, len(body))
			return ""
		}
		return string(body)
	}

	page := fetch("/")
	tags := assetTag.FindAllStringSubmatch(page, -1)
	if len(tags) == 0 {
		t.Fatal("the page loads no assets")
	}
	for _, tag := range tags {
		path, local := localPath(t, "/", tag[1])
		if !local {
			continue
		}
		body := fetch(path)
		if !strings.HasSuffix(path, ".css") {
			continue
		}
		for _, match := range cssURL.FindAllStringSubmatch(body, -1) {
			if file, local := localPath(t, path, match[1]); local {
				fetch(file)
			}
		}
	}

	var manifest struct {
		Icons []struct{ Src string }
	}
	if err := json.Unmarshal([]byte(fetch("/manifest.json")), &manifest); err != nil || len(manifest.Icons) == 0 {
		t.Fatalf("manifest.json has %d icons, error %v", len(manifest.Icons), err)
	}
	for _, icon := range manifest.Icons {
		fetch("/" + icon.Src)
	}
	// The preview picture needs a whole URL, because other sites load it.
	picture := regexp.MustCompile(`property="og:image" content="https://reversigo\.onrender\.com(/[^"]+)"`).FindStringSubmatch(page)
	if picture == nil {
		t.Fatal("the page has no preview picture")
	}
	fetch(picture[1])

	_, menu, found := strings.Cut(fetch("/js/markup.js"), `id="mTheme"`)
	if !found {
		t.Fatal("the page has no theme menu")
	}
	menu, _, _ = strings.Cut(menu, `class="appMenuGrp`)
	themes := regexp.MustCompile(`value="([^"]+)"`).FindAllStringSubmatch(menu, -1)
	if len(themes) == 0 {
		t.Fatal("the theme menu has no themes")
	}
	for _, theme := range themes {
		fetch("/css/theme/" + theme[1] + "/bootstrap.min.css")
	}
}

// TestStorageKeys checks that the client saves its settings and its record
// under the keys it reads at startup. The browser tests check the whole keys.
func TestStorageKeys(t *testing.T) {
	server := newTestServer(t)
	response, err := http.Get(server.URL + "/js/func.js")
	if err != nil {
		t.Fatalf("GET func.js: %v", err)
	}
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatalf("read func.js: %v", err)
	}
	counts := map[string]int{}
	call := regexp.MustCompile(`storage\.(getItem|setItem|removeItem)\('([^']+)' \+ siteOptions\.storage`)
	for _, match := range call.FindAllStringSubmatch(string(body), -1) {
		counts[match[1]+" "+match[2]]++
	}
	want := map[string]int{"getItem appSetting-": 1, "setItem appSetting-": 1, "getItem record-": 1, "setItem record-": 1, "removeItem record-": 1}
	if !maps.Equal(counts, want) {
		t.Errorf("storage calls = %v, want %v", counts, want)
	}
}

// TestAssetsAreRevalidated checks that a browser asks for changes before it uses
// a stored file. An unchanged file is not sent again, and a changed one is, even
// when a rollback made it older.
func TestAssetsAreRevalidated(t *testing.T) {
	dir := t.TempDir()
	app, err := NewReversiWeb(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	deploy := func(content string, modified time.Time) {
		t.Helper()
		for _, name := range []string{"index.html", "func.js"} {
			file := filepath.Join(dir, name)
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(file, modified, modified); err != nil {
				t.Fatal(err)
			}
		}
	}
	now := time.Now()
	for _, path := range []string{"/", "/func.js"} {
		stored := http.Header{}
		get := func(status int, body string) {
			t.Helper()
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("If-None-Match", stored.Get("ETag"))
			request.Header.Set("If-Modified-Since", stored.Get("Last-Modified"))
			response := httptest.NewRecorder()
			app.Handler().ServeHTTP(response, request)
			if response.Code != status || response.Body.String() != body {
				t.Errorf("GET %s = %d %q, want %d %q", path, response.Code, response.Body, status, body)
			}
			if got := response.Header().Get("Cache-Control"); got != "no-cache" {
				t.Errorf("GET %s: Cache-Control = %q, want no-cache", path, got)
			}
			stored = response.Header()
		}
		deploy("new", now)
		get(http.StatusOK, "new")
		get(http.StatusNotModified, "")
		stored.Set("Last-Modified", now.UTC().Format(http.TimeFormat))
		deploy("old", now.Add(-time.Hour))
		get(http.StatusOK, "old")
	}
}
