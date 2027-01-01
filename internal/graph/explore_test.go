package graph

import "testing"

func TestExploreCenteredDepthEvidenceAndLimits(t *testing.T) {
	idx, err := New(testGraph())
	if err != nil {
		t.Fatal(err)
	}
	one, err := idx.Explore("a", 1, 20, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, n := range one.Nodes {
		seen[n.Node.ID] = true
	}
	if !seen["a"] || !seen["b"] || seen["e"] || seen["c"] {
		t.Fatalf("unexpected depth one nodes: %+v", one.Nodes)
	}
	two, err := idx.Explore("a", 2, 20, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen = map[string]bool{}
	for _, n := range two.Nodes {
		seen[n.Node.ID] = true
	}
	if !seen["c"] {
		t.Fatal("missing second hop")
	}
	for _, edge := range two.Edges {
		if len(edge.Evidence) == 0 {
			t.Fatalf("missing evidence: %+v", edge)
		}
	}
	unknown, err := idx.Explore("e", 1, 20, 20)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range unknown.Edges {
		if edge.ID == "unknown" && edge.Resolution == "unresolved" {
			found = true
		}
	}
	if !found {
		t.Fatal("unresolved reference lost")
	}
	limited, err := idx.Explore("a", 3, 1, 1)
	if err != nil || !limited.Truncated || len(limited.Nodes) != 1 {
		t.Fatalf("%+v %v", limited, err)
	}
	if _, err := idx.Explore("missing", 1, 1, 1); err == nil {
		t.Fatal("unknown focus accepted")
	}
	if _, err := idx.Explore("a", 9, 1, 1); err == nil {
		t.Fatal("invalid depth accepted")
	}
}
