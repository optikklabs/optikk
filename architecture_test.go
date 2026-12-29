package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchitectureGuards(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		isTest := strings.HasSuffix(path, "_test.go")

		file, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		for _, imp := range file.Imports {
			if strings.Trim(imp.Path.Value, `"`) == "net/http" {
				t.Errorf("%s imports net/http (optikk v2 must have zero direct net/http imports)", path)
			}
		}

		if isTest {
			return nil
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		src := string(raw)
		if strings.Contains(src, "insecure.NewCredentials") {
			t.Errorf("%s uses insecure.NewCredentials outside *_test.go", path)
		}
		if (strings.HasPrefix(path, "cmd"+string(filepath.Separator)) || strings.HasPrefix(path, "internal"+string(filepath.Separator))) &&
			strings.Contains(src, `"/v1/`) {
			t.Errorf("%s contains a REST /v1/ string literal", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}
}
