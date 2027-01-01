package architecture

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"codeatlas/internal/domain"
)

func fixture() domain.Graph {
	r := domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}
	ev := []domain.Evidence{{Path: "a/x.ts", Range: r, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "fixture"}}
	return domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true, Nodes: []domain.Node{
		{ID: "a", Kind: "File", Name: "x", Path: "a/x.ts"},
		{ID: "b", Kind: "File", Name: "y", Path: "b/n/y.ts"},
		{ID: "c", Kind: "File", Name: "root", Path: "root.ts"},
		{ID: "x", Kind: "Function", Name: "x", Path: "a/x.ts"},
		{ID: "y", Kind: "Function", Name: "y", Path: "b/n/y.ts"},
		{ID: "ext", Kind: "ExternalDependency", Name: "external"},
	}, Edges: []domain.Edge{
		{ID: "xy", Source: "x", Target: "y", Kind: "CALLS", Resolution: "confirmed", Confidence: "high", Evidence: ev},
		{ID: "yx", Source: "y", Target: "x", Kind: "CALLS", Resolution: "probable", Confidence: "medium", Evidence: ev},
		{ID: "ext-edge", Source: "x", Target: "ext", Kind: "IMPORTS", Resolution: "confirmed", Confidence: "high", Evidence: ev},
		{ID: "unknown", Source: "x", Kind: "CALLS", Resolution: "unresolved", Confidence: "unknown", Evidence: ev},
	}}
}

func TestProjectionDeterminismAndEvidence(t *testing.T) {
	g := fixture()
	before, _ := json.Marshal(g)
	p, err := Build(context.Background(), "snapshot", g, Options{Depth: 2})
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(g)
	if string(before) != string(after) {
		t.Fatal("mutated input")
	}
	for i, j := 0, len(g.Nodes)-1; i < j; i, j = i+1, j-1 {
		g.Nodes[i], g.Nodes[j] = g.Nodes[j], g.Nodes[i]
	}
	for i, j := 0, len(g.Edges)-1; i < j; i, j = i+1, j-1 {
		g.Edges[i], g.Edges[j] = g.Edges[j], g.Edges[i]
	}
	q, err := Build(context.Background(), "snapshot", g, Options{Depth: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p, q) {
		t.Fatal("non-deterministic projection")
	}
	v, err := p.Overview("")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Cycles) != 1 || len(v.Unresolved) != 1 || len(v.Groups) != 3 {
		t.Fatalf("unexpected view: %+v", v)
	}
	if len(v.Dependencies) != 3 {
		t.Fatalf("dependencies: %+v", v.Dependencies)
	}
	if _, err = p.Overview("bad"); err == nil {
		t.Fatal("invalid group accepted")
	}
}
func TestOverlapAndBudget(t *testing.T) {
	g := fixture()
	p := &Projection{}
	deps := aggregate(context.Background(), p, g.Edges[:1], map[string][]string{"x": {"a", "a", "b"}, "y": {"c", "d"}}, nil, 3)
	if len(deps) != 3 || !p.Truncated {
		t.Fatalf("budget or dedup failure: %+v", deps)
	}
	for _, d := range deps {
		if len(d.EdgeIDs) != 1 {
			t.Fatal("duplicate contribution")
		}
	}
}
func TestInvalidAndCancelled(t *testing.T) {
	if _, err := Build(context.Background(), "", fixture(), Options{Depth: 9}); err == nil {
		t.Fatal("invalid depth")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Build(ctx, "", fixture(), Options{}); err == nil {
		t.Fatal("cancel ignored")
	}
	g := fixture()
	g.Edges[0].Source = "missing"
	if _, err := Build(context.Background(), "", g, Options{}); err == nil {
		t.Fatal("invalid graph accepted")
	}
}

func BenchmarkBuildStructural(b *testing.B) {
	for _, count := range []int{100, 1000, 5000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true}
			r := domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}
			for i := 0; i < count; i++ {
				id := fmt.Sprintf("file-%d", i)
				g.Nodes = append(g.Nodes, domain.Node{ID: id, Kind: "File", Name: id, Path: fmt.Sprintf("dir%d/file%d.ts", i%20, i)})
				if i > 0 {
					g.Edges = append(g.Edges, domain.Edge{ID: fmt.Sprintf("edge-%d", i), Source: id, Target: fmt.Sprintf("file-%d", i-1), Kind: "IMPORTS", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{{Path: fmt.Sprintf("dir%d/file%d.ts", i%20, i), Range: r, Detector: "bench", RuleVersion: "1", Basis: "syntax", Reason: "fixture"}}})
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Build(context.Background(), "bench", g, Options{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestOverviewLevelsExposeNestedGroupsAndEvidence(t *testing.T) {
	g := fixture()
	g.Nodes = append(g.Nodes, domain.Node{ID: "deep", Kind: "File", Name: "z", Path: "b/n/deep/z.ts"})
	p, err := Build(context.Background(), "snapshot", g, Options{Depth: 3})
	if err != nil {
		t.Fatal(err)
	}
	shallow, err := p.OverviewLevels("", 1)
	if err != nil {
		t.Fatal(err)
	}
	deep, err := p.OverviewLevels("", 3)
	if err != nil {
		t.Fatal(err)
	}
	byPath := func(v View) map[string]Group {
		out := map[string]Group{}
		for _, group := range v.Groups {
			out[group.Path] = group
		}
		return out
	}
	first, all := byPath(shallow), byPath(deep)
	if _, ok := first["b/n"]; ok {
		t.Fatal("level 1 exposed a grandchild")
	}
	if all["b/n"].ID == "" || all["b/n/deep"].ID == "" {
		t.Fatalf("missing nested groups: %+v", all)
	}
	found := false
	for _, dep := range deep.Dependencies {
		if dep.Source == all["a"].ID && dep.Target == all["b/n"].ID {
			for _, id := range dep.EdgeIDs {
				if id == "xy" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatal("nested dependency lost its original evidence")
	}
	nested, err := p.OverviewLevels(all["b"].ID, 1)
	if err != nil || byPath(nested)["b/n"].ID == "" || byPath(nested)["b/n/deep"].ID != "" {
		t.Fatalf("nested view: %+v, %v", nested, err)
	}
	for _, levels := range []int{0, 9} {
		if _, err := p.OverviewLevels("", levels); err == nil {
			t.Fatalf("accepted levels=%d", levels)
		}
	}
}
