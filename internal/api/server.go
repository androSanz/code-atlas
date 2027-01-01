// Package api exposes the local explorer over a restricted loopback HTTP API.
package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"codeatlas/internal/annotations"
	"codeatlas/internal/graph"
	"codeatlas/internal/storage"
	"codeatlas/internal/webassets"
)

type Server struct {
	host, token string
	store       *storage.Store
	scans       *scans
	mux         *http.ServeMux
	mu          sync.Mutex
	cache       map[string]*graph.Index
	order       []string
	reviews     map[string]annotations.Sidecar
}

// New requires the exact IPv4 loopback listener address, including its port.
func New(host string, store *storage.Store) (*Server, error) {
	h, p, err := net.SplitHostPort(host)
	if err != nil || h != "127.0.0.1" {
		return nil, fmt.Errorf("se requiere una dirección 127.0.0.1:puerto")
	}
	port, err := strconv.Atoi(p)
	if err != nil || port < 1 || port > 65535 || store == nil {
		return nil, fmt.Errorf("puerto o almacén inválido")
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, err
	}
	s := &Server{host: host, token: hex.EncodeToString(key[:]), store: store, scans: newScans(store), mux: http.NewServeMux(), cache: map[string]*graph.Index{}, reviews: map[string]annotations.Sidecar{}}
	s.routes()
	return s, nil
}

func (s *Server) Close() { s.scans.close() }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if r.Host != s.host {
		problem(w, http.StatusForbidden, "host no autorizado")
		return
	}
	origin := r.Header.Get("Origin")
	if origin != "" && origin != "http://"+s.host {
		problem(w, http.StatusForbidden, "origen no autorizado")
		return
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		problem(w, http.StatusForbidden, "sitio no autorizado")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if origin == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CodeAtlas-Token")), []byte(s.token)) != 1 {
			problem(w, http.StatusForbidden, "sesión no autorizada")
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]string{"error": msg})
}

func (s *Server) routes() {
	// Modern resources are built locally and embedded with the classic explorer.
	s.mux.HandleFunc("GET /modern/", s.modernAsset)
	s.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(webassets.Files, "files/index.html")
		if err != nil {
			problem(w, 500, "recurso no disponible")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, strings.ReplaceAll(string(data), "__SESSION_TOKEN__", s.token))
	})
	for path, typ := range map[string]string{"/diagram.js": "text/javascript; charset=utf-8", "/graph-adapter.js": "text/javascript; charset=utf-8", "/app.js": "text/javascript; charset=utf-8", "/style.css": "text/css; charset=utf-8"} {
		s.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			data, err := fs.ReadFile(webassets.Files, "files"+path)
			if err != nil {
				problem(w, 500, "recurso no disponible")
				return
			}
			w.Header().Set("Content-Type", typ)
			_, _ = w.Write(data)
		})
	}
	s.mux.HandleFunc("POST /api/v1/scans", s.startScan)
	s.mux.HandleFunc("GET /api/v1/scans/{id}", s.scanStatus)
	s.mux.HandleFunc("POST /api/v1/scans/{id}/cancel", s.cancelScan)
	s.mux.HandleFunc("GET /api/v1/snapshots", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.store.List()
		if err != nil {
			problem(w, 500, err.Error())
			return
		}
		write(w, 200, list)
	})
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}", func(w http.ResponseWriter, r *http.Request) {
		snap, err := s.store.Load(r.PathValue("id"))
		if err != nil {
			problem(w, 404, "snapshot no disponible")
			return
		}
		write(w, 200, map[string]any{"id": snap.ID, "rootPath": snap.RootPath, "complete": snap.Graph.Complete, "diagnostics": snap.Graph.Diagnostics})
	})
	s.mux.HandleFunc("GET /api/v1/diff", s.compareSnapshots)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/export", s.exportSnapshot)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/architecture", s.architecture)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/annotations", s.getAnnotations)
	s.mux.HandleFunc("POST /api/v1/snapshots/{id}/annotations", s.setAnnotations)
	s.mux.HandleFunc("POST /api/v1/snapshots/{id}/annotations/reset", s.resetAnnotations)
	s.mux.HandleFunc("POST /api/v1/snapshots/{id}/annotations/reconcile", s.reconcileAnnotations)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/investigation", s.investigate)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/flow", s.flow)
	s.mux.HandleFunc("GET /api/v1/snapshots/{id}/{operation}", s.graphQuery)
}

