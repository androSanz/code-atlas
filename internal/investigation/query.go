// Package investigation provides bounded, explainable queries over static facts.
package investigation

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"codeatlas/internal/architecture"
	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
)

const Version = "investigation-v1"

type Query struct {
	Intent    string          `json:"intent"`
	Focus     string          `json:"focus,omitempty"`
	Text      string          `json:"text,omitempty"`
	Direction graph.Direction `json:"direction"`
	Depth     int             `json:"depth"`
	Limit     int             `json:"limit"`
	Probable  bool            `json:"probable"`
}
type Result struct {
	Score      int         `json:"score,omitempty"`
	Node       domain.Node `json:"node"`
	Origin     string      `json:"origin,omitempty"`
	Reason     string      `json:"reason"`
	Depth      int         `json:"depth"`
	Confidence string      `json:"confidence"`
	Path       []string    `json:"path"`
	Groups     []string    `json:"groups"`
}
type Response struct {
	SchemaVersion string   `json:"schemaVersion"`
	Query         Query    `json:"query"`
	Results       []Result `json:"results"`
	Unresolved    []string `json:"unresolved"`
	Truncated     bool     `json:"truncated"`
	Complete      bool     `json:"complete"`
	Warning       string   `json:"warning"`
}

// Run uses the existing graph traversal. Each path is one chosen shortest
// structural path, not a runtime trace or an exhaustive set of alternatives.
func Run(ctx context.Context, g domain.Graph, p *architecture.Projection, q Query) (Response, error) {
	if q.Intent != "locate" && q.Intent != "understand" && q.Intent != "investigate" && q.Intent != "impact" {
		return Response{}, fmt.Errorf("unknown intent")
	}
	if q.Depth < 0 || q.Depth > 100 || q.Limit < 1 || q.Limit > 1000 {
		return Response{}, fmt.Errorf("depth must be 0..100 and limit 1..1000")
	}
	if q.Direction == "" {
		q.Direction = graph.Incoming
	}
	if q.Direction != graph.Incoming && q.Direction != graph.Outgoing && q.Direction != graph.Both {
		return Response{}, fmt.Errorf("invalid direction")
	}
	idx, err := graph.New(g)
	if err != nil {
		return Response{}, err
	}
	out := Response{SchemaVersion: Version, Query: q, Results: []Result{}, Unresolved: []string{}, Complete: g.Complete, Warning: "Dependencias estáticas potenciales. Las referencias dinámicas pueden faltar."}
	files := map[string][]string{}
	nodeGroups := map[string][]string{}
	if p != nil {
		for _, m := range p.Memberships {
			nodeGroups[m.NodeID] = append(nodeGroups[m.NodeID], m.GroupID)
			if m.Rule != "annotations-v1" {
				files[m.Path] = append(files[m.Path], m.GroupID)
			}
		}
	}
	groups := func(n domain.Node) []string {
		out := append([]string{}, files[n.Path]...)
		for _, id := range nodeGroups[n.ID] {
			found := false
			for _, existing := range out {
				if existing == id {
					found = true
					break
				}
			}
			if !found {
				out = append(out, id)
			}
		}
		return out
	}
	if q.Intent == "locate" {
		query := strings.ToLower(strings.TrimSpace(q.Text))
		for _, n := range g.Nodes {
			if err := ctx.Err(); err != nil {
				return Response{}, err
			}
			name, qualified, path := strings.ToLower(n.Name), strings.ToLower(n.QualifiedName), strings.ToLower(n.Path)
			score, reason := 0, "Listado sin filtro"
			if query != "" {
				switch {
				case name == query:
					score, reason = 4, "Nombre exacto"
				case qualified == query:
					score, reason = 3, "Nombre cualificado exacto"
				case strings.HasPrefix(name, query):
					score, reason = 2, "Prefijo del nombre"
				case strings.Contains(name, query) || strings.Contains(qualified, query):
					score, reason = 1, "Coincidencia en nombre"
				case strings.Contains(path, query):
					score, reason = 1, "Coincidencia en ruta"
				default:
					continue
				}
			}
			out.Results = append(out.Results, Result{Node: n, Reason: reason, Score: score, Confidence: "unknown", Path: []string{}, Groups: groups(n)})
		}
		sort.Slice(out.Results, func(i, j int) bool {
			a, b := out.Results[i], out.Results[j]
			if a.Score != b.Score {
				return a.Score > b.Score
			}
			if a.Node.Path != b.Node.Path {
				return a.Node.Path < b.Node.Path
			}
			if a.Node.QualifiedName != b.Node.QualifiedName {
				return a.Node.QualifiedName < b.Node.QualifiedName
			}
			return a.Node.ID < b.Node.ID
		})
		if len(out.Results) > q.Limit {
			out.Results = out.Results[:q.Limit]
			out.Truncated = true
		}
		return out, nil
	}
	if q.Intent == "impact" && p != nil {
		groupIDs := map[string]bool{}
		for _, g := range p.Groups {
			if g.ID == q.Focus {
				groupIDs[g.ID] = true
			}
		}
		if len(groupIDs) > 0 {
			for changed := true; changed; {
				changed = false
				for _, g := range p.Groups {
					if !groupIDs[g.ID] && hasAncestor(g, groupIDs) {
						groupIDs[g.ID] = true
						changed = true
					}
				}
			}
			paths, direct := map[string]bool{}, map[string]bool{}
			for _, m := range p.Memberships {
				if groupIDs[m.GroupID] {
					direct[m.NodeID] = true
					if m.Rule != "annotations-v1" && m.Path != "" {
						paths[m.Path] = true
					}
				}
			}
			seeds := []string{}
			for _, n := range g.Nodes {
				if direct[n.ID] || (n.Path != "" && paths[n.Path]) {
					seeds = append(seeds, n.ID)
				}
			}
			sort.Strings(seeds)
			if len(seeds) > 32 {
				seeds = seeds[:32]
				out.Truncated = true
			}
			seen := map[string]bool{}
			for _, seed := range seeds {
				if err := ctx.Err(); err != nil {
					return Response{}, err
				}
				v, err := idx.Impact(seed, q.Direction, q.Depth, q.Limit, graph.Filter{IncludeProbable: q.Probable})
				if err != nil {
					return Response{}, err
				}
				if v.Truncated {
					out.Truncated = true
				}
				paths := map[string][]string{seed: {}}
				for _, visit := range v.Visits {
					path := []string{}
					if visit.ViaEdge != "" {
						e, _ := idx.Edge(visit.ViaEdge)
						prev := e.Source
						if prev == visit.Node.ID {
							prev = e.Target
						}
						path = append(append(path, paths[prev]...), e.ID)
					}
					paths[visit.Node.ID] = path
					if seen[visit.Node.ID] {
						continue
					}
					if len(out.Results) >= q.Limit {
						out.Truncated = true
						break
					}
					seen[visit.Node.ID] = true
					out.Results = append(out.Results, Result{Node: visit.Node, Origin: seed, Reason: "Impacto potencial desde miembro del grupo", Depth: visit.Depth, Confidence: visit.Confidence, Path: path, Groups: groups(visit.Node)})
				}
			}
			out.Warning += " Se muestra un camino por elemento y hasta 32 miembros iniciales."
			return out, nil
		}
	}
	if _, ok := idx.Node(q.Focus); !ok {
		return Response{}, fmt.Errorf("unknown focus")
	}
	visits, err := idx.Impact(q.Focus, q.Direction, q.Depth, q.Limit, graph.Filter{IncludeProbable: q.Probable})
	if err != nil {
		return Response{}, err
	}
	out.Truncated = visits.Truncated
	paths := map[string][]string{q.Focus: {}}
	unresolved := map[string]bool{}
	for _, v := range visits.Visits {
		if err := ctx.Err(); err != nil {
			return Response{}, err
		}
		path := []string{}
		reason := "Elemento seleccionado"
		if v.ViaEdge != "" {
			e, _ := idx.Edge(v.ViaEdge)
			prev := e.Source
			if prev == v.Node.ID {
				prev = e.Target
			}
			path = append(append(path, paths[prev]...), e.ID)
			reason = "Dependencia estática " + e.Kind
		}
		paths[v.Node.ID] = path
		out.Results = append(out.Results, Result{Node: v.Node, Reason: reason, Depth: v.Depth, Confidence: v.Confidence, Path: path, Groups: groups(v.Node)})
		// Outgoing unresolved references cannot be traversed, but remain visible.
		for offset := 0; ; {
			page, err := idx.Neighbors(v.Node.ID, graph.Outgoing, nil, "unresolved", offset, 500)
			if err != nil {
				return Response{}, err
			}
			for _, e := range page.Edges {
				unresolved[e.ID] = true
			}
			if page.NextOffset < 0 {
				break
			}
			offset = page.NextOffset
			if len(unresolved) >= q.Limit {
				out.Truncated = true
				break
			}
		}
	}
	for id := range unresolved {
		out.Unresolved = append(out.Unresolved, id)
	}
	sort.Strings(out.Unresolved)
	if len(out.Unresolved) > q.Limit {
		out.Unresolved = out.Unresolved[:q.Limit]
		out.Truncated = true
	}
	return out, nil
}

func hasAncestor(g architecture.Group, ids map[string]bool) bool {
	for _, parent := range architecture.GroupParents(g) {
		if ids[parent] {
			return true
		}
	}
	return false
}
