package api

import (
	"fmt"
	"mime"
	"net/http"
	"strconv"

	"codeatlas/internal/diff"
	"codeatlas/internal/exporter"
)

func (s *Server) compareSnapshots(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	offset, err := number(r, "offset", 0)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	limit, err := number(r, "limit", 50)
	if err != nil || limit < 1 || limit > 500 {
		problem(w, 400, "limit debe estar entre 1 y 500")
		return
	}
	allow, err := strconv.ParseBool(defaultString(q.Get("allowDifferentRoots"), "false"))
	if err != nil {
		problem(w, 400, "allowDifferentRoots inválido")
		return
	}
	before, err := s.store.Load(q.Get("before"))
	if err != nil {
		problem(w, 404, "snapshot anterior no disponible")
		return
	}
	after, err := s.store.Load(q.Get("after"))
	if err != nil {
		problem(w, 404, "snapshot posterior no disponible")
		return
	}
	c, err := diff.Compare(before, after, allow)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	page, err := diff.Paginate(c, offset, limit)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 200, page)
}

func (s *Server) exportSnapshot(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	if !exporter.ValidFormat(format) {
		problem(w, 400, "formato desconocido")
		return
	}
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	types := map[string]string{"json": "application/json", "graphml": "application/graphml+xml", "dot": "text/vnd.graphviz; charset=utf-8", "mermaid": "text/plain; charset=utf-8"}
	ext := format
	if format == "mermaid" {
		ext = "mmd"
	}
	w.Header().Set("Content-Type", types[format])
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fmt.Sprintf("codeatlas-%s.%s", snap.ID, ext)}))
	// Load already validated the snapshot. A disconnected client may interrupt writing.
	_ = exporter.Write(w, snap, format)
}
