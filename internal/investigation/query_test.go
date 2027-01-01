package investigation

import (
	"context"
	"testing"

	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
)

func TestImpactExplainsPath(t *testing.T) {
	r := domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}
	ev := []domain.Evidence{{Path: "a.ts", Range: r, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "test"}}
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true, Nodes: []domain.Node{{ID: "a", Kind: "Function", Name: "a"}, {ID: "b", Kind: "Function", Name: "b"}}, Edges: []domain.Edge{{ID: "e", Source: "a", Target: "b", Kind: "CALLS", Resolution: "probable", Confidence: "medium", Evidence: ev}}}
	q := Query{Intent: "impact", Focus: "b", Direction: graph.Incoming, Depth: 2, Limit: 10}
	result, err := Run(context.Background(), g, nil, q)
	if err != nil || len(result.Results) != 1 {
		t.Fatal(err, result)
	}
	q.Probable = true
	result, err = Run(context.Background(), g, nil, q)
	if err != nil || len(result.Results) != 2 || result.Results[1].Confidence != "medium" || result.Results[1].Path[0] != "e" {
		t.Fatal(err, result)
	}
	q.Limit = 1
	result, err = Run(context.Background(), g, nil, q)
	if err != nil || !result.Truncated {
		t.Fatal(err, result)
	}
}
