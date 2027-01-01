package api

import (
	"net/http"
	"strconv"

	"codeatlas/internal/architecture"
	"codeatlas/internal/graph"
	"codeatlas/internal/investigation"
)

func (s *Server) investigate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	depth, err := strconv.Atoi(defaultString(q.Get("depth"), "2"))
	if err != nil {
		problem(w, 400, "depth inválido")
		return
	}
	limit, err := strconv.Atoi(defaultString(q.Get("limit"), "100"))
	if err != nil {
		problem(w, 400, "limit inválido")
		return
	}
	probable, err := strconv.ParseBool(defaultString(q.Get("probable"), "false"))
	if err != nil {
		problem(w, 400, "probable inválido")
		return
	}
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	p, err := s.projection(r.Context(), snap, architecture.Options{})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	result, err := investigation.Run(r.Context(), snap.Graph, p, investigation.Query{Intent: defaultString(q.Get("intent"), "investigate"), Focus: q.Get("focus"), Text: q.Get("text"), Direction: graph.Direction(defaultString(q.Get("direction"), "in")), Depth: depth, Limit: limit, Probable: probable})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 200, result)
}
