package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/diff"
	"codeatlas/internal/storage"
)

func TestExchangeCommands(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(t.TempDir(), "store")
	path := filepath.Join(root, "a.ts")
	if err := os.WriteFile(path, []byte("export function before() {}"), 0600); err != nil {
		t.Fatal(err)
	}
	runCommand := func(want int, args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code != want {
			t.Fatalf("%v: %d %s", args, code, &stderr)
		}
		return out.Bytes()
	}
	capture := func() string {
		t.Helper()
		var s storage.Summary
		if err := json.Unmarshal(runCommand(0, "snapshot", "save", "--store", store, root), &s); err != nil {
			t.Fatal(err)
		}
		return s.ID
	}
	before := capture()
	if err := os.WriteFile(path, []byte("export function after() {}"), 0600); err != nil {
		t.Fatal(err)
	}
	after := capture()
	var c diff.Comparison
	if err := json.Unmarshal(runCommand(0, "diff", "--store", store, before, after), &c); err != nil || len(c.Nodes.Added) == 0 || len(c.Nodes.Removed) == 0 {
		t.Fatalf("%+v %v", c, err)
	}
	for _, format := range []string{"json", "graphml", "dot", "mermaid"} {
		data := runCommand(0, "export", "--store", store, "--format", format, before)
		if len(data) == 0 {
			t.Fatal("empty", format)
		}
	}
	runCommand(2, "export", "--store", store, "--format", "bad", before)
	runCommand(1, "export", "--store", store, "--output", filepath.Join(root, "out.json"), before)
	out := filepath.Join(t.TempDir(), "out.json")
	runCommand(0, "export", "--store", store, "--output", out, before)
	runCommand(1, "export", "--store", store, "--output", out, before)
}
