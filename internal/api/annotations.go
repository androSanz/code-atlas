package api

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"codeatlas/internal/annotations"
	"codeatlas/internal/architecture"
	"codeatlas/internal/snapshot"
)

// Reviews are scoped to this server session. Export explicitly to retain them.
func (s *Server) projection(ctx context.Context, snap snapshot.Snapshot, opts architecture.Options) (*architecture.Projection, error) {
	p, err := architecture.Build(ctx, snap.ID, snap.Graph, opts)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	review, ok := s.reviews[snap.ID]
	s.mu.Unlock()
	if !ok {
		return p, nil
	}
	return architecture.ApplyAnnotations(ctx, p, review, snap.RootID, snap.Graph)
}
func (s *Server) getAnnotations(w http.ResponseWriter, r *http.Request) {
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	p, err := architecture.Build(r.Context(), snap.ID, snap.Graph, architecture.Options{})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	s.mu.Lock()
	review, ok := s.reviews[snap.ID]
	s.mu.Unlock()
	if !ok {
		review = annotations.Sidecar{Version: annotations.Version, RootID: snap.RootID, GraphFingerprint: p.Fingerprint, Revision: 1, Groups: []annotations.Group{}}
	}
	if r.URL.Query().Get("export") == "json" {
		w.Header().Set("Content-Disposition", `attachment; filename="codeatlas-annotations.json"`)
	}
	write(w, 200, review)
}
func (s *Server) setAnnotations(w http.ResponseWriter, r *http.Request) {
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
		problem(w, 415, "se requiere JSON")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, annotations.MaxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var review annotations.Sidecar
	if err := dec.Decode(&review); err != nil {
		problem(w, 400, "documento inválido")
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		problem(w, 400, "documento inválido")
		return
	}
	base, err := architecture.Build(r.Context(), snap.ID, snap.Graph, architecture.Options{})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	if _, err = architecture.ApplyAnnotations(r.Context(), base, review, snap.RootID, snap.Graph); err != nil {
		problem(w, 400, err.Error())
		return
	}
	s.mu.Lock()
	old, exists := s.reviews[snap.ID]
	if exists && review.Revision <= old.Revision {
		s.mu.Unlock()
		problem(w, 409, "la revisión debe ser posterior")
		return
	}
	if !exists && len(s.reviews) >= 8 {
		s.mu.Unlock()
		problem(w, 409, "límite de capturas con revisiones alcanzado")
		return
	}
	s.reviews[snap.ID] = review
	s.mu.Unlock()
	write(w, 200, review)
}
func (s *Server) reconcileAnnotations(w http.ResponseWriter, r *http.Request) {
	if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
		problem(w, 415, "se requiere JSON")
		return
	}
	snap, err := s.store.Load(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, annotations.MaxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var review annotations.Sidecar
	if err = dec.Decode(&review); err != nil {
		problem(w, 400, "documento inválido")
		return
	}
	if err = dec.Decode(&struct{}{}); err != io.EOF {
		problem(w, 400, "documento inválido")
		return
	}
	base, err := architecture.Build(r.Context(), snap.ID, snap.Graph, architecture.Options{})
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	result, err := annotations.Reconcile(review, snap.RootID, base.Fingerprint, snap.Graph)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 200, result)
}
func (s *Server) resetAnnotations(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	delete(s.reviews, r.PathValue("id"))
	s.mu.Unlock()
	write(w, 200, map[string]bool{"reset": true})
}
