package graph

import (
	"fmt"
	"sort"

	"codeatlas/internal/domain"
)

type ExploreNode struct {
	Node  domain.Node `json:"node"`
	Depth int         `json:"depth"`
	Side  string      `json:"side"`
}

type Exploration struct {
	SchemaVersion string        `json:"schemaVersion"`
	Focus         string        `json:"focus"`
	Nodes         []ExploreNode `json:"nodes"`
	Edges         []domain.Edge `json:"edges"`
	Truncated     bool          `json:"truncated"`
}

// Explore follows static relationships around a symbol. Containment is followed
// outward only to avoid expanding a file's unrelated siblings from a method.
func (i *Index) Explore(focus string, depth, nodeLimit, edgeLimit int) (Exploration, error) {
	if depth < 1 || depth > 8 || nodeLimit < 1 || nodeLimit > 500 || edgeLimit < 1 || edgeLimit > 2000 {
		return Exploration{}, fmt.Errorf("depth must be 1..8, nodeLimit 1..500 and edgeLimit 1..2000")
	}
	n, ok := i.Node(focus)
	if !ok {
		return Exploration{}, fmt.Errorf("unknown node")
	}
	out := Exploration{SchemaVersion: "exploration-v1", Focus: focus, Nodes: []ExploreNode{{Node: n, Side: "focus"}}, Edges: []domain.Edge{}}
	seen := map[string]bool{focus: true}
	for pos := 0; pos < len(out.Nodes); pos++ {
		current := out.Nodes[pos]
		if current.Depth >= depth {
			continue
		}
		add := func(id, side string) {
			if id == "" || seen[id] {
				return
			}
			if len(out.Nodes) >= nodeLimit {
				out.Truncated = true
				return
			}
			if current.Side != "focus" {
				side = current.Side
			}
			node, _ := i.Node(id)
			seen[id] = true
			out.Nodes = append(out.Nodes, ExploreNode{Node: node, Depth: current.Depth + 1, Side: side})
		}
		for _, id := range i.in[current.Node.ID] {
			e := i.edges[id]
			if e.Kind != "CONTAINS" {
				add(e.Source, "incoming")
			}
		}
		for _, id := range i.out[current.Node.ID] {
			add(i.edges[id].Target, "outgoing")
		}
	}
	ids := []string{}
	for _, n := range out.Nodes {
		for _, id := range i.out[n.Node.ID] {
			e := i.edges[id]
			if (e.Target != "" && seen[e.Target]) || (e.Target == "" && n.Depth < depth) {
				ids = append(ids, id)
			}
		}
	}
	sort.Strings(ids)
	if len(ids) > edgeLimit {
		ids = ids[:edgeLimit]
		out.Truncated = true
	}
	for _, id := range ids {
		e, _ := i.Edge(id)
		out.Edges = append(out.Edges, e)
	}
	return out, nil
}
