// Package diff compares validated snapshots by stable graph identity.
package diff

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"codeatlas/internal/domain"
	"codeatlas/internal/snapshot"
)

type Change[T any] struct {
	ID                string `json:"id"`
	Before            T      `json:"before"`
	After             T      `json:"after"`
	AttributesChanged bool   `json:"attributesChanged"`
	EvidenceChanged   bool   `json:"evidenceChanged"`
}

type Changes[T any] struct {
	Added   []T         `json:"added"`
	Removed []T         `json:"removed"`
	Changed []Change[T] `json:"changed"`
}

const Version = "comparison-v1"

type Comparison struct {
	SchemaVersion string               `json:"schemaVersion"`
	BeforeID      string               `json:"beforeId"`
	AfterID       string               `json:"afterId"`
	Warnings      []string             `json:"warnings"`
	Nodes         Changes[domain.Node] `json:"nodes"`
	Edges         Changes[domain.Edge] `json:"edges"`
}

// Compare rejects incompatible schemas and, by default, different roots.
// Explicitly associating roots permits comparison of copied or moved projects.
func Compare(before, after snapshot.Snapshot, allowDifferentRoots bool) (Comparison, error) {
	if err := snapshot.Validate(before); err != nil {
		return Comparison{}, fmt.Errorf("snapshot anterior inválido: %w", err)
	}
	if err := snapshot.Validate(after); err != nil {
		return Comparison{}, fmt.Errorf("snapshot posterior inválido: %w", err)
	}
	if before.SchemaVersion != after.SchemaVersion || before.Graph.SchemaVersion != after.Graph.SchemaVersion {
		return Comparison{}, fmt.Errorf("esquemas incompatibles")
	}
	if before.RootID != after.RootID && !allowDifferentRoots {
		return Comparison{}, fmt.Errorf("raíces distintas; asocia las raíces explícitamente")
	}
	result := Comparison{SchemaVersion: Version, BeforeID: before.ID, AfterID: after.ID, Warnings: []string{}}
	if before.RootID != after.RootID {
		result.Warnings = append(result.Warnings, "Se asociaron raíces distintas")
	}
	if !before.Graph.Complete || !after.Graph.Complete {
		result.Warnings = append(result.Warnings, "Una o ambas capturas son parciales")
	}
	if before.ConfigHash != after.ConfigHash {
		result.Warnings = append(result.Warnings, "Cambió la configuración efectiva; puede variar la cobertura")
	}
	if before.AnalyzerVersion != after.AnalyzerVersion || !reflect.DeepEqual(before.GrammarVersions, after.GrammarVersions) {
		result.Warnings = append(result.Warnings, "Cambió el analizador o sus gramáticas; puede variar la cobertura")
	}
	result.Nodes = compare(before.Graph.Nodes, after.Graph.Nodes, func(n domain.Node) string { return n.ID },
		func(a, b domain.Node) (bool, bool) { return !reflect.DeepEqual(a, b), false })
	result.Edges = compare(before.Graph.Edges, after.Graph.Edges, func(e domain.Edge) string { return e.ID },
		func(a, b domain.Edge) (bool, bool) {
			ae, be := canonicalEvidence(a.Evidence), canonicalEvidence(b.Evidence)
			a.Evidence, b.Evidence = nil, nil
			return !reflect.DeepEqual(a, b), !reflect.DeepEqual(ae, be)
		})
	return result, nil
}

func canonicalEvidence(e []domain.Evidence) []string {
	out := make([]string, 0, len(e))
	for _, v := range e {
		data, _ := json.Marshal(v)
		out = append(out, string(data))
	}
	sort.Strings(out)
	return out
}

func compare[T any](before, after []T, id func(T) string, changed func(T, T) (bool, bool)) Changes[T] {
	a, b := map[string]T{}, map[string]T{}
	for _, v := range before {
		a[id(v)] = v
	}
	for _, v := range after {
		b[id(v)] = v
	}
	out := Changes[T]{Added: []T{}, Removed: []T{}, Changed: []Change[T]{}}
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		old, had := a[k]
		current, has := b[k]
		switch {
		case !had:
			out.Added = append(out.Added, current)
		case !has:
			out.Removed = append(out.Removed, old)
		default:
			attr, ev := changed(old, current)
			if attr || ev {
				out.Changed = append(out.Changed, Change[T]{ID: k, Before: old, After: current, AttributesChanged: attr, EvidenceChanged: ev})
			}
		}
	}
	return out
}

type Counts struct {
	Added   int `json:"added"`
	Removed int `json:"removed"`
	Changed int `json:"changed"`
}

type Page struct {
	Comparison
	NodeCounts Counts `json:"nodeCounts"`
	EdgeCounts Counts `json:"edgeCounts"`
	NextOffset int    `json:"nextOffset"`
}

// Paginate applies the same offset to each of the six result lists.
func Paginate(c Comparison, offset, limit int) (Page, error) {
	if offset < 0 || limit < 1 || limit > 500 {
		return Page{}, fmt.Errorf("paginación inválida")
	}
	p := Page{Comparison: c, NodeCounts: Counts{len(c.Nodes.Added), len(c.Nodes.Removed), len(c.Nodes.Changed)},
		EdgeCounts: Counts{len(c.Edges.Added), len(c.Edges.Removed), len(c.Edges.Changed)}, NextOffset: -1}
	max := 0
	for _, n := range []int{p.NodeCounts.Added, p.NodeCounts.Removed, p.NodeCounts.Changed, p.EdgeCounts.Added, p.EdgeCounts.Removed, p.EdgeCounts.Changed} {
		if n > max {
			max = n
		}
	}
	if offset < max && max-offset > limit {
		p.NextOffset = offset + limit
	}
	p.Nodes = pageChanges(c.Nodes, offset, limit)
	p.Edges = pageChanges(c.Edges, offset, limit)
	return p, nil
}

func pageSlice[T any](items []T, offset, limit int) []T {
	if offset >= len(items) {
		return []T{}
	}
	end := len(items)
	if end-offset > limit {
		end = offset + limit
	}
	return items[offset:end]
}

func pageChanges[T any](c Changes[T], offset, limit int) Changes[T] {
	return Changes[T]{pageSlice(c.Added, offset, limit), pageSlice(c.Removed, offset, limit), pageSlice(c.Changed, offset, limit)}
}
