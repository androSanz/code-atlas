package analyzer

import (
	"context"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"codeatlas/internal/domain"
	"codeatlas/internal/scanner"
	"codeatlas/internal/syntax"
)

type resolver struct {
	modules        map[string]*module
	byID           map[string]*module
	nodes          map[string]domain.Node
	projects       []scanner.Project
	projectDirs    map[string]string
	workspaceNames map[string][]string
	configDirs     map[string]map[string]*scanner.Project
}

// Analyze extracts a graph from an inventory. Files are re-read and verified
// against their inventory hashes before parsing.
func Analyze(ctx context.Context, rootPath string, inv scanner.Inventory) (domain.Graph, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return domain.Graph{}, fmt.Errorf("open root: %w", err)
	}
	defer root.Close()
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: inv.Complete, Nodes: []domain.Node{}, Edges: []domain.Edge{}, Diagnostics: []domain.Diagnostic{}}
	for _, d := range inv.Diagnostics {
		g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: d.Path, Code: d.Code, Message: d.Message})
	}
	r := resolver{modules: map[string]*module{}, byID: map[string]*module{}, nodes: map[string]domain.Node{}}
	validConfigs := map[string]domain.Range{}
	for _, file := range inv.Files {
		if err := ctx.Err(); err != nil {
			return domain.Graph{}, err
		}
		data, err := scanner.ReadVerified(ctx, root, file)
		if err != nil {
			if ctx.Err() != nil {
				return domain.Graph{}, ctx.Err()
			}
			g.Complete = false
			g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: file.Path, Code: "file_changed_or_unreadable", Message: "File could not be verified against inventory"})
			continue
		}
		if file.Kind == "tsconfig" || file.Kind == "package" {
			if !utf8.Valid(data) {
				g.Complete = false
				g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: file.Path, Code: "invalid_encoding", Message: "Only UTF-8 configuration is supported"})
				continue
			}
			validConfigs[file.Path] = wholeFileRange(data)
			continue
		}
		var lang syntax.Language
		switch file.Kind {
		case "typescript":
			lang = syntax.TypeScript
		case "tsx":
			lang = syntax.TSX
		case "javascript":
			lang = syntax.JavaScript
		case "jsx":
			lang = syntax.JSX
		default:
			continue
		}
		if !utf8.Valid(data) {
			g.Complete = false
			g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: file.Path, Code: "invalid_encoding", Message: "Only UTF-8 source is supported"})
			continue
		}
		m, err := extract(ctx, file.Path, lang, data)
		if err != nil {
			if ctx.Err() != nil {
				return domain.Graph{}, ctx.Err()
			}
			g.Complete = false
			g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: file.Path, Code: "parse_failed", Message: err.Error()})
			continue
		}
		r.modules[file.Path] = m
		r.byID[m.id] = m
		for _, n := range m.nodes {
			r.nodes[n.ID] = n
		}
		if len(m.diagnostics) > 0 {
			g.Complete = false
			g.Diagnostics = append(g.Diagnostics, m.diagnostics...)
		}
	}
	for _, p := range inv.Projects {
		if _, ok := validConfigs[p.Path]; ok {
			r.projects = append(r.projects, p)
			if len(p.Extends) > 0 {
				g.Complete = false
				g.Diagnostics = append(g.Diagnostics, domain.Diagnostic{Path: p.Path, Code: "unsupported_config_inheritance", Message: "Inherited tsconfig options are not evaluated"})
			}
		}
	}
	g.Edges = append(g.Edges, r.buildProjects(validConfigs)...)
	paths := make([]string, 0, len(r.modules))
	for p := range r.modules {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return domain.Graph{}, err
		}
		m := r.modules[p]
		badSyntax := len(m.diagnostics) > 0
		for _, edge := range m.edges {
			if badSyntax {
				edge = downgrade(edge)
			}
			g.Edges = append(g.Edges, edge)
		}
		for _, ref := range m.refs {
			edge := r.resolve(m, ref)
			if len(ref.context) > 0 {
				edge.Evidence[0].Context = append([]domain.SyntaxContext{}, ref.context...)
			}
			targetModule := r.moduleForClass(edge.Target)
			if badSyntax || (targetModule != nil && len(targetModule.diagnostics) > 0) {
				edge = downgrade(edge)
			}
			g.Edges = append(g.Edges, edge)
		}
	}
	for _, n := range r.nodes {
		g.Nodes = append(g.Nodes, n)
	}
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	g.Edges = mergeEdges(g.Edges)
	sort.Slice(g.Diagnostics, func(i, j int) bool {
		if g.Diagnostics[i].Path != g.Diagnostics[j].Path {
			return g.Diagnostics[i].Path < g.Diagnostics[j].Path
		}
		return g.Diagnostics[i].Code < g.Diagnostics[j].Code
	})
	return g, nil
}

