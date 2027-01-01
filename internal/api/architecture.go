package api

import (
	"net/http"
	"strconv"

	"codeatlas/internal/architecture"
)

func pageSlice[T any](items []T, offset, limit int) ([]T, int) {
	if offset >= len(items) {
		return []T{}, -1
	}
	end := len(items)
	next := -1
	if end-offset > limit {
		end = offset + limit
		next = end
	}
	return items[offset:end], next
}

func (s *Server) architecture(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	depth, err := strconv.Atoi(defaultString(q.Get("depth"), "2"))
	if err != nil || depth < 1 || depth > 8 {
		problem(w, 400, "depth debe estar entre 1 y 8")
		return
	}
	offset, err := number(r, "offset", 0)
	if err != nil || offset < 0 {
		problem(w, 400, "offset inválido")
		return
	}
	limit, err := number(r, "limit", 100)
	if err != nil || limit < 1 || limit > 500 {
		problem(w, 400, "limit inválido")
		return
	}
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	p, err := s.projection(r.Context(), snap, architecture.Options{Depth: depth})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	if q.Get("export") == "json" {
		write(w, 200, p)
		return
	}
	if group := q.Get("group"); group != "" {
		found := false
		for _, g := range p.Groups {
			if g.ID == group {
				found = true
				break
			}
		}
		if !found {
			problem(w, 404, "grupo desconocido")
			return
		}
		members := []architecture.Membership{}
		for _, m := range p.Memberships {
			if m.GroupID == group {
				members = append(members, m)
			}
		}
		page, next := pageSlice(members, offset, limit)
		write(w, 200, map[string]any{"memberships": page, "nextOffset": next})
		return
	}
	levels, err := number(r, "levels", 1)
	if err != nil || levels < 1 || levels > 8 {
		problem(w, 400, "levels debe estar entre 1 y 8")
		return
	}
	view, err := p.OverviewLevels(q.Get("parent"), levels)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	if id := q.Get("dependency"); id != "" {
		for _, d := range view.Dependencies {
			if d.ID == id {
				page, next := pageSlice(d.EdgeIDs, offset, limit)
				write(w, 200, map[string]any{"edgeIds": page, "nextOffset": next})
				return
			}
		}
		problem(w, 404, "dependencia desconocida")
		return
	}
	groups, ng := pageSlice(view.Groups, offset, limit)
	doffset, err := number(r, "dependencyOffset", 0)
	if err != nil || doffset < 0 {
		problem(w, 400, "dependencyOffset inválido")
		return
	}
	deps, nd := pageSlice(view.Dependencies, doffset, limit)
	// Contribution IDs have a separate paginated endpoint.
	deps = append([]architecture.Dependency{}, deps...)
	for i := range deps {
		deps[i].EdgeIDs = nil
	}
	write(w, 200, map[string]any{"projectionId": view.ProjectionID, "snapshotId": view.SnapshotID, "parent": view.Parent,
		"groups": groups, "dependencies": deps, "cycles": view.Cycles, "unclassified": view.Unclassified, "unresolved": view.Unresolved,
		"complete": view.Complete, "truncated": view.Truncated, "diagnostics": view.Diagnostics,
		"nextGroupOffset": ng, "nextDependencyOffset": nd})
}
