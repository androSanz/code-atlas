package graph

import (
	"reflect"
	"testing"

	"codeatlas/internal/domain"
)

func testGraph() domain.Graph {
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		g.Nodes = append(g.Nodes, domain.Node{ID: id, Kind: "Function", Name: id, QualifiedName: id, Path: id + ".ts", Range: &domain.Range{EndByte: 1, StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2}})
	}
	add := func(id, from, to, kind, status, confidence string) {
		g.Edges = append(g.Edges, domain.Edge{ID: id, Source: from, Target: to, Kind: kind, Resolution: status, Confidence: confidence, Evidence: []domain.Evidence{{Path: from + ".ts", Range: *g.Nodes[0].Range, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "test"}}})
	}
	add("ab", "a", "b", "CALLS", "confirmed", "high")
	add("ba", "b", "a", "CALLS", "confirmed", "high")
	add("cb", "c", "b", "CALLS", "probable", "medium")
	add("dd", "d", "d", "IMPORTS", "confirmed", "high")
	add("ea", "e", "a", "CONTAINS", "confirmed", "high")
	add("unknown", "e", "", "CALLS", "unresolved", "unknown")
	return g
}

func TestIndexValidationAndIsolation(t *testing.T) {
	g := testGraph()
	idx, err := New(g)
	if err != nil {
		t.Fatal(err)
	}
	g.Nodes[0].Range.EndByte = 999
	g.Edges[0].Evidence[0].Reason = "mutated"
	n, _ := idx.Node("a")
	e, _ := idx.Edge("ab")
	if n.Range.EndByte != 1 || e.Evidence[0].Reason != "test" {
		t.Fatal("index retained mutable input")
	}
	n.Range.EndByte = 99
	e.Evidence[0].Reason = "changed"
	n, _ = idx.Node("a")
	e, _ = idx.Edge("ab")
	if n.Range.EndByte != 1 || e.Evidence[0].Reason != "test" {
		t.Fatal("index exposed mutable state")
	}

	for name, mutate := range map[string]func(*domain.Graph){
		"duplicate": func(g *domain.Graph) { g.Nodes = append(g.Nodes, g.Nodes[0]) },
		"dangling":  func(g *domain.Graph) { g.Edges[0].Target = "missing" },
		"evidence":  func(g *domain.Graph) { g.Edges[0].Evidence = nil },
		"escape":    func(g *domain.Graph) { g.Edges[0].Evidence[0].Path = "../secret" },
		"range":     func(g *domain.Graph) { g.Edges[0].Evidence[0].Range.StartLine = 0 },
		"certainty": func(g *domain.Graph) { g.Edges[0].Confidence = "unknown" },
		"kind":      func(g *domain.Graph) { g.Edges[0].Kind = "BOGUS" },
		"version":   func(g *domain.Graph) { g.SchemaVersion = "future" },
	} {
		t.Run(name, func(t *testing.T) {
			bad := testGraph()
			mutate(&bad)
			if _, err := New(bad); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestCyclesAndImpact(t *testing.T) {
	idx, err := New(testGraph())
	if err != nil {
		t.Fatal(err)
	}
	cycles, err := idx.Cycles(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(cycles) != 2 || !reflect.DeepEqual(cycles[0].Nodes, []string{"a", "b"}) || !reflect.DeepEqual(cycles[1].Nodes, []string{"d"}) {
		t.Fatalf("unexpected cycles: %+v", cycles)
	}
	result, err := idx.Impact("a", Incoming, 3, 10, Filter{})
	if err != nil || len(result.Visits) != 2 {
		t.Fatalf("confirmed impact: %+v, %v", result, err)
	}
	result, err = idx.Impact("a", Incoming, 3, 10, Filter{IncludeProbable: true})
	if err != nil || len(result.Visits) != 3 || result.Visits[2].Node.ID != "c" || result.Visits[2].Confidence != "medium" {
		t.Fatalf("probable impact: %+v, %v", result, err)
	}
	result, err = idx.Impact("a", Both, 3, 1, Filter{})
	if err != nil || !result.Truncated || len(result.Visits) != 1 {
		t.Fatalf("limit: %+v, %v", result, err)
	}
	result, err = idx.Impact("a", Incoming, 1, 10, Filter{Kinds: []string{"CONTAINS"}})
	if err != nil || len(result.Visits) != 2 || result.Visits[1].Node.ID != "e" {
		t.Fatalf("kind filter: %+v, %v", result, err)
	}
	if _, err := idx.Impact("missing", Incoming, 1, 10, Filter{}); err == nil {
		t.Fatal("expected missing node error")
	}
	if _, err := idx.Impact("a", Incoming, -1, 10, Filter{}); err == nil {
		t.Fatal("expected depth error")
	}
}

func TestSearchPagination(t *testing.T) {
	idx, err := New(testGraph())
	if err != nil {
		t.Fatal(err)
	}
	first, err := idx.Search("", 0, 2)
	if err != nil || first.Total != 5 || first.NextOffset != 2 || first.Nodes[0].ID != "a" {
		t.Fatalf("first: %+v, %v", first, err)
	}
	last, err := idx.Search("", 4, 2)
	if err != nil || len(last.Nodes) != 1 || last.NextOffset != -1 {
		t.Fatalf("last: %+v, %v", last, err)
	}
	one, err := idx.Search("C.TS", 0, 10)
	if err != nil || one.Total != 1 || one.Nodes[0].ID != "c" {
		t.Fatalf("search: %+v, %v", one, err)
	}
	if _, err := idx.Search("", 0, 501); err == nil {
		t.Fatal("expected limit error")
	}
}
