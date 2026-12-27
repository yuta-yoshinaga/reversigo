package internal

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

// TestContractNamesEverything compares the names in docs/page-server-contract.md
// with the commands, events and settings in the code, in both directions.
func TestContractNamesEverything(t *testing.T) {
	content, err := os.ReadFile("../docs/page-server-contract.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(content)

	var settings []string
	for _, field := range reflect.VisibleFields(reflect.TypeFor[domain.ReversiSetting]()) {
		settings = append(settings, field.Name)
	}
	// MasuCntMenu is described below the table, because it does not affect the game.
	if !strings.Contains(doc, "`MasuCntMenu`") {
		t.Error("the contract does not mention MasuCntMenu")
	}
	settings = slices.DeleteFunc(settings, func(name string) bool { return name == "MasuCntMenu" })
	documentedSettings := tableNames(t, doc, "| Field |")
	// The table names these two where it explains GameSpd.
	for _, name := range []string{"PlayCpuInterVal", "PlayDrawInterVal"} {
		if strings.Contains(doc, "`"+name+"`") {
			documentedSettings = append(documentedSettings, name)
		}
	}

	for _, test := range []struct {
		name            string
		code, documents []string
	}{
		{"commands", caseStrings(t, "adapter/controller/ReversiWebController.go"), tableNames(t, doc, "| `func` |")},
		{"events", eventKinds(t, "domain/ReversiEvent.go"), tableNames(t, doc, "| `Function` |")},
		{"settings", settings, documentedSettings},
	} {
		t.Run(test.name, func(t *testing.T) {
			if len(test.code) == 0 {
				t.Fatal("found no names in the code")
			}
			slices.Sort(test.code)
			slices.Sort(test.documents)
			if !slices.Equal(test.code, test.documents) {
				t.Errorf("code has     %v\ncontract has %v", test.code, test.documents)
			}
		})
	}
}

// TestContractListsAssets compares the files that a host page has to load with
// those that index.html loads, in the same order.
func TestContractListsAssets(t *testing.T) {
	contract, err := os.ReadFile("../docs/page-server-contract.md")
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile("../public/index.html")
	if err != nil {
		t.Fatal(err)
	}
	var loaded []string
	for _, match := range regexp.MustCompile(`(?:src|href)="\./((?:css|js)/[^"]+)"`).FindAllStringSubmatch(string(index), -1) {
		loaded = append(loaded, match[1])
	}
	if len(loaded) == 0 {
		t.Fatal("index.html loads no files")
	}
	if documented := tableNames(t, string(contract), "| File |"); !slices.Equal(loaded, documented) {
		t.Errorf("index.html loads   %v\ncontract documents %v", loaded, documented)
	}
}

// tableNames returns the names in backquotes in the first column of the table
// that starts with header.
func tableNames(t *testing.T, doc, header string) []string {
	t.Helper()
	_, table, found := strings.Cut(doc, "\n"+header)
	if !found {
		t.Fatalf("the contract has no table %q", header)
	}
	var names []string
	for _, row := range strings.Split(table, "\n")[2:] {
		if !strings.HasPrefix(row, "|") {
			break
		}
		for _, match := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(strings.Split(row, "|")[1], -1) {
			names = append(names, match[1])
		}
	}
	return names
}

// caseStrings returns the string literals in the case clauses of a file.
func caseStrings(t *testing.T, path string) []string {
	t.Helper()
	var names []string
	ast.Inspect(parse(t, path), func(node ast.Node) bool {
		if clause, ok := node.(*ast.CaseClause); ok {
			for _, value := range clause.List {
				names = append(names, literal(value)...)
			}
		}
		return true
	})
	return names
}

// eventKinds returns the values of the ReversiEventKind constants in a file.
func eventKinds(t *testing.T, path string) []string {
	t.Helper()
	var names []string
	ast.Inspect(parse(t, path), func(node ast.Node) bool {
		if spec, ok := node.(*ast.ValueSpec); ok {
			if kind, ok := spec.Type.(*ast.Ident); ok && kind.Name == "ReversiEventKind" {
				for _, value := range spec.Values {
					names = append(names, literal(value)...)
				}
			}
		}
		return true
	})
	return names
}

func parse(t *testing.T, path string) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func literal(node ast.Expr) []string {
	if value, ok := node.(*ast.BasicLit); ok && value.Kind == token.STRING {
		if name, err := strconv.Unquote(value.Value); err == nil {
			return []string{name}
		}
	}
	return nil
}
