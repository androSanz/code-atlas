// Package flows constructs static candidates. It never observes execution.
package flows

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
)

const Version = "flows-v1"

type Operation struct {
	EdgeID string `json:"edgeId"`
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
}
type Branch struct {
	Path    string               `json:"path"`
	Context domain.SyntaxContext `json:"context"`
	EdgeIDs []string             `json:"edgeIds"`
}
type Candidate struct {
	Operations    []Operation   `json:"operations"`
	Branches      []Branch      `json:"branches"`
	SchemaVersion string        `json:"schemaVersion"`
	Kind          string        `json:"kind"`
	Entry         string        `json:"entry"`
	EntryReason   string        `json:"entryReason"`
	Nodes         []domain.Node `json:"nodes"`
	Edges         []domain.Edge `json:"edges"`
	Unresolved    []domain.Edge `json:"unresolved"`
	Truncated     bool          `json:"truncated"`
	Warning       string        `json:"warning"`
}

// Build follows static CALLS only. Edge order is not execution order.
func Build(ctx context.Context, g domain.Graph, entry string, depth, limit int) (Candidate, error) {
	if depth < 0 || depth > 20 || limit < 1 || limit > 1000 {
		return Candidate{}, fmt.Errorf("depth must be 0..20 and limit 1..1000")
	}
	idx, err := graph.New(g)
	if err != nil {
		return Candidate{}, err
	}
	if _, ok := idx.Node(entry); !ok {
		return Candidate{}, fmt.Errorf("unknown entry")
	}
	visits, err := idx.Impact(entry, graph.Outgoing, depth, limit, graph.Filter{Kinds: []string{"CALLS"}, IncludeProbable: true})
	if err != nil {
		return Candidate{}, err
	}
	c := Candidate{SchemaVersion: Version, Kind: "STATIC_FLOW_CANDIDATE", Entry: entry, EntryReason: "Punto de entrada seleccionado por el usuario", Nodes: []domain.Node{}, Edges: []domain.Edge{}, Unresolved: []domain.Edge{}, Truncated: visits.Truncated, Warning: "Candidato estático. El orden de las relaciones no indica ejecución ni condiciones."}
	included := map[string]bool{}
	for _, v := range visits.Visits {
		included[v.Node.ID] = true
	}
	seen := map[string]bool{}
	for _, v := range visits.Visits {
		if err := ctx.Err(); err != nil {
			return Candidate{}, err
		}
		c.Nodes = append(c.Nodes, v.Node)
		for off := 0; ; {
			page, err := idx.Neighbors(v.Node.ID, graph.Outgoing, []string{"CALLS"}, "", off, 500)
			if err != nil {
				return Candidate{}, err
			}
			for _, e := range page.Edges {
				if seen[e.ID] {
					continue
				}
				seen[e.ID] = true
				if e.Target != "" && !included[e.Target] {
					c.Truncated = true
					continue
				}
				if len(c.Edges)+len(c.Unresolved) >= limit {
					c.Truncated = true
					break
				}
				if e.Target == "" {
					c.Unresolved = append(c.Unresolved, e)
				} else {
					c.Edges = append(c.Edges, e)
				}
			}
			if page.NextOffset < 0 || c.Truncated {
				break
			}
			off = page.NextOffset
		}
	}
	c.Operations = []Operation{}
	c.Branches = []Branch{}
	all := append(append([]domain.Edge{}, c.Edges...), c.Unresolved...)
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	branchIndex := map[string]int{}
	for _, edge := range all {
		kind, reason := "STATIC_CALL", "Llamada estática posible"
		if edge.Resolution == "unresolved" {
			kind, reason = "UNRESOLVED_CALL", "Destino sin resolver"
		}
		if strings.HasSuffix(edge.Reference, ".on") || strings.HasSuffix(edge.Reference, ".addEventListener") || strings.HasSuffix(edge.Reference, ".once") {
			kind, reason = "POSSIBLE_EVENT_REGISTRATION", "Nombre compatible con registro de evento; callback sin confirmar"
		} else if strings.HasSuffix(edge.Reference, ".then") || strings.HasSuffix(edge.Reference, ".catch") {
			kind, reason = "POSSIBLE_PROMISE_CONTINUATION", "Nombre compatible con continuación; orden y receptor sin confirmar"
		}
		c.Operations = append(c.Operations, Operation{edge.ID, kind, reason})
		for _, ev := range edge.Evidence {
			for _, control := range ev.Context {
				key := domain.ID("LexicalBranch", ev.Path, control.Kind, fmt.Sprint(control.Range.StartByte), fmt.Sprint(control.Range.EndByte))
				i, ok := branchIndex[key]
				if !ok {
					i = len(c.Branches)
					branchIndex[key] = i
					c.Branches = append(c.Branches, Branch{Path: ev.Path, Context: control, EdgeIDs: []string{}})
				}
				found := false
				for _, id := range c.Branches[i].EdgeIDs {
					if id == edge.ID {
						found = true
					}
				}
				if !found {
					c.Branches[i].EdgeIDs = append(c.Branches[i].EdgeIDs, edge.ID)
				}
			}
		}
	}
	return c, nil
}

