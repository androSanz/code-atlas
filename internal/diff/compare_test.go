package diff

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/domain"
	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
)

func fixture(t *testing.T) snapshot.Snapshot {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export const a = 1;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	inv, err := scanner.Discover(context.Background(), root, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ev := domain.Evidence{Path: "a.ts", Range: domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "original"}
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true,
		Nodes: []domain.Node{{ID: "a", Kind: "File", Name: "a"}, {ID: "b", Kind: "Function", Name: "b"}, {ID: "c", Kind: "Function", Name: "c"}},
		Edges: []domain.Edge{
			{ID: "e1", Source: "a", Target: "b", Kind: "REFERENCES", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{ev}},
			{ID: "e2", Source: "a", Target: "b", Kind: "CALLS", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{ev}},
		}, Diagnostics: []domain.Diagnostic{}}
	s, err := snapshot.New(root, scanner.Options{}, inv, g)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func clone(t *testing.T, s snapshot.Snapshot) snapshot.Snapshot {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var out snapshot.Snapshot
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCompareChangesAndWarnings(t *testing.T) {
	a := fixture(t)
	b := clone(t, a)
	b.ID = "11111111111111111111111111111111"
	b.Graph.Complete = false
	b.AnalyzerVersion = "next"
	b.GrammarVersions["typescript"] = "next"
	b.Graph.Nodes[1].Name = "renamed"
	b.Graph.Nodes[2] = domain.Node{ID: "d", Kind: "Function", Name: "d"}
	b.Graph.Edges[0].Evidence[0].Reason = "new evidence"
	b.Graph.Edges[1].ID = "e3"
	b.Graph.Edges[1].Confidence = "medium"
	b.Graph.Edges[1].Resolution = "probable"
	c, err := Compare(a, b, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Warnings) != 2 || len(c.Nodes.Added) != 1 || len(c.Nodes.Removed) != 1 || len(c.Nodes.Changed) != 1 ||
		len(c.Edges.Added) != 1 || len(c.Edges.Removed) != 1 || len(c.Edges.Changed) != 1 {
		t.Fatalf("%+v", c)
	}
	change := c.Edges.Changed[0]
	if change.AttributesChanged || !change.EvidenceChanged || change.Before.Evidence[0].Reason == change.After.Evidence[0].Reason {
		t.Fatalf("%+v", change)
	}
	page, err := Paginate(c, 0, 1)
	if err != nil || page.NodeCounts.Added != 1 || page.NextOffset != -1 {
		t.Fatalf("%+v %v", page, err)
	}
	if _, err := Paginate(c, 0, 501); err == nil {
		t.Fatal("invalid limit")
	}
}

func TestCompareCompatibilityAndEvidenceOrder(t *testing.T) {
	a := fixture(t)
	b := clone(t, a)
	b.Graph.Edges[0].Evidence = append(b.Graph.Edges[0].Evidence, b.Graph.Edges[0].Evidence[0])
	a.Graph.Edges[0].Evidence = append(a.Graph.Edges[0].Evidence, domain.Evidence{Path: "a.ts", Range: a.Graph.Edges[0].Evidence[0].Range, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "other"})
	b.Graph.Edges[0].Evidence[1] = a.Graph.Edges[0].Evidence[1]
	b.Graph.Edges[0].Evidence[0], b.Graph.Edges[0].Evidence[1] = b.Graph.Edges[0].Evidence[1], b.Graph.Edges[0].Evidence[0]
	c, err := Compare(a, b, false)
	if err != nil || len(c.Edges.Changed) != 0 {
		t.Fatalf("order changed: %+v %v", c, err)
	}
	b.RootID = domain.ID("Root", "different")
	if _, err := Compare(a, b, false); err == nil {
		t.Fatal("different roots accepted")
	}
	c, err = Compare(a, b, true)
	if err != nil || len(c.Warnings) != 1 {
		t.Fatalf("%+v %v", c, err)
	}
	b.SchemaVersion = "future"
	if _, err := Compare(a, b, true); err == nil {
		t.Fatal("incompatible version accepted")
	}
}

func TestConfigurationAndPaging(t *testing.T) {
	a := fixture(t)
	inv := scanner.Inventory{Files: a.Files, Hash: a.InventoryHash}
	b, err := snapshot.New(a.RootPath, scanner.Options{ExcludeDirs: []string{"generated"}}, inv, a.Graph)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Compare(a, b, false)
	if err != nil || len(c.Warnings) != 1 || c.SchemaVersion != Version {
		t.Fatalf("%+v %v", c, err)
	}
	c.Nodes.Added = []domain.Node{{ID: "1"}, {ID: "2"}, {ID: "3"}}
	c.Edges.Removed = []domain.Edge{{ID: "1"}, {ID: "2"}}
	page, err := Paginate(c, 1, 1)
	if err != nil || page.NextOffset != 2 || page.NodeCounts.Added != 3 || page.EdgeCounts.Removed != 2 ||
		len(page.Nodes.Added) != 1 || page.Nodes.Added[0].ID != "2" || len(page.Edges.Removed) != 1 {
		t.Fatalf("%+v %v", page, err)
	}
	page, err = Paginate(c, 2, 1)
	if err != nil || page.NextOffset != -1 || len(page.Edges.Removed) != 0 {
		t.Fatalf("%+v %v", page, err)
	}
}
