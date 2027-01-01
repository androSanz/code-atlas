// Package architecture derives read-only structural views from a validated graph.
package architecture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
)

const Version = "architecture-v1"
const Rule = "directories-v1"
const MaxPairs = 1000000

type Options struct {
	Depth int `json:"depth"`
}
type Group struct {
	Parents       []string `json:"parents,omitempty"`
	AnnotationID  string   `json:"annotationId,omitempty"`
	Review        string   `json:"review,omitempty"`
	Reason        string   `json:"reason,omitempty"`
	ID            string   `json:"id"`
	Parent        string   `json:"parent,omitempty"`
	Name          string   `json:"name"`
	Path          string   `json:"path"`
	Origin        string   `json:"origin"`
	DirectMembers int      `json:"directMembers"`
	Children      int      `json:"children"`
}
type Membership struct {
	GroupID string `json:"groupId"`
	NodeID  string `json:"nodeId"`
	Path    string `json:"path"`
	Rule    string `json:"rule"`
}
type Dependency struct {
	ID       string         `json:"id"`
	Source   string         `json:"source"`
	Target   string         `json:"target"`
	External bool           `json:"external,omitempty"`
	Counts   map[string]int `json:"counts"`
	EdgeIDs  []string       `json:"edgeIds"`
}
type Projection struct {
	owners        map[string][]string
	edgeLabels    map[string]string
	SchemaVersion string       `json:"schemaVersion"`
	ID            string       `json:"id"`
	SnapshotID    string       `json:"snapshotId"`
	Fingerprint   string       `json:"graphFingerprint"`
	Rule          string       `json:"rule"`
	Options       Options      `json:"options"`
	Root          string       `json:"rootGroup"`
	Complete      bool         `json:"complete"`
	Truncated     bool         `json:"truncated"`
	Diagnostics   []string     `json:"diagnostics"`
	Groups        []Group      `json:"groups"`
	Memberships   []Membership `json:"memberships"`
	Dependencies  []Dependency `json:"dependencies"`
	Unclassified  []string     `json:"unclassified"`
	Unresolved    []string     `json:"unresolved"`
	Cycles        [][]string   `json:"cycles"`
}