type EntryCandidate struct {
	Signal          string      `json:"signal"`
	SupportingEdges []string    `json:"supportingEdges,omitempty"`
	Node            domain.Node `json:"node"`
	Edge            domain.Edge `json:"edge"`
	Reason          string      `json:"reason"`
}

// Entries returns explicit exports as candidates, without assigning business meaning.
func Entries(g domain.Graph, limit int) ([]EntryCandidate, bool, error) {
	if limit < 1 || limit > 1000 {
		return nil, false, fmt.Errorf("limit must be 1..1000")
	}
	idx, err := graph.New(g)
	if err != nil {
		return nil, false, err
	}
	edges := append([]domain.Edge{}, g.Edges...)
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })
	out := []EntryCandidate{}
	seen := map[string]bool{}
	for _, e := range edges {
		if e.Kind != "EXPORTS" || e.Target == "" || seen[e.Target] {
			continue
		}
		n, ok := idx.Node(e.Target)
		if !ok || (n.Kind != "Function" && n.Kind != "Class" && n.Kind != "Method") {
			continue
		}
		if len(out) >= limit {
			return out, true, nil
		}
		seen[e.Target] = true
		out = append(out, EntryCandidate{Signal: "export", Node: n, Edge: e, Reason: "Declaración exportada, posible entrada pública"})
	}
	// Route registration is a syntactic hint only. Receiver identity and
	// handler binding are not inferred from the method name.
	frameworks := map[string][]string{}
	for _, e := range edges {
		if e.Kind != "IMPORTS" || (e.Reference != "express" && e.Reference != "fastify") {
			continue
		}
		for _, ev := range e.Evidence {
			frameworks[ev.Path] = append(frameworks[ev.Path], e.ID)
		}
	}
	for _, e := range edges {
		if e.Kind != "CALLS" {
			continue
		}
		parts := strings.Split(e.Reference, ".")
		if len(parts) != 2 {
			continue
		}
		if parts[1] == "on" || parts[1] == "once" || parts[1] == "addEventListener" {
			if !seen[e.Source] {
				if n, ok := idx.Node(e.Source); ok {
					if len(out) >= limit {
						return out, true, nil
					}
					seen[e.Source] = true
					out = append(out, EntryCandidate{Signal: "event-registration", Node: n, Edge: e, Reason: "Posible registro de evento en este ámbito; callback sin confirmar"})
				}
			}
			continue
		}
		switch parts[1] {
		case "get", "post", "put", "patch", "delete", "all":
		default:
			continue
		}
		var support []string
		for _, ev := range e.Evidence {
			support = append(support, frameworks[ev.Path]...)
		}
		if len(support) == 0 || seen[e.Source] {
			continue
		}
		n, ok := idx.Node(e.Source)
		if !ok {
			continue
		}
		if len(out) >= limit {
			return out, true, nil
		}
		seen[e.Source] = true
		out = append(out, EntryCandidate{Signal: "route-registration", SupportingEdges: support, Node: n, Edge: e, Reason: "Posible registro de ruta en este ámbito; receptor y handler sin confirmar"})
	}
	return out, false, nil
}
