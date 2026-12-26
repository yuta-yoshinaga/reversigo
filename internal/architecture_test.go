package internal

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/yuta-yoshinaga/reversigo"

var allowedLayers = map[string]map[string]bool{
	"domain":  {"domain": true},
	"usecase": {"domain": true, "usecase": true},
	"adapter": {"domain": true, "usecase": true, "adapter": true},
}

func allowedImport(file, imp string) bool {
	parts := strings.Split(filepath.ToSlash(file), "/")
	if len(parts) < 3 || parts[0] != "internal" {
		return true
	}
	layer := parts[1]
	if layer == "domain" || layer == "usecase" {
		if imp == "net/http" || imp == "encoding/json" || strings.HasPrefix(imp, "github.com/gorilla/") {
			return false
		}
	}
	if !strings.HasPrefix(imp, modulePath+"/") {
		return true
	}
	internalPath := strings.TrimPrefix(imp, modulePath+"/")
	if internalPath == "cmd" || strings.HasPrefix(internalPath, "cmd/") {
		return false
	}
	if !strings.HasPrefix(internalPath, "internal/") {
		return true
	}
	importedParts := strings.Split(strings.TrimPrefix(internalPath, "internal/"), "/")
	if len(importedParts) == 0 {
		return true
	}
	allowed, constrained := allowedLayers[layer]
	return !constrained || allowed[importedParts[0]]
}

func TestArchitectureImportRules(t *testing.T) {
	tests := []struct {
		name, file, imp string
		want            bool
	}{
		{"domain allows itself", "internal/domain/x.go", modulePath + "/internal/domain/x", true},
		{"domain allows standard library", "internal/domain/x.go", "fmt", true},
		{"usecase allows domain", "internal/usecase/x.go", modulePath + "/internal/domain/x", true},
		{"usecase allows itself", "internal/usecase/x.go", modulePath + "/internal/usecase/x", true},
		{"adapter allows domain", "internal/adapter/x.go", modulePath + "/internal/domain/x", true},
		{"adapter allows usecase", "internal/adapter/x.go", modulePath + "/internal/usecase/x", true},
		{"adapter allows itself", "internal/adapter/x.go", modulePath + "/internal/adapter/x", true},
		{"infrastructure is unrestricted", "internal/infrastructure/x.go", modulePath + "/internal/domain/x", true},
		{"domain to usecase", "internal/domain/x.go", modulePath + "/internal/usecase/x", false},
		{"domain to adapter", "internal/domain/x.go", modulePath + "/internal/adapter/x", false},
		{"domain to infrastructure", "internal/domain/x.go", modulePath + "/internal/infrastructure/x", false},
		{"usecase to adapter", "internal/usecase/x.go", modulePath + "/internal/adapter/x", false},
		{"usecase to infrastructure", "internal/usecase/x.go", modulePath + "/internal/infrastructure/x", false},
		{"adapter to infrastructure", "internal/adapter/x.go", modulePath + "/internal/infrastructure/x", false},
		{"domain to net/http", "internal/domain/x.go", "net/http", false},
		{"domain to encoding/json", "internal/domain/x.go", "encoding/json", false},
		{"usecase to gorilla", "internal/usecase/x.go", "github.com/gorilla/sessions", false},
		{"internal cannot import cmd", "internal/adapter/x.go", modulePath + "/cmd/server", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := allowedImport(tc.file, tc.imp); got != tc.want {
				t.Errorf("allowedImport(%q, %q)=%t want %t", tc.file, tc.imp, got, tc.want)
			}
		})
	}

	fset := token.NewFileSet()
	scanned := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || !strings.HasPrefix(path, "domain/") && !strings.HasPrefix(path, "usecase/") && !strings.HasPrefix(path, "adapter/") {
			return nil
		}
		scanned++
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, im := range file.Imports {
			imp := strings.Trim(im.Path.Value, "\"")
			if !allowedImport("internal/"+path, imp) {
				t.Errorf("forbidden dependency in file %s: import %s", path, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Without this floor, a moved directory would make the scan pass by checking nothing.
	if scanned < 10 {
		t.Fatalf("scanned %d layer files, want at least 10", scanned)
	}
}