// modernAsset serves only embedded build output. The session token is inserted
// into the application document, never into static assets.
func (s *Server) modernAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/modern/")
	if name == "licenses.txt" {
		data, err := fs.ReadFile(webassets.Files, "files/frontend-licenses.txt")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(data)
		return
	}
	if name == "" {
		name = "index.html"
	}
	if !fs.ValidPath(name) || (name != "index.html" && name != "prototype.html" && !strings.HasPrefix(name, "assets/")) {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(webassets.Files, "files/modern/"+name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if name == "index.html" {
		data = []byte(strings.ReplaceAll(string(data), "__SESSION_TOKEN__", s.token))
	}
	typ := mime.TypeByExtension(filepath.Ext(name))
	if typ == "" {
		typ = "application/octet-stream"
	}
	w.Header().Set("Content-Type", typ)
	_, _ = w.Write(data)
}

func (s *Server) startScan(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		problem(w, 415, "se requiere JSON")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var body struct {
		Root string `json:"root"`
	}
	if err := dec.Decode(&body); err != nil || body.Root == "" || len(body.Root) > 4096 {
		problem(w, 400, "raíz inválida")
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		problem(w, 400, "JSON inválido")
		return
	}
	// Require an explicit absolute path to avoid scanning the server working directory.
	if !filepath.IsAbs(body.Root) {
		problem(w, 400, "se requiere una ruta absoluta")
		return
	}
	job, err := s.scans.start(body.Root)
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 202, job)
}

func (s *Server) scanStatus(w http.ResponseWriter, r *http.Request) { s.scanResult(w, r, false) }
func (s *Server) cancelScan(w http.ResponseWriter, r *http.Request) { s.scanResult(w, r, true) }
func (s *Server) scanResult(w http.ResponseWriter, r *http.Request, cancel bool) {
	job, ok := s.scans.get(r.PathValue("id"), cancel)
	if !ok {
		problem(w, 404, "análisis desconocido")
		return
	}
	write(w, 200, job)
}

func (s *Server) index(id string) (*graph.Index, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if idx, ok := s.cache[id]; ok {
		return idx, nil
	}
	snap, err := s.store.Load(id)
	if err != nil {
		return nil, err
	}
	idx, err := graph.New(snap.Graph)
	if err != nil {
		return nil, err
	}
	if len(s.order) == 4 {
		delete(s.cache, s.order[0])
		s.order = s.order[1:]
	}
	s.cache[id] = idx
	s.order = append(s.order, id)
	return idx, nil
}

func number(r *http.Request, key string, fallback int) (int, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s inválido", key)
	}
	return n, nil
}

func (s *Server) graphQuery(w http.ResponseWriter, r *http.Request) {
	idx, err := s.index(r.PathValue("id"))
	if err != nil {
		problem(w, 404, "snapshot no disponible")
		return
	}
	q := r.URL.Query()
	var result any
	switch r.PathValue("operation") {
	case "nodes":
		offset, e := number(r, "offset", 0)
		if e != nil {
			err = e
			break
		}
		limit, e := number(r, "limit", 50)
		if e != nil {
			err = e
			break
		}
		result, err = idx.SearchKind(q.Get("query"), q.Get("kind"), offset, limit)
	case "node":
		n, ok := idx.Node(q.Get("id"))
		if !ok {
			problem(w, 404, "nodo desconocido")
			return
		}
		result = n
	case "edge":
		e, ok := idx.Edge(q.Get("id"))
		if !ok {
			problem(w, 404, "relación desconocida")
			return
		}
		result = e
	case "neighbors":
		offset, e := number(r, "offset", 0)
		if e != nil {
			err = e
			break
		}
		limit, e := number(r, "limit", 50)
		if e != nil {
			err = e
			break
		}
		direction := q.Get("direction")
		if direction == "" {
			direction = "both"
		}
		result, err = idx.Neighbors(q.Get("node"), graph.Direction(direction), q["kind"], q.Get("resolution"), offset, limit)
	case "impact":
		depth, e := number(r, "depth", 2)
		if e != nil {
			err = e
			break
		}
		limit, e := number(r, "limit", 100)
		if e != nil {
			err = e
			break
		}
		probable, e := strconv.ParseBool(defaultString(q.Get("probable"), "false"))
		if e != nil {
			err = e
			break
		}
		direction := defaultString(q.Get("direction"), "in")
		result, err = idx.Impact(q.Get("node"), graph.Direction(direction), depth, limit, graph.Filter{Kinds: q["kind"], IncludeProbable: probable})
	case "cycles":
		probable, e := strconv.ParseBool(defaultString(q.Get("probable"), "false"))
		if e != nil {
			err = e
			break
		}
		offset, e := number(r, "offset", 0)
		if e != nil {
			err = e
			break
		}
		limit, e := number(r, "limit", 50)
		if e != nil || limit < 1 || limit > 100 {
			err = fmt.Errorf("limit debe estar entre 1 y 100")
			break
		}
		cycles, e := idx.Cycles(graph.Filter{Kinds: q["kind"], IncludeProbable: probable})
		if e != nil {
			err = e
			break
		}
		total := len(cycles)
		next := -1
		page := []graph.Cycle{}
		if offset < total {
			end := total
			if total-offset > limit {
				end = offset + limit
				next = end
			}
			page = cycles[offset:end]
		}
		result = map[string]any{"cycles": page, "total": total, "nextOffset": next}
	default:
		problem(w, 404, "operación desconocida")
		return
	}
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	write(w, 200, result)
}

func defaultString(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
