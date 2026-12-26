package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// TestIndexPageAssetsExist checks every local file the page loads, including
// the theme style sheets that func.js builds from the setting dialog's values.
func TestIndexPageAssetsExist(t *testing.T) {
	server := newTestServer(t)
	get := func(path string) (int, string) {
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
		return response.StatusCode, string(body)
	}

	_, page := get("/")
	var paths []string
	for _, match := range regexp.MustCompile(`(?:src|href)="\./([^"]+)"`).FindAllStringSubmatch(page, -1) {
		paths = append(paths, "/"+match[1])
	}
	if len(paths) < 10 {
		t.Fatalf("found only %d local assets in the page: %v", len(paths), paths)
	}

	_, themes, found := strings.Cut(page, `id="mTheme"`)
	if !found {
		t.Fatal("the page has no theme menu")
	}
	themes, _, _ = strings.Cut(themes, `class="appMenuGrp`)
	names := regexp.MustCompile(`value="([A-Z][a-z]+)"`).FindAllStringSubmatch(themes, -1)
	if len(names) == 0 {
		t.Fatal("the theme menu has no themes")
	}
	for _, name := range names {
		paths = append(paths, "/css/theme/"+name[1]+"/bootstrap.min.css")
	}

	for _, path := range paths {
		if status, body := get(path); status != http.StatusOK || body == "" {
			t.Errorf("GET %s = %d with %d bytes, want 200 with content", path, status, len(body))
		}
	}
	t.Logf("checked %d assets, %d of them themes", len(paths), len(names))
}
