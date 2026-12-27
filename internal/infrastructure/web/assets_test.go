package web

import (
	"io"
	"maps"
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

// TestStorageKeys checks that the client saves its settings and its record
// under the keys it reads at startup.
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
	call := regexp.MustCompile(`storage\.(getItem|setItem)\(['"]([^'"]+)['"]`)
	for _, match := range call.FindAllStringSubmatch(string(body), -1) {
		counts[match[1]+" "+match[2]]++
	}
	want := map[string]int{"getItem appSetting-go": 1, "setItem appSetting-go": 2, "getItem record-go": 1, "setItem record-go": 1}
	if !maps.Equal(counts, want) {
		t.Errorf("storage calls = %v, want %v", counts, want)
	}
}
