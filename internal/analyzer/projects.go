package analyzer

import (
	"bytes"
	"path"
	"sort"
	"strings"

	"codeatlas/internal/domain"
	"codeatlas/internal/scanner"
)

func wholeFileRange(data []byte) domain.Range {
	lines := bytes.Count(data, []byte{'\n'})
	last := bytes.LastIndexByte(data, '\n')
	return domain.Range{
		EndByte: len(data), StartLine: 1, StartColumn: 1,
		EndLine: lines + 1, EndColumn: len(data) - last,
	}
}

// buildProjects models directory-based project membership and declared
// configuration dependencies without evaluating package managers or tsc.
func (r *resolver) buildProjects(ranges map[string]domain.Range) []domain.Edge {
	r.projectDirs = map[string]string{}
	r.workspaceNames = map[string][]string{}
	r.configDirs = map[string]map[string]*scanner.Project{"package": {}, "tsconfig": {}}
	markers := map[string]scanner.Project{}
	configProjects := map[string]string{}
	for i := range r.projects {
		p := r.projects[i]
		if p.Kind != "package" && path.Base(p.Path) != "tsconfig.json" {
			continue
		}
		dir := path.Dir(p.Path)
		r.configDirs[p.Kind][dir] = &r.projects[i]
		old, ok := markers[dir]
		if !ok || p.Kind == "package" || old.Kind != "package" {
			markers[dir] = p
		}
	}
	dirs := make([]string, 0, len(markers))
	for dir := range markers {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		p := markers[dir]
		id := domain.ID("Project", dir)
		name := p.Name
		if name == "" {
			name = path.Base(dir)
			if dir == "." {
				name = "root"
			}
		}
		span := ranges[p.Path]
		r.nodes[id] = domain.Node{ID: id, Kind: "Project", Name: name, QualifiedName: dir, Path: p.Path, Range: &span}
		r.projectDirs[dir] = id
		if p.Kind == "package" && p.Name != "" {
			r.workspaceNames[p.Name] = append(r.workspaceNames[p.Name], id)
		}
	}
	for _, p := range r.projects {
		if p.Kind == "tsconfig" && path.Base(p.Path) == "tsconfig.json" {
			configProjects[p.Path] = r.projectDirs[path.Dir(p.Path)]
		}
	}
	var edges []domain.Edge
	for _, m := range r.modules {
		dir := path.Dir(m.path)
		for {
			if id := r.projectDirs[dir]; id != "" {
				edge := fact(id, m.fileID, "CONTAINS", "", m.path, *m.nodes[0].Range, "project-membership", "probable", "medium", "Nearest enclosing project directory")
				edge.Evidence[0].Basis = "inference"
				edges = append(edges, edge)
				break
			}
			if dir == "." {
				break
			}
			dir = path.Dir(dir)
		}
	}
	for _, p := range r.projects {
		dir := path.Dir(p.Path)
		source := r.projectDirs[dir]
		if source == "" {
			continue
		}
		span := ranges[p.Path]
		if p.Kind == "tsconfig" && path.Base(p.Path) == "tsconfig.json" {
			for _, ref := range p.References {
				dest := path.Clean(path.Join(dir, ref))
				if !strings.HasSuffix(dest, ".json") {
					dest = path.Join(dest, "tsconfig.json")
				}
				target := configProjects[dest]
				if ref == "" || strings.HasPrefix(ref, "/") || strings.Contains(ref, `\`) {
					target = ""
				}
				status, confidence, reason := "confirmed", "high", "Explicit project reference to a discovered directory"
				if target == "" {
					status, confidence, reason = "unresolved", "unknown", "Referenced project was not discovered"
				}
				edges = append(edges, fact(source, target, "PROJECT_REFERENCES", ref, p.Path, span, "tsconfig-project-reference", status, confidence, reason))
			}
		}
		if p.Kind != "package" {
			continue
		}
		names := make([]string, 0, len(p.Dependencies))
		for name := range p.Dependencies {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			version := p.Dependencies[name]
			target, status, confidence, reason := "", "confirmed", "high", "Declared package dependency"
			if candidates := r.workspaceNames[name]; len(candidates) == 1 {
				target, status, confidence, reason = candidates[0], "probable", "medium", "Dependency name matches a local project"
			} else if len(candidates) > 1 || strings.HasPrefix(version, "workspace:") || strings.HasPrefix(version, "file:") || strings.HasPrefix(version, "link:") {
				status, confidence, reason = "unresolved", "unknown", "Local package reference cannot be resolved uniquely"
			} else {
				target = r.external(name, p.Path)
			}
			edge := fact(source, target, "DEPENDS_ON", name, p.Path, span, "package-dependency", status, confidence, reason)
			if status != "confirmed" {
				edge.Evidence[0].Basis = "inference"
			}
			edges = append(edges, edge)
		}
	}
	return edges
}
