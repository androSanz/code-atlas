package graph

import (
	"testing"

	"codeatlas/internal/domain"
)

func TestNeighborsIncludesUnresolvedAndPaginates(t *testing.T) {
	ev := domain.Evidence{Path: "a.ts", Range: domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "test"}
	g := domain.Graph{SchemaVersion: domain.GraphVersion,
		Nodes: []domain.Node{{ID: "a", Name: "A", Kind: "File"}, {ID: "b", Name: "B", Kind: "File"}},
		Edges: []domain.Edge{
			{ID: "1", Source: "a", Target: "b", Kind: "CONTAINS", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{ev}},
			{ID: "2", Source: "a", Kind: "IMPORTS", Resolution: "unresolved", Confidence: "unknown", Evidence: []domain.Evidence{ev}},
		},
	}
	idx, err := New(g)
	if err != nil {
		t.Fatal(err)
	}
	page, err := idx.Neighbors("a", Both, nil, "", 0, 1)
	if err != nil || page.Total != 2 || page.NextOffset != 1 || len(page.Nodes) != 2 {
		t.Fatalf("%+v %v", page, err)
	}
	page, err = idx.Neighbors("a", Outgoing, nil, "unresolved", 0, 10)
	if err != nil || page.Total != 1 || page.Edges[0].Target != "" || len(page.Nodes) != 1 {
		t.Fatalf("%+v %v", page, err)
	}
	page, err = idx.Neighbors("b", Outgoing, nil, "", 0, 10)
	if err != nil || page.Total != 0 {
		t.Fatalf("%+v %v", page, err)
	}
	for _, args := range []struct {
		direction     Direction
		resolution    string
		offset, limit int
	}{
		{"bad", "", 0, 1}, {Both, "bad", 0, 1}, {Both, "", -1, 1}, {Both, "", 0, 501},
	} {
		if _, err := idx.Neighbors("a", args.direction, nil, args.resolution, args.offset, args.limit); err == nil {
			t.Fatal("invalid parameters accepted")
		}
	}
	if _, err := idx.SearchKind("", "Unknown", 0, 10); err == nil {
		t.Fatal("unknown kind accepted")
	}
	found, err := idx.SearchKind("A", "File", 0, 10)
	if err != nil || found.Total != 1 {
		t.Fatalf("%+v %v", found, err)
	}
}
