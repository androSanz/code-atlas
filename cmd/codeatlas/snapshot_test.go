package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/graph"
	"codeatlas/internal/storage"
)

func TestSnapshotCommands(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(t.TempDir(), "store")
	for name, source := range map[string]string{
		"a.ts": `import { b } from "./b"; export function a() { b(); }`,
		"b.ts": `import { a } from "./a"; export function b() { a(); }`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	call := func(args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code != 0 {
			t.Fatalf("%v: %d %s", args, code, &stderr)
		}
		return out.Bytes()
	}
	var summary storage.Summary
	if err := json.Unmarshal(call("snapshot", "save", "--store", store, root), &summary); err != nil {
		t.Fatal(err)
	}
	if !summary.Complete || summary.ID == "" {
		t.Fatalf("invalid summary: %+v", summary)
	}
	var search graph.SearchResult
	if err := json.Unmarshal(call("search", "--store", store, summary.ID, "a.ts"), &search); err != nil || len(search.Nodes) == 0 {
		t.Fatalf("search: %+v, %v", search, err)
	}
	node := search.Nodes[0].ID
	var impact graph.ImpactResult
	if err := json.Unmarshal(call("query", "--store", store, summary.ID, node), &impact); err != nil || len(impact.Visits) == 0 {
		t.Fatalf("impact: %+v, %v", impact, err)
	}
	_ = call("inspect", "--store", store, summary.ID, node)
	var cycles []graph.Cycle
	if err := json.Unmarshal(call("cycles", "--store", store, summary.ID), &cycles); err != nil || len(cycles) == 0 {
		t.Fatalf("cycles: %+v, %v", cycles, err)
	}
	var list storage.Listing
	if err := json.Unmarshal(call("snapshot", "list", "--store", store), &list); err != nil || len(list.Snapshots) != 1 {
		t.Fatalf("list: %+v, %v", list, err)
	}
	_ = call("snapshot", "show", "--store", store, summary.ID)
}
