package graph

import (
	"fmt"
	"sort"

	"codeatlas/internal/domain"
)

type NeighborPage struct {
	Edges      []domain.Edge `json:"edges"`
	Nodes      []domain.Node `json:"nodes"`
	Total      int           `json:"total"`
	NextOffset int           `json:"nextOffset"`
}

// Neighbors includes unresolved outgoing references and containment for exploration.
// Pagination counts relationships, and the selected node is included in Nodes.
func (i *Index) Neighbors(id string, direction Direction, kinds []string, resolution string, offset, limit int) (NeighborPage, error) {
	if direction != Incoming && direction != Outgoing && direction != Both {
		return NeighborPage{}, fmt.Errorf("invalid direction")
	}
	if offset < 0 || limit < 1 || limit > 500 {
		return NeighborPage{}, fmt.Errorf("invalid pagination")
	}
	if resolution != "" && resolution != "confirmed" && resolution != "probable" && resolution != "unresolved" {
		return NeighborPage{}, fmt.Errorf("invalid resolution")
	}
	if err := (Filter{Kinds: kinds}).Validate(); err != nil {
		return NeighborPage{}, err
	}
	if _, ok := i.nodes[id]; !ok {
		return NeighborPage{}, fmt.Errorf("unknown node")
	}
	ids := map[string]bool{}
	if direction != Outgoing {
		for _, e := range i.in[id] {
			ids[e] = true
		}
	}
	if direction != Incoming {
		for _, e := range i.out[id] {
			ids[e] = true
		}
	}
	selected := make([]string, 0, len(ids))
	for eid := range ids {
		e := i.edges[eid]
		if resolution != "" && e.Resolution != resolution {
			continue
		}
		if len(kinds) > 0 {
			match := false
			for _, kind := range kinds {
				if e.Kind == kind {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		selected = append(selected, eid)
	}
	sort.Strings(selected)
	result := NeighborPage{Edges: []domain.Edge{}, Nodes: []domain.Node{}, Total: len(selected), NextOffset: -1}
	result.Nodes = append(result.Nodes, cloneNode(i.nodes[id]))
	if offset >= len(selected) {
		return result, nil
	}
	end := offset + limit
	if end < len(selected) {
		result.NextOffset = end
	} else {
		end = len(selected)
	}
	seen := map[string]bool{id: true}
	for _, eid := range selected[offset:end] {
		e := i.edges[eid]
		result.Edges = append(result.Edges, cloneEdge(e))
		for _, nid := range []string{e.Source, e.Target} {
			if nid != "" && !seen[nid] {
				seen[nid] = true
				result.Nodes = append(result.Nodes, cloneNode(i.nodes[nid]))
			}
		}
	}
	return result, nil
}
