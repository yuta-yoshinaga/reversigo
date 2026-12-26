package web

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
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

	_, menu, found := strings.Cut(page, `id="mTheme"`)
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

// TestSettingStorageKey checks that the client saves its settings under the
// key it reads at startup, in the source and in the minified file the page loads.
func TestSettingStorageKey(t *testing.T) {
	server := newTestServer(t)
	call := regexp.MustCompile(`storage\.(getItem|setItem)\(['"]([^'"]+)['"]`)
	for _, path := range []string{"/js/func.js", "/js/func.min.js"} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		counts := map[string]int{}
		for _, match := range call.FindAllStringSubmatch(string(body), -1) {
			counts[match[1]]++
			if match[2] != "appSetting-go" {
				t.Errorf("%s: %s uses key %q, want %q", path, match[1], match[2], "appSetting-go")
			}
		}
		if counts["getItem"] != 1 || counts["setItem"] != 2 {
			t.Errorf("%s: storage calls = %v, want 1 getItem and 2 setItem", path, counts)
		}
	}
}