func digest(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
func groupID(key string) string { return domain.ID("ArchitectureGroup", Rule, key) }

// Build never reads the filesystem. It retains original IDs for evidence lookup.
func Build(ctx context.Context, snapshotID string, g domain.Graph, opts Options) (*Projection, error) {
	if opts.Depth == 0 {
		opts.Depth = 2
	}
	if opts.Depth < 1 || opts.Depth > 8 {
		return nil, fmt.Errorf("depth must be 1..8")
	}
	if _, err := graph.New(g); err != nil {
		return nil, err
	}
	nodes := append([]domain.Node{}, g.Nodes...)
	edges := append([]domain.Edge{}, g.Edges...)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })
	// Sort evidence too, so equivalent graphs have the same fingerprint.
	for i := range edges {
		edges[i].Evidence = append([]domain.Evidence{}, edges[i].Evidence...)
		sort.Slice(edges[i].Evidence, func(a, b int) bool { return digest(edges[i].Evidence[a]) < digest(edges[i].Evidence[b]) })
	}
	canonical := g
	canonical.Nodes = nodes
	canonical.Edges = edges
	canonical.Diagnostics = append([]domain.Diagnostic{}, g.Diagnostics...)
	sort.Slice(canonical.Diagnostics, func(i, j int) bool { return digest(canonical.Diagnostics[i]) < digest(canonical.Diagnostics[j]) })
	fp := digest(canonical)
	root := groupID(".")
	p := &Projection{SchemaVersion: Version, ID: domain.ID("ArchitectureProjection", fp, Rule, digest(opts)), SnapshotID: snapshotID, Fingerprint: fp, Rule: Rule, Options: opts, Root: root, Complete: g.Complete, Diagnostics: []string{}, Groups: []Group{}, Memberships: []Membership{}, Dependencies: []Dependency{}, Unclassified: []string{}, Unresolved: []string{}, Cycles: [][]string{}}
	if !g.Complete {
		p.Diagnostics = append(p.Diagnostics, "El análisis base es parcial")
	}
	groups := map[string]*Group{root: {ID: root, Name: "Proyecto", Path: ".", Origin: "structural"}}
	owner := map[string]string{}
	for _, n := range nodes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if n.Kind != "File" {
			continue
		}
		if n.Path == "" || path.Clean(n.Path) != n.Path || strings.HasPrefix(n.Path, "../") {
			p.Unclassified = append(p.Unclassified, n.ID)
			continue
		}
		dir := path.Dir(n.Path)
		current := "."
		parent := root
		if dir != "." {
			parts := strings.Split(dir, "/")
			if len(parts) > opts.Depth {
				parts = parts[:opts.Depth]
			}
			for _, part := range parts {
				current = path.Join(current, part)
				id := groupID(current)
				if groups[id] == nil {
					groups[id] = &Group{ID: id, Parent: parent, Name: part, Path: current, Origin: "structural"}
					groups[parent].Children++
				}
				parent = id
			}
		} else {
			current = "./@root-files"
			id := groupID(current)
			if groups[id] == nil {
				groups[id] = &Group{ID: id, Parent: root, Name: "Archivos raíz", Path: ".", Origin: "structural"}
				groups[root].Children++
			}
			parent = id
		}
		groups[parent].DirectMembers++
		p.Memberships = append(p.Memberships, Membership{parent, n.ID, n.Path, Rule})
		owner[n.ID] = parent
	}
	// Symbols use their file path without creating redundant direct memberships.
	fileOwners := map[string]string{}
	for _, n := range nodes {
		if n.Kind == "File" && owner[n.ID] != "" {
			fileOwners[n.Path] = owner[n.ID]
		}
	}
	external := map[string]bool{}
	for _, n := range nodes {
		if owner[n.ID] != "" {
			continue
		}
		if n.Kind == "ExternalDependency" {
			external[n.ID] = true
			continue
		}
		if n.Path != "" {
			if n.Kind == "Project" {
				dir := path.Dir(n.Path)
				for dir != "." {
					if id := groupID(dir); groups[id] != nil {
						owner[n.ID] = id
						break
					}
					dir = path.Dir(dir)
				}
				if owner[n.ID] != "" {
					continue
				}
				if id := groupID("./@root-files"); groups[id] != nil {
					owner[n.ID] = id
					continue
				}
				id := groupID("./@root-project")
				if groups[id] == nil {
					groups[id] = &Group{ID: id, Parent: root, Name: "Proyecto raíz", Path: ".", Origin: "structural"}
					groups[root].Children++
				}
				owner[n.ID] = id
				continue
			} else if id := fileOwners[n.Path]; id != "" {
				owner[n.ID] = id
				continue
			}
		}
		if n.Kind != "Project" || n.Path != "" {
			p.Unclassified = append(p.Unclassified, n.ID)
		}
	}
	// Projects are direct members as well as dependency endpoints. Retaining
	// their membership makes project-only groups navigable and investigable.
	for _, n := range nodes {
		if n.Kind == "Project" && owner[n.ID] != "" {
			groups[owner[n.ID]].DirectMembers++
			p.Memberships = append(p.Memberships, Membership{owner[n.ID], n.ID, n.Path, Rule})
		}
	}
	for _, v := range groups {
		p.Groups = append(p.Groups, *v)
	}
	sort.Slice(p.Groups, func(i, j int) bool {
		return p.Groups[i].Path < p.Groups[j].Path || (p.Groups[i].Path == p.Groups[j].Path && p.Groups[i].ID < p.Groups[j].ID)
	})
	p.edgeLabels = map[string]string{}
	for _, e := range edges {
		p.edgeLabels[e.ID] = e.Kind + ":" + e.Resolution
	}
	owners := map[string][]string{}
	for node, group := range owner {
		owners[node] = []string{group}
	}
	p.owners = owners
	deps := aggregate(ctx, p, edges, owners, external, MaxPairs)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, d := range deps {
		p.Dependencies = append(p.Dependencies, *d)
	}
	sort.Slice(p.Dependencies, func(i, j int) bool { return p.Dependencies[i].ID < p.Dependencies[j].ID })
	sort.Slice(p.Memberships, func(i, j int) bool { return p.Memberships[i].NodeID < p.Memberships[j].NodeID })
	sort.Strings(p.Unclassified)
	sort.Strings(p.Unresolved)
	p.Cycles = cycles(p)
	return p, nil
}