func downgrade(edge domain.Edge) domain.Edge {
	if edge.Resolution == "confirmed" {
		edge.Resolution, edge.Confidence = "probable", "medium"
		edge.Evidence[0].Basis = "inference"
		edge.Evidence[0].Reason += "; source or target has syntax or extraction errors"
		edge.ID = domain.ID("Edge", edge.Source, edge.Target, edge.Kind, edge.Reference, edge.Resolution)
	}
	return edge
}

func mergeEdges(edges []domain.Edge) []domain.Edge {
	byID := map[string]*domain.Edge{}
	for _, edge := range edges {
		if existing := byID[edge.ID]; existing != nil {
			existing.Evidence = append(existing.Evidence, edge.Evidence...)
		} else {
			copy := edge
			byID[edge.ID] = &copy
		}
	}
	out := make([]domain.Edge, 0, len(byID))
	for _, edge := range byID {
		sort.Slice(edge.Evidence, func(i, j int) bool {
			a, b := edge.Evidence[i], edge.Evidence[j]
			if a.Path != b.Path {
				return a.Path < b.Path
			}
			if a.Range.StartByte != b.Range.StartByte {
				return a.Range.StartByte < b.Range.StartByte
			}
			if a.Range.EndByte != b.Range.EndByte {
				return a.Range.EndByte < b.Range.EndByte
			}
			return a.Detector < b.Detector
		})
		out = append(out, *edge)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *resolver) resolve(m *module, ref pending) domain.Edge {
	target, status, confidence, reason := "", "unresolved", "unknown", "Reference could not be resolved statically"
	basis := "inference"
	detector := "tsjs-symbol-resolver"
	if ref.mode == "commonjs_export" {
		_, moduleShadowed := lookup(m.root, "module")
		_, exportsShadowed := lookup(m.root, "exports")
		if moduleShadowed || exportsShadowed {
			return fact(ref.source, "", ref.kind, referenceName(ref), m.path, ref.span, detector, status, confidence, "CommonJS globals are shadowed")
		}
	}
	if ref.mode == "module" || ref.mode == "require" || ref.mode == "dynamic_import" {
		detector = "tsjs-module-resolver"
		if ref.mode == "require" {
			if _, found := lookup(ref.scope, "require"); found {
				reason = "require is shadowed by a local binding"
				return fact(ref.source, "", ref.kind, referenceName(ref), m.path, ref.span, detector, status, confidence, reason)
			}
		}
		target, status, reason = r.moduleTarget(m.path, ref.spec)
		if status == "confirmed" {
			confidence, basis = "high", "syntax"
		}
	} else if ref.name != "<dynamic>" {
		var ids []string
		if ref.receiver == "this" && ref.scope.classID != "" {
			if class := r.moduleForClass(ref.scope.classID); class != nil {
				ids = class.members[ref.scope.classID][ref.name]
			}
			if len(ids) == 1 && r.nodes[ids[0]].Kind == "Method" && ref.kind == "CALLS" {
				target, status, confidence = ids[0], "probable", "medium"
				reason = "Member declared on enclosing class; runtime dispatch may differ"
			}
		} else if ref.receiver != "" {
			if b, ok := singleBinding(ref.scope, ref.receiver); ok && b.namespace && usable(b) && (!b.typeOnly || ref.mode == "type") {
				if dest := r.internalModule(m.path, b.spec); dest != nil {
					ids = r.exportIDs(dest, ref.name, ref.mode == "type", map[string]bool{})
				}
			}
		} else {
			ids = r.bindingIDs(m, ref.scope, ref.name, ref.mode == "type", map[string]bool{})
		}
		if target == "" && len(ids) == 1 && r.acceptKind(ids[0], ref.mode, ref.kind) {
			target, status, confidence, basis = ids[0], "confirmed", "high", "syntax"
			reason = "Unique static declaration in supported scope"
		} else if target == "" && len(ids) > 1 {
			reason = "Multiple candidate declarations"
		}
	}
	if status == "confirmed" && confidence == "unknown" {
		confidence = "high"
	}
	edge := fact(ref.source, target, ref.kind, referenceName(ref), m.path, ref.span, detector, status, confidence, reason)
	edge.Evidence[0].Basis = basis
	return edge
}

func referenceName(ref pending) string {
	if ref.mode == "module" || ref.mode == "require" || ref.mode == "dynamic_import" {
		if ref.spec == "" {
			return "<dynamic>"
		}
		return ref.spec
	}
	if ref.receiver != "" {
		return ref.receiver + "." + ref.name
	}
	return ref.name
}

func (r *resolver) acceptKind(id, mode, kind string) bool {
	n, ok := r.nodes[id]
	if !ok {
		return false
	}
	if kind == "CALLS" {
		if mode == "construct" {
			return n.Kind == "Class"
		}
		return n.Kind == "Function" || n.Kind == "Method"
	}
	if mode == "type" {
		return n.Kind == "Class" || n.Kind == "Interface" || n.Kind == "Type" || n.Kind == "Enum"
	}
	if mode == "heritage" {
		return n.Kind == "Class"
	}
	return true
}

func lookup(s *scope, name string) ([]binding, bool) {
	for ; s != nil; s = s.parent {
		if b, ok := s.bindings[name]; ok {
			return b, true
		}
	}
	return nil, false
}
func singleBinding(s *scope, name string) (binding, bool) {
	b, ok := lookup(s, name)
	if !ok || len(b) != 1 || b[0].blocked {
		return binding{}, false
	}
	return b[0], true
}

func usable(b binding) bool {
	if b.requireScope != nil {
		_, shadowed := lookup(b.requireScope, "require")
		return !shadowed
	}
	return true
}

func (r *resolver) bindingIDs(m *module, s *scope, name string, typeContext bool, seen map[string]bool) []string {
	bindings, ok := lookup(s, name)
	if !ok {
		return nil
	}
	for _, b := range bindings {
		if b.blocked {
			return nil
		}
	}
	var ids []string
	for _, b := range bindings {
		if b.blocked || !usable(b) || (b.typeOnly && !typeContext) {
			continue
		}
		if b.id != "" {
			ids = append(ids, b.id)
			continue
		}
		if b.spec != "" && b.imported != "" {
			if dest := r.internalModule(m.path, b.spec); dest != nil {
				ids = append(ids, r.exportIDs(dest, b.imported, typeContext, seen)...)
			}
		}
	}
	return unique(ids)
}

func unique(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func (r *resolver) exportIDs(m *module, name string, typeContext bool, seen map[string]bool) []string {
	if len(m.diagnostics) != 0 {
		return nil
	}
	key := m.path + "\x00" + name
	if seen[key] || len(seen) >= 64 {
		return nil
	}
	seen[key] = true
	defer delete(seen, key)
	var ids []string
	if targets, ok := m.exports[name]; ok {
		for _, t := range targets {
			if t.typeOnly && !typeContext {
				continue
			}
			if t.commonJS {
				_, moduleShadowed := lookup(m.root, "module")
				_, exportsShadowed := lookup(m.root, "exports")
				if moduleShadowed || exportsShadowed {
					continue
				}
			}
			if t.id != "" {
				ids = append(ids, t.id)
			} else if t.local != "" {
				ids = append(ids, r.bindingIDs(m, m.root, t.local, typeContext, seen)...)
			} else if t.spec != "" {
				if dest := r.internalModule(m.path, t.spec); dest != nil {
					ids = append(ids, r.exportIDs(dest, t.imported, typeContext, seen)...)
				}
			}
		}
	} else if name != "default" {
		for _, star := range m.stars {
			if star.typeOnly && !typeContext {
				continue
			}
			dest := r.internalModule(m.path, star.spec)
			if dest == nil {
				return nil
			}
			ids = append(ids, r.exportIDs(dest, name, typeContext, seen)...)
		}
	}
	return unique(ids)
}

func (r *resolver) moduleForClass(id string) *module {
	n, ok := r.nodes[id]
	if !ok {
		return nil
	}
	return r.modules[n.Path]
}

func (r *resolver) nearest(file, kind string) *scanner.Project {
	dir := path.Dir(file)
	for {
		if p := r.configDirs[kind][dir]; p != nil {
			return p
		}
		if dir == "." {
			return nil
		}
		dir = path.Dir(dir)
	}
}

func (r *resolver) internalModule(from, spec string) *module {
	target, status, _ := r.moduleTarget(from, spec)
	if status != "confirmed" {
		return nil
	}
	return r.byID[target]
}

func (r *resolver) moduleTarget(from, spec string) (string, string, string) {
	if spec == "" || strings.ContainsAny(spec, `\\`) || strings.HasPrefix(spec, "/") {
		return "", "unresolved", "Empty, absolute or unsupported module specifier"
	}
	var bases []string
	relative := strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../") || spec == "." || spec == ".."
	if !relative {
		for _, part := range strings.Split(spec, "/") {
			if part == "" || part == "." || part == ".." {
				return "", "unresolved", "Invalid bare module specifier"
			}
		}
		if cfg := r.nearest(from, "tsconfig"); cfg != nil && len(cfg.Extends) > 0 {
			return "", "unresolved", "Inherited configuration may affect bare module resolution"
		}
	}
	if relative {
		bases = append(bases, path.Join(path.Dir(from), spec))
	} else if cfg := r.nearest(from, "tsconfig"); cfg != nil {
		base := path.Dir(cfg.Path)
		if cfg.BaseURL != "" {
			base = path.Join(base, cfg.BaseURL)
		}
		for pattern, replacements := range cfg.Paths {
			match, ok := matchPattern(pattern, spec)
			if !ok {
				continue
			}
			for _, replacement := range replacements {
				if strings.Count(replacement, "*") > 1 {
					continue
				}
				bases = append(bases, path.Join(base, strings.Replace(replacement, "*", match, 1)))
			}
		}
		if cfg.BaseURL != "" {
			bases = append(bases, path.Join(base, spec))
		}
	}
	var matches []string
	for _, base := range bases {
		matches = append(matches, r.fileCandidates(base)...)
	}
	matches = unique(matches)
	if len(matches) == 1 {
		return r.modules[matches[0]].id, "confirmed", "Unique module path in inventory"
	}
	if len(matches) > 1 {
		return "", "unresolved", "Module path has multiple candidates"
	}
	if len(bases) > 0 && (strings.HasPrefix(spec, ".") || strings.HasPrefix(spec, "/")) {
		return "", "unresolved", "Relative module not found in inventory"
	}
	if strings.HasPrefix(spec, "node:") && len(spec) > len("node:") {
		return r.external(spec, "node:"), "confirmed", "Explicit Node.js module specifier"
	}
	name := packageName(spec)
	if len(r.workspaceNames[name]) > 0 {
		return "", "unresolved", "Local package entry points require unsupported package resolution"
	}
	if pkg := r.nearest(from, "package"); pkg != nil {
		if version, ok := pkg.Dependencies[name]; ok {
			if strings.HasPrefix(version, "workspace:") || strings.HasPrefix(version, "file:") || strings.HasPrefix(version, "link:") {
				return "", "unresolved", "Local package dependency requires unsupported package resolution"
			}
			return r.external(name, pkg.Path), "confirmed", "Import matches a declared package dependency"
		}
	}
	return "", "unresolved", "Module not found in inventory or declared dependencies"
}

func (r *resolver) external(name, scope string) string {
	id := domain.ID("ExternalDependency", scope, name)
	r.nodes[id] = domain.Node{ID: id, Kind: "ExternalDependency", Name: name, QualifiedName: name}
	return id
}

func packageName(spec string) string {
	parts := strings.Split(spec, "/")
	if strings.HasPrefix(spec, "@") && len(parts) >= 2 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

func matchPattern(pattern, value string) (string, bool) {
	if strings.Count(pattern, "*") == 0 {
		return "", pattern == value
	}
	if strings.Count(pattern, "*") != 1 {
		return "", false
	}
	parts := strings.SplitN(pattern, "*", 2)
	if !strings.HasPrefix(value, parts[0]) || !strings.HasSuffix(value, parts[1]) || len(value) < len(parts[0])+len(parts[1]) {
		return "", false
	}
	return value[len(parts[0]) : len(value)-len(parts[1])], true
}

func (r *resolver) fileCandidates(base string) []string {
	base = path.Clean(base)
	if base == ".." || strings.HasPrefix(base, "../") || strings.HasPrefix(base, "/") {
		return nil
	}
	ext := path.Ext(base)
	var candidates []string
	if ext == ".js" || ext == ".mjs" || ext == ".cjs" {
		if _, ok := r.modules[base]; ok {
			candidates = append(candidates, base)
		}
		stem := strings.TrimSuffix(base, ext)
		suffixes := map[string][]string{".js": {".ts", ".tsx"}, ".mjs": {".mts"}, ".cjs": {".cts"}}
		for _, suffix := range suffixes[ext] {
			if _, ok := r.modules[stem+suffix]; ok {
				candidates = append(candidates, stem+suffix)
			}
		}
		return candidates
	}
	if _, ok := r.modules[base]; ok {
		return []string{base}
	}
	if ext != "" {
		return nil
	}
	exts := []string{".ts", ".tsx", ".d.ts", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"}
	for _, suffix := range exts {
		if _, ok := r.modules[base+suffix]; ok {
			candidates = append(candidates, base+suffix)
		}
	}
	if len(candidates) != 0 {
		return candidates
	}
	for _, suffix := range exts {
		p := path.Join(base, "index"+suffix)
		if _, ok := r.modules[p]; ok {
			candidates = append(candidates, p)
		}
	}
	return candidates
}
