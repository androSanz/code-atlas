package scanner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDiscoverDeterministicAndReadOnly(t *testing.T) {
	root := t.TempDir()
	fixture := map[string]string{
		"src/a.ts":                  "export const a = 1;",
		"src/view.tsx":              "const v = <div/>;",
		"src/app.mjs":               "export {};",
		"src/view.jsx":              "const x = <div/>;",
		"src/legacy.cjs":            "module.exports = {};",
		"src/types.d.ts":            "declare const a: number;",
		"tsconfig.json":             "{ // comment\n \"compilerOptions\": {\"baseUrl\": \".\", \"paths\": {\"@/*\": [\"src/*\",],},},}",
		"package.json":              `{"name":"app","scripts":{"postinstall":"touch BAD"},"dependencies":{"lib":"1"}}`,
		"node_modules/lib/index.js": "excluded",
		"dist/generated.js":         "excluded",
		"notes.txt":                 "ignored",
	}
	writeFixture(t, root, fixture)
	first, err := Discover(context.Background(), root, Options{})
	if err != nil || !first.Complete {
		t.Fatalf("discover: %+v, %v", first.Diagnostics, err)
	}
	second, err := Discover(context.Background(), root, Options{})
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("not deterministic: %+v, %v", second, err)
	}
	if len(first.Files) != 8 || len(first.Projects) != 2 || len(first.Hash) != 64 {
		t.Fatalf("unexpected inventory: %+v", first)
	}
	if first.Projects[0].Name != "app" || first.Projects[1].BaseURL != "." {
		t.Fatalf("unexpected projects: %+v", first.Projects)
	}
	for name, original := range fixture {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil || string(data) != original {
			t.Fatalf("fixture changed: %s, %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "BAD")); !os.IsNotExist(err) {
		t.Fatal("project script appears to have been executed")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 6 {
		t.Fatalf("unexpected root entries: %v, %v", entries, err)
	}
}

func TestLimitsAndInvalidConfig(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, map[string]string{"a.ts": "12345", "b.ts": "ok", "tsconfig.json": "{broken"})
	inv, err := Discover(context.Background(), root, Options{MaxFileBytes: 3})
	if err != nil || inv.Complete {
		t.Fatalf("expected partial inventory: %+v, %v", inv, err)
	}
	var large bool
	for _, d := range inv.Diagnostics {
		large = large || d.Code == "file_too_large"
	}
	if !large {
		t.Fatalf("missing size diagnostic: %+v", inv.Diagnostics)
	}
	inv, err = Discover(context.Background(), root, Options{})
	if err != nil || inv.Complete || inv.Diagnostics[0].Code != "invalid_config" {
		t.Fatalf("expected invalid config: %+v, %v", inv, err)
	}
	inv, err = Discover(context.Background(), root, Options{MaxFiles: 1})
	if err != nil || inv.Complete || len(inv.Files) != 1 {
		t.Fatalf("expected file limit: %+v, %v", inv, err)
	}
	if _, err := Discover(context.Background(), root, Options{ExcludeDirs: []string{"../bad"}}); err == nil {
		t.Fatal("expected invalid exclusion")
	}
	if _, err := Discover(context.Background(), root, Options{MaxFileBytes: -1}); err == nil {
		t.Fatal("expected invalid size limit")
	}
}

func TestExclusionsAndCancellation(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, map[string]string{"skip/a.ts": "a", "src/b.ts": "b"})
	inv, err := Discover(context.Background(), root, Options{ExcludeDirs: []string{"skip"}})
	if err != nil || !inv.Complete || len(inv.Files) != 1 || inv.Files[0].Path != "src/b.ts" {
		t.Fatalf("unexpected exclusion result: %+v, %v", inv, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Discover(ctx, root, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestSymlinksAndDestinations(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFixture(t, root, map[string]string{"src/a.ts": "a"})
	writeFixture(t, outside, map[string]string{"secret.ts": "secret"})
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	inv, err := Discover(context.Background(), root, Options{})
	if err != nil || inv.Complete || len(inv.Files) != 1 || inv.Diagnostics[0].Code != "symlink_skipped" {
		t.Fatalf("symlink followed or not reported: %+v, %v", inv, err)
	}
	if err := ValidateDestination(root, filepath.Join(root, "out.json")); err == nil {
		t.Fatal("accepted destination inside project")
	}
	if err := ValidateDestination(root, filepath.Join(outside, "out.json")); err != nil {
		t.Fatalf("rejected external destination: %v", err)
	}
	if err := os.Symlink(root, filepath.Join(outside, "back")); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDestination(root, filepath.Join(outside, "back", "out.json")); err == nil {
		t.Fatal("accepted destination through symlink into project")
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(outside, "dangling")); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDestination(root, filepath.Join(outside, "dangling", "out.json")); err == nil {
		t.Fatal("accepted dangling symlink")
	}
}

func TestLoadOptions(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, map[string]string{
		"ok.json":       `{"maxFiles": 4, "excludeDirs":["tmp"]}`,
		"bad.json":      `{"unexpected":true}`,
		"trailing.json": `{} {}`,
		"large.json":    strings.Repeat(" ", (1<<20)+1),
	})
	opts, err := LoadOptions(filepath.Join(dir, "ok.json"))
	if err != nil || opts.MaxFiles != 4 {
		t.Fatalf("load: %+v, %v", opts, err)
	}
	for _, name := range []string{"bad.json", "trailing.json", "large.json"} {
		if _, err := LoadOptions(filepath.Join(dir, name)); err == nil {
			t.Errorf("expected error for %s", name)
		}
	}
}
