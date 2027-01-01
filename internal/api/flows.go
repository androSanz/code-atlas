package api

import (
	"net/http"
	"strconv"

	"codeatlas/internal/flows"
)

func (s *Server) flow(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	depth, err := strconv.Atoi(defaultString(q.Get("depth"), "3"))
	if err != nil {
		problem(w, 400, "depth inválido")
		return
	}
	limit, err := strconv.Atoi(defaultString(q.Get("limit"), "100"))
	if err != nil {
		problem(w, 400, "limit inválido")
		return
	}
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	if q.Get("entries") == "true" {
		entries, truncated, err := flows.Entries(snap.Graph, limit)
		if err != nil {
			problem(w, 400, err.Error())
			return
		}
		write(w, 200, map[string]any{"entries": entries, "truncated": truncated})
		return
	}
	c, err := flows.Build(r.Context(), snap.Graph, q.Get("entry"), depth, limit)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 200, c)
}
