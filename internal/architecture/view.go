package architecture

import (
	"fmt"
	"sort"

	"codeatlas/internal/domain"
)

type View struct {
	ProjectionID string       `json:"projectionId"`
	SnapshotID   string       `json:"snapshotId"`
	Parent       string       `json:"parent"`
	Groups       []Group      `json:"groups"`
	Dependencies []Dependency `json:"dependencies"`
	Cycles       [][]string   `json:"cycles"`
	Unclassified []string     `json:"unclassified"`
	Unresolved   []string     `json:"unresolved"`
	Complete     bool         `json:"complete"`
	Truncated    bool         `json:"truncated"`
	Diagnostics  []string     `json:"diagnostics"`
}

// Overview returns the immediate children for existing callers.
func (p *Projection) Overview(parent string) (View, error) {
	return p.OverviewLevels(parent, 1)
}

// OverviewLevels includes descendants up to levels edges below parent.
// Direct members of parent remain represented by parent itself.
func (p *Projection) OverviewLevels(parent string, levels int) (View, error) {
	if levels < 1 || levels > 8 {
		return View{}, fmt.Errorf("levels must be 1..8")
	}
	explicitParent := parent != ""
	if parent == "" {
		parent = p.Root
	}
	groups := map[string]Group{}
	for _, g := range p.Groups {
		groups[g.ID] = g
	}
	if _, ok := groups[parent]; !ok {
		return View{}, fmt.Errorf("unknown group")
	}
	v := View{ProjectionID: p.ID, SnapshotID: p.SnapshotID, Parent: parent, Groups: []Group{}, Dependencies: []Dependency{}, Unclassified: p.Unclassified, Unresolved: p.Unresolved, Complete: p.Complete, Truncated: p.Truncated, Diagnostics: p.Diagnostics}
	children := map[string][]string{}
	for _, g := range p.Groups {
		for _, id := range GroupParents(g) {
			children[id] = append(children[id], g.ID)
		}
	}
	included := map[string]bool{parent: true}
	frontier := []string{parent}
	for depth := 0; depth < levels && len(frontier) > 0; depth++ {
		next := []string{}
		for _, id := range frontier {
			for _, child := range children[id] {
				if !included[child] {
					included[child] = true
					next = append(next, child)
				}
			}
		}
		frontier = next
	}
	for _, g := range p.Groups {
		if included[g.ID] && (g.ID != parent || explicitParent || g.DirectMembers > 0) {
			v.Groups = append(v.Groups, g)
		}
	}
	visible := map[string]bool{}
	for _, g := range v.Groups {
		visible[g.ID] = true
	}
	// A reviewed group can have multiple parents. Preserve each visible
	// ancestor and deduplicate it before rolling up original evidence.
	roll := func(id string) []string {
		found, visited := map[string]bool{}, map[string]bool{}
		queue := []string{id}
		for len(queue) > 0 {
			id = queue[0]
			queue = queue[1:]
			if visited[id] {
				continue
			}
			visited[id] = true
			if visible[id] {
				found[id] = true
				continue
			}
			g, ok := groups[id]
			if !ok {
				continue
			}
			queue = append(queue, GroupParents(g)...)
		}
		out := []string{}
		for id := range found {
			out = append(out, id)
		}
		sort.Strings(out)
		return out
	}
	deps := map[string]*Dependency{}
	total := 0
	seen := map[string]map[string]bool{}
	for _, d := range p.Dependencies {
		sources := roll(d.Source)
		targets := []string{d.Target}
		if !d.External {
			targets = roll(d.Target)
		}
		for _, a := range sources {
			for _, b := range targets {
				key := domain.ID("GroupDependency", a, b)
				x := deps[key]
				if x == nil {
					x = &Dependency{ID: key, Source: a, Target: b, External: d.External, Counts: map[string]int{}, EdgeIDs: []string{}}
					deps[key] = x
				}
				if seen[key] == nil {
					seen[key] = map[string]bool{}
				}
				for _, e := range d.EdgeIDs {
					if seen[key][e] {
						continue
					}
					seen[key][e] = true
					if total >= MaxPairs {
						v.Truncated = true
						continue
					}
					x.EdgeIDs = append(x.EdgeIDs, e)
					total++
					if label := p.edgeLabels[e]; label != "" {
						x.Counts[label]++
					}
				}
			}
		}
	}
	for _, d := range deps {
		sort.Strings(d.EdgeIDs)
		v.Dependencies = append(v.Dependencies, *d)
	}
	sort.Slice(v.Dependencies, func(i, j int) bool { return v.Dependencies[i].ID < v.Dependencies[j].ID })
	tmp := Projection{Groups: v.Groups, Dependencies: v.Dependencies}
	v.Cycles = cycles(&tmp)
	return v, nil
}

// GroupParents includes the structural parent or all reviewed parents.
func GroupParents(g Group) []string {
	if len(g.Parents) > 0 {
		return g.Parents
	}
	if g.Parent != "" {
		return []string{g.Parent}
	}
	return nil
}
func HasParent(g Group, id string) bool {
	for _, parent := range GroupParents(g) {
		if parent == id {
			return true
		}
	}
	return false
}
