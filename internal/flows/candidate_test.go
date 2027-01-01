package flows

import (
	"codeatlas/internal/domain"
	"context"
	"testing"
)

func TestStaticCandidate(t *testing.T) {
	r := domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}
	ev := []domain.Evidence{{Path: "a.ts", Range: r, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "test"}}
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true, Nodes: []domain.Node{{ID: "a", Kind: "Function", Name: "a"}, {ID: "b", Kind: "Function", Name: "b"}}, Edges: []domain.Edge{
		{ID: "call", Source: "a", Target: "b", Kind: "CALLS", Resolution: "confirmed", Confidence: "high", Evidence: ev},
		{ID: "gap", Source: "b", Kind: "CALLS", Resolution: "unresolved", Confidence: "unknown", Evidence: ev},
		{ID: "export", Source: "a", Target: "b", Kind: "EXPORTS", Resolution: "confirmed", Confidence: "high", Evidence: ev}}}
	c, err := Build(context.Background(), g, "a", 3, 10)
	if err != nil || c.Kind != "STATIC_FLOW_CANDIDATE" || len(c.Nodes) != 2 || len(c.Unresolved) != 1 {
		t.Fatal(err, c)
	}
	entries, _, err := Entries(g, 10)
	if err != nil || len(entries) != 1 {
		t.Fatal(err, entries)
	}
	if _, err := Build(context.Background(), g, "missing", 1, 10); err == nil {
		t.Fatal("unknown entry")
	}
}

func TestRouteHintAndBranches(t *testing.T) {
	r := domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}
	ev := domain.Evidence{Path: "a.ts", Range: r, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "test"}
	branch := ev
	branch.Context = []domain.SyntaxContext{{Kind: "then", Range: r}}
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true,
		Nodes: []domain.Node{{ID: "module", Kind: "Module", Name: "module"}, {ID: "fn", Kind: "Function", Name: "fn"}, {ID: "ext", Kind: "ExternalDependency", Name: "express"}},
		Edges: []domain.Edge{
			{ID: "import", Source: "module", Target: "ext", Kind: "IMPORTS", Reference: "express", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{ev}},
			{ID: "route", Source: "module", Kind: "CALLS", Reference: "app.get", Resolution: "unresolved", Confidence: "unknown", Evidence: []domain.Evidence{branch}},
		}}
	entries, _, err := Entries(g, 10)
	if err != nil || len(entries) != 1 || entries[0].Signal != "route-registration" {
		t.Fatal(err, entries)
	}
	c, err := Build(context.Background(), g, "module", 2, 10)
	if err != nil || len(c.Branches) != 1 || len(c.Operations) != 1 {
		t.Fatal(err, c)
	}
}