// aggregate supports overlapping memberships and deduplicates each edge per pair.
func aggregate(ctx context.Context, p *Projection, edges []domain.Edge, owners map[string][]string, external map[string]bool, budget int) map[string]*Dependency {
	deps := map[string]*Dependency{}
	allowed := map[string]bool{"IMPORTS": true, "CALLS": true, "REFERENCES": true, "IMPLEMENTS": true, "EXTENDS": true, "PROJECT_REFERENCES": true, "DEPENDS_ON": true}
	used := 0
edgeLoop:
	for _, e := range edges {
		if ctx.Err() != nil {
			break
		}
		if !allowed[e.Kind] {
			continue
		}
		if e.Target == "" {
			p.Unresolved = append(p.Unresolved, e.ID)
			continue
		}
		targets := owners[e.Target]
		ext := external[e.Target]
		if ext {
			targets = []string{e.Target}
		}
		seen := map[string]bool{}
		for _, a := range owners[e.Source] {
			for _, b := range targets {
				key := domain.ID("GroupDependency", a, b)
				if seen[key] {
					continue
				}
				seen[key] = true
				if used >= budget {
					p.Truncated = true
					continue edgeLoop
				}
				used++
				d := deps[key]
				if d == nil {
					d = &Dependency{ID: key, Source: a, Target: b, External: ext, Counts: map[string]int{}, EdgeIDs: []string{}}
					deps[key] = d
				}
				d.Counts[e.Kind+":"+e.Resolution]++
				d.EdgeIDs = append(d.EdgeIDs, e.ID)
			}
		}
	}
	if p.Truncated {
		p.Diagnostics = append(p.Diagnostics, "Se alcanzó el límite de contribuciones")
	}
	return deps
}

// cycles computes strongly connected components across distinct groups.
func cycles(p *Projection) [][]string {
	out, in := map[string][]string{}, map[string][]string{}
	for _, d := range p.Dependencies {
		if !d.External && d.Source != d.Target {
			out[d.Source] = append(out[d.Source], d.Target)
			in[d.Target] = append(in[d.Target], d.Source)
		}
	}
	seen := map[string]bool{}
	order := []string{}
	type frame struct {
		id   string
		next int
	}
	for _, g := range p.Groups {
		if seen[g.ID] {
			continue
		}
		seen[g.ID] = true
		stack := []frame{{id: g.ID}}
		for len(stack) > 0 {
			t := &stack[len(stack)-1]
			if t.next == len(out[t.id]) {
				order = append(order, t.id)
				stack = stack[:len(stack)-1]
				continue
			}
			n := out[t.id][t.next]
			t.next++
			if !seen[n] {
				seen[n] = true
				stack = append(stack, frame{id: n})
			}
		}
	}
	seen = map[string]bool{}
	result := [][]string{}
	for i := len(order) - 1; i >= 0; i-- {
		s := order[i]
		if seen[s] {
			continue
		}
		seen[s] = true
		stack := []string{s}
		c := []string{}
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			c = append(c, n)
			for _, v := range in[n] {
				if !seen[v] {
					seen[v] = true
					stack = append(stack, v)
				}
			}
		}
		if len(c) > 1 {
			sort.Strings(c)
			result = append(result, c)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i][0] < result[j][0] })
	return result
}
