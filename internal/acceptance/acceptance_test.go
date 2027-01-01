package acceptance

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/analyzer"
	"codeatlas/internal/architecture"
	"codeatlas/internal/flows"
	"codeatlas/internal/investigation"
	"codeatlas/internal/scanner"
)

func TestReferenceCorpus(t *testing.T) {
	root := filepath.Join("..", "..", "fixtures", "acceptance")
	data, err := os.ReadFile(filepath.Join(root, "reference.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Scope []string    `json:"scope"`
		Calls [][2]string `json:"calls"`
	}
	if err = json.Unmarshal(data, &ref); err != nil {
		t.Fatal(err)
	}
	inv, err := scanner.Discover(context.Background(), root, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	g, err := analyzer.Analyze(context.Background(), root, inv)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	ids := map[string]string{}
	for _, n := range g.Nodes {
		key := n.Path + "::" + n.QualifiedName
		names[n.ID] = key
		ids[key] = n.ID
	}
	scope := map[string]bool{}
	for _, s := range ref.Scope {
		scope[s] = true
		if ids[s] == "" {
			t.Fatalf("missing %s", s)
		}
	}
	expected := map[[2]string]bool{}
	for _, e := range ref.Calls {
		expected[e] = true
	}
	actual := map[[2]string]bool{}
	unresolved := 0
	for _, e := range g.Edges {
		if e.Kind != "CALLS" || !scope[names[e.Source]] {
			continue
		}
		if e.Target == "" {
			unresolved++
			continue
		}
		actual[[2]string{names[e.Source], names[e.Target]}] = true
	}
	tp := 0
	for pair := range actual {
		if expected[pair] {
			tp++
		} else {
			t.Errorf("unexpected call %v", pair)
		}
	}
	for pair := range expected {
		if !actual[pair] {
			t.Errorf("missing call %v", pair)
		}
	}
	t.Logf("precision=%d/%d recall=%d/%d unresolved=%d", tp, len(actual), tp, len(expected), unresolved)
	if unresolved == 0 {
		t.Fatal("missing dynamic gaps")
	}
	p, err := architecture.Build(context.Background(), "fixture", g, architecture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Overview("")
	if err != nil || len(v.Groups) == 0 || len(v.Dependencies) == 0 {
		t.Fatal("overview", err)
	}
	// S-02: aggregated contributions retain original evidence.
	edgeByID := map[string]bool{}
	for _, e := range g.Edges {
		if len(e.Evidence) > 0 {
			edgeByID[e.ID] = true
		}
	}
	for _, d := range v.Dependencies {
		for _, id := range d.EdgeIDs {
			if !edgeByID[id] {
				t.Fatalf("missing evidence %s", id)
			}
		}
	}
	// S-03: exact names rank above path matches.
	located, err := investigation.Run(context.Background(), g, p, investigation.Query{Intent: "locate", Text: "save", Depth: 2, Limit: 10})
	if err != nil || len(located.Results) == 0 || located.Results[0].Node.Name != "save" || located.Results[0].Score != 4 {
		t.Fatal("locate", err)
	}
	q, err := investigation.Run(context.Background(), g, p, investigation.Query{Intent: "impact", Focus: ids["src/service.ts::save"], Direction: "in", Depth: 3, Limit: 100, Probable: true})
	if err != nil || len(q.Results) < 2 {
		t.Fatal("impact", err)
	}
	if len(v.Groups) > 0 {
		groupImpact, err := investigation.Run(context.Background(), g, p, investigation.Query{Intent: "impact", Focus: v.Groups[0].ID, Direction: "in", Depth: 2, Limit: 100, Probable: true})
		if err != nil || len(groupImpact.Results) == 0 {
			t.Fatal("group impact", err)
		}
	}
	entries, _, err := flows.Entries(g, 100)
	if err != nil || len(entries) == 0 {
		t.Fatal("entries", err)
	}
	flow, err := flows.Build(context.Background(), g, ids["src/routes.ts::handle"], 3, 100)
	if err != nil || len(flow.Branches) < 2 {
		t.Fatal("branches", err, flow.Branches)
	}
}
