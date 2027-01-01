// Package graph validates and queries the portable structural graph.
package graph

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"codeatlas/internal/domain"
)

type Index struct {
	nodes   map[string]domain.Node
	edges   map[string]domain.Edge
	out, in map[string][]string
}

var nodeKinds = map[string]bool{
	"Project": true, "Module": true, "File": true, "Class": true, "Interface": true,
	"Method": true, "Function": true, "Property": true, "Variable": true, "Type": true,
	"Enum": true, "ExternalDependency": true,
}

var edgeKinds = map[string]bool{
	"CONTAINS": true, "IMPORTS": true, "EXPORTS": true, "REFERENCES": true,
	"CALLS": true, "IMPLEMENTS": true, "EXTENDS": true, "PROJECT_REFERENCES": true, "DEPENDS_ON": true,
}

func validPath(p string) bool {
	return p != "." && fs.ValidPath(p) && !strings.Contains(p, `\`)
}

func validRange(r domain.Range) bool {
	return r.StartByte >= 0 && r.EndByte >= r.StartByte &&
		r.StartLine >= 1 && r.EndLine >= r.StartLine &&
		r.StartColumn >= 1 && r.EndColumn >= 1 &&
		(r.EndLine > r.StartLine || r.EndColumn >= r.StartColumn)
}

func cloneNode(n domain.Node) domain.Node {
	if n.Range != nil {
		r := *n.Range
		n.Range = &r
	}
	return n
}

func cloneEdge(e domain.Edge) domain.Edge {
	e.Evidence = append([]domain.Evidence(nil), e.Evidence...)
	for i := range e.Evidence {
		e.Evidence[i].Context = append([]domain.SyntaxContext(nil), e.Evidence[i].Context...)
	}
	return e
}

// New validates the graph and builds immutable incoming/outgoing indexes.
// The index owns copies of the input's nodes, ranges and evidence.
func New(g domain.Graph) (*Index, error) {
	if g.SchemaVersion != domain.GraphVersion {
		return nil, fmt.Errorf("unsupported graph version %q", g.SchemaVersion)
	}
	idx := &Index{nodes: map[string]domain.Node{}, edges: map[string]domain.Edge{}, out: map[string][]string{}, in: map[string][]string{}}
	for _, n := range g.Nodes {
		if n.ID == "" || !nodeKinds[n.Kind] || n.Name == "" {
			return nil, fmt.Errorf("invalid node identity")
		}
		if _, ok := idx.nodes[n.ID]; ok {
			return nil, fmt.Errorf("duplicate node %q", n.ID)
		}
		if n.Path != "" && !validPath(n.Path) {
			return nil, fmt.Errorf("invalid node path %q", n.Path)
		}
		if n.Range != nil && (n.Path == "" || !validRange(*n.Range)) {
			return nil, fmt.Errorf("invalid node range %q", n.ID)
		}
		idx.nodes[n.ID] = cloneNode(n)
	}
	for _, e := range g.Edges {
		if e.ID == "" || !edgeKinds[e.Kind] {
			return nil, fmt.Errorf("invalid edge identity")
		}
		if _, ok := idx.edges[e.ID]; ok {
			return nil, fmt.Errorf("duplicate edge %q", e.ID)
		}
		if _, ok := idx.nodes[e.Source]; !ok {
			return nil, fmt.Errorf("missing source for edge %q", e.ID)
		}
		switch e.Resolution {
		case "confirmed":
			if e.Target == "" || e.Confidence != "high" {
				return nil, fmt.Errorf("invalid confirmed edge %q", e.ID)
			}
		case "probable":
			if e.Target == "" || (e.Confidence != "medium" && e.Confidence != "low") {
				return nil, fmt.Errorf("invalid probable edge %q", e.ID)
			}
		case "unresolved":
			if e.Target != "" || e.Confidence != "unknown" {
				return nil, fmt.Errorf("invalid unresolved edge %q", e.ID)
			}
		default:
			return nil, fmt.Errorf("invalid resolution for edge %q", e.ID)
		}
		if e.Target != "" {
			if _, ok := idx.nodes[e.Target]; !ok {
				return nil, fmt.Errorf("missing target for edge %q", e.ID)
			}
		}
		if len(e.Evidence) == 0 {
			return nil, fmt.Errorf("missing evidence for edge %q", e.ID)
		}
		for _, ev := range e.Evidence {
			if !validPath(ev.Path) || !validRange(ev.Range) || ev.Detector == "" || ev.RuleVersion == "" ||
				(ev.Basis != "syntax" && ev.Basis != "inference") || ev.Reason == "" {
				return nil, fmt.Errorf("invalid evidence for edge %q", e.ID)
			}
			for _, control := range ev.Context {
				if control.Kind == "" || !validRange(control.Range) || control.Range.StartByte > ev.Range.StartByte || control.Range.EndByte < ev.Range.EndByte {
					return nil, fmt.Errorf("invalid syntax context for edge %q", e.ID)
				}
			}
		}
		idx.edges[e.ID] = cloneEdge(e)
		idx.out[e.Source] = append(idx.out[e.Source], e.ID)
		if e.Target != "" {
			idx.in[e.Target] = append(idx.in[e.Target], e.ID)
		}
	}
	for _, list := range idx.out {
		sort.Strings(list)
	}
	for _, list := range idx.in {
		sort.Strings(list)
	}
	return idx, nil
}

func (i *Index) Node(id string) (domain.Node, bool) {
	n, ok := i.nodes[id]
	return cloneNode(n), ok
}

func (i *Index) Edge(id string) (domain.Edge, bool) {
	e, ok := i.edges[id]
	return cloneEdge(e), ok
}

type Filter struct {
	Kinds           []string
	IncludeProbable bool
}

func (f Filter) Validate() error {
	for _, kind := range f.Kinds {
		if !edgeKinds[kind] {
			return fmt.Errorf("unknown edge kind %q", kind)
		}
	}
	return nil
}

func (f Filter) allows(e domain.Edge) bool {
	if e.Target == "" || e.Resolution == "unresolved" || (e.Resolution == "probable" && !f.IncludeProbable) {
		return false
	}
	if len(f.Kinds) > 0 {
		for _, kind := range f.Kinds {
			if e.Kind == kind {
				return true
			}
		}
		return false
	}
	switch e.Kind {
	case "IMPORTS", "REFERENCES", "CALLS", "IMPLEMENTS", "EXTENDS", "PROJECT_REFERENCES", "DEPENDS_ON":
		return true
	}
	return false
}

type SearchResult struct {
	Nodes      []domain.Node `json:"nodes"`
	Total      int           `json:"total"`
	NextOffset int           `json:"nextOffset"`
}

// Search matches names, qualified names and paths, in stable order.
func (i *Index) Search(query string, offset, limit int) (SearchResult, error) {
	return i.SearchKind(query, "", offset, limit)
}

// SearchKind restricts search to a node kind when supplied.
func (i *Index) SearchKind(query, kind string, offset, limit int) (SearchResult, error) {
	if kind != "" && !nodeKinds[kind] {
		return SearchResult{}, fmt.Errorf("unknown node kind")
	}
	if offset < 0 || limit < 1 || limit > 500 {
		return SearchResult{}, fmt.Errorf("offset must be nonnegative and limit must be 1..500")
	}
	query = strings.ToLower(query)
	var matches []domain.Node
	for _, n := range i.nodes {
		if kind != "" && n.Kind != kind {
			continue
		}
		if strings.Contains(strings.ToLower(n.Name), query) || strings.Contains(strings.ToLower(n.QualifiedName), query) || strings.Contains(strings.ToLower(n.Path), query) {
			matches = append(matches, n)
		}
	}
	sort.Slice(matches, func(a, b int) bool {
		if matches[a].Path != matches[b].Path {
			return matches[a].Path < matches[b].Path
		}
		if matches[a].QualifiedName != matches[b].QualifiedName {
			return matches[a].QualifiedName < matches[b].QualifiedName
		}
		return matches[a].ID < matches[b].ID
	})
	result := SearchResult{Nodes: []domain.Node{}, Total: len(matches), NextOffset: -1}
	if offset >= len(matches) {
		return result, nil
	}
	end := offset + limit
	if end > len(matches) {
		end = len(matches)
	} else if end < len(matches) {
		result.NextOffset = end
	}
	for _, n := range matches[offset:end] {
		result.Nodes = append(result.Nodes, cloneNode(n))
	}
	return result, nil
}
