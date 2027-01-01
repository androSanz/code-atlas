package architecture

import (
	"context"
	"fmt"
	"sort"

	"codeatlas/internal/annotations"
	"codeatlas/internal/domain"
)

// ApplyAnnotations returns a new projection. Only accepted reviews participate.
// The original graph, structural projection and sidecar are never modified.
func ApplyAnnotations(ctx context.Context, base *Projection, sidecar annotations.Sidecar, rootID string, graph domain.Graph) (*Projection, error) {
	if err := sidecar.Validate(rootID, base.Fingerprint, graph); err != nil {
		return nil, err
	}
	p := *base
	p.Diagnostics = append([]string{}, base.Diagnostics...)
	p.ID = domain.ID("ReviewedProjection", base.ID, fmt.Sprint(sidecar.Revision), digest(sidecar))
	p.Groups = append([]Group{}, base.Groups...)
	p.Memberships = append([]Membership{}, base.Memberships...)
	p.Unresolved = []string{}
	p.Dependencies = []Dependency{}
	p.owners = map[string][]string{}
	for id, owners := range base.owners {
		p.owners[id] = append([]string{}, owners...)
	}
	nodes := map[string]domain.Node{}
	external := map[string]bool{}
	for _, n := range graph.Nodes {
		nodes[n.ID] = n
		if n.Kind == "ExternalDependency" {
			external[n.ID] = true
		}
	}
	ids := map[string]string{}
	for _, g := range sidecar.Groups {
		if g.Review == "accepted" {
			ids[g.ID] = domain.ID("ReviewedGroup", rootID, g.ID)
		}
	}
	index := map[string]int{}
	for i, g := range p.Groups {
		index[g.ID] = i
	}
	for _, g := range sidecar.Groups {
		id := ids[g.ID]
		if id == "" {
			continue
		}
		parents := []string{}
		for _, parent := range g.Parents {
			if ids[parent] == "" {
				return nil, fmt.Errorf("accepted group %q has unaccepted parent %q", g.ID, parent)
			}
			parents = append(parents, ids[parent])
		}
		if len(parents) == 0 {
			parents = append(parents, p.Root)
		}
		sort.Strings(parents)
		index[id] = len(p.Groups)
		p.Groups = append(p.Groups, Group{ID: id, Parent: parents[0], Parents: parents, Name: g.Name, Path: g.Name, Origin: g.Origin, AnnotationID: g.ID, Review: g.Review, Reason: g.Reason, DirectMembers: len(g.NodeIDs)})
		for _, nodeID := range g.NodeIDs {
			n := nodes[nodeID]
			p.Memberships = append(p.Memberships, Membership{GroupID: id, NodeID: nodeID, Path: n.Path, Rule: "annotations-v1"})
			p.owners[nodeID] = append(p.owners[nodeID], id)
		}
	}
	for _, g := range p.Groups {
		if g.AnnotationID == "" {
			continue
		}
		for _, parent := range GroupParents(g) {
			if i, ok := index[parent]; ok {
				p.Groups[i].Children++
			}
		}
	}
	sort.Slice(p.Groups, func(i, j int) bool { return p.Groups[i].ID < p.Groups[j].ID })
	sort.Slice(p.Memberships, func(i, j int) bool {
		a, b := p.Memberships[i], p.Memberships[j]
		if a.NodeID == b.NodeID {
			return a.GroupID < b.GroupID
		}
		return a.NodeID < b.NodeID
	})
	edges := append([]domain.Edge{}, graph.Edges...)
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })
	deps := aggregate(ctx, &p, edges, p.owners, external, MaxPairs)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, d := range deps {
		p.Dependencies = append(p.Dependencies, *d)
	}
	sort.Slice(p.Dependencies, func(i, j int) bool { return p.Dependencies[i].ID < p.Dependencies[j].ID })
	sort.Strings(p.Unresolved)
	p.Cycles = cycles(&p)
	return &p, nil
}
