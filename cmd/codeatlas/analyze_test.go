package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/domain"
)

func TestAnalyzeCLI(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{
		"lib.ts": "export function f() {}",
		"app.ts": "import { f } from './lib'; export function run() { f(); }",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"analyze", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("analyze exit %d: %s", code, &stderr)
	}
	var g domain.Graph
	if err := json.Unmarshal(stdout.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	if g.SchemaVersion != domain.GraphVersion || !g.Complete || len(g.Nodes) == 0 {
		t.Fatalf("invalid graph: %+v", g)
	}
	found := false
	for _, e := range g.Edges {
		found = found || (e.Kind == "CALLS" && e.Resolution == "confirmed")
	}
	if !found {
		t.Fatal("missing resolved call")
	}
}
