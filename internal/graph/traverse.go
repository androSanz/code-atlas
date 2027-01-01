package graph

import (
	"fmt"

	"codeatlas/internal/domain"
)

type Direction string

const (
	Incoming Direction = "in"
	Outgoing Direction = "out"
	Both     Direction = "both"
)

type Visit struct {
	Node       domain.Node `json:"node"`
	Depth      int         `json:"depth"`
	ViaEdge    string      `json:"viaEdge,omitempty"`
	Confidence string      `json:"confidence"`
}

type ImpactResult struct {
	Visits    []Visit `json:"visits"`
	Truncated bool    `json:"truncated"`
}

// Impact traverses dependencies breadth-first. The starting node is included.
// Depth is bounded and limit counts all returned nodes including the start.
func (i *Index) Impact(start string, direction Direction, depth, limit int, filter Filter) (ImpactResult, error) {
	if err := filter.Validate(); err != nil {
		return ImpactResult{}, err
	}
	if direction != Incoming && direction != Outgoing && direction != Both {
		return ImpactResult{}, fmt.Errorf("invalid direction %q", direction)
	}
	if depth < 0 || depth > 100 || limit < 1 || limit > 10000 {
		return ImpactResult{}, fmt.Errorf("depth must be 0..100 and limit 1..10000")
	}
	n, ok := i.Node(start)
	if !ok {
		return ImpactResult{}, fmt.Errorf("unknown node %q", start)
	}
	result := ImpactResult{Visits: []Visit{{Node: n, Depth: 0, Confidence: "high"}}}
	seen := map[string]bool{start: true}
	for pos := 0; pos < len(result.Visits); pos++ {
		current := result.Visits[pos]
		if current.Depth >= depth {
			continue
		}
		type step struct{ edge, next string }
		var steps []step
		if direction == Incoming || direction == Both {
			for _, id := range i.in[current.Node.ID] {
				steps = append(steps, step{id, i.edges[id].Source})
			}
		}
		if direction == Outgoing || direction == Both {
			for _, id := range i.out[current.Node.ID] {
				steps = append(steps, step{id, i.edges[id].Target})
			}
		}
		for _, step := range steps {
			edge := i.edges[step.edge]
			if !filter.allows(edge) || seen[step.next] {
				continue
			}
			if len(result.Visits) == limit {
				result.Truncated = true
				return result, nil
			}
			seen[step.next] = true
			result.Visits = append(result.Visits, Visit{Node: cloneNode(i.nodes[step.next]), Depth: current.Depth + 1, ViaEdge: edge.ID, Confidence: weaker(current.Confidence, edge.Confidence)})
		}
	}
	return result, nil
}

func weaker(a, b string) string {
	rank := map[string]int{"unknown": 0, "low": 1, "medium": 2, "high": 3}
	if rank[a] < rank[b] {
		return a
	}
	return b
}
