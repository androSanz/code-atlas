// Package analyzer extracts and resolves structural facts without executing code.
package analyzer

import (
	"context"
	"strconv"
	"strings"

	"codeatlas/internal/domain"
	"codeatlas/internal/syntax"
)

type scope struct {
	parent                          *scope
	kind, owner, qualified, classID string
	bindings                        map[string][]binding
}

type binding struct {
	id, spec, imported           string
	namespace, typeOnly, blocked bool
	requireScope                 *scope
}

type exportTarget struct {
	local, spec, imported string
	typeOnly              bool
	id                    string
	commonJS              bool
}

type pending struct {
	context                            []domain.SyntaxContext
	source, kind, name, receiver, spec string
	scope                              *scope
	span                               domain.Range
	mode                               string
}

type module struct {
	path        string
	language    syntax.Language
	id, fileID  string
	root        *scope
	exports     map[string][]exportTarget
	stars       []exportTarget
	members     map[string]map[string][]string
	nodes       []domain.Node
	edges       []domain.Edge
	refs        []pending
	diagnostics []domain.Diagnostic
	ordinals    map[string]int
	writes      []write
}

type write struct {
	scope *scope
	name  string
}

func newScope(parent *scope, kind, owner, qualified, classID string) *scope {
	return &scope{parent: parent, kind: kind, owner: owner, qualified: qualified, classID: classID, bindings: map[string][]binding{}}
}

type controlScope struct {
	owner   string
	context domain.SyntaxContext
}
type extractor struct {
	controls []controlScope
	ctx      context.Context
	source   []byte
	m        *module
	steps    int
}

func extract(ctx context.Context, file string, lang syntax.Language, source []byte) (*module, error) {
	m := &module{path: file, language: lang, exports: map[string][]exportTarget{}, members: map[string]map[string][]string{}, ordinals: map[string]int{}}
	m.fileID = domain.ID("File", file)
	m.id = domain.ID("Module", file)
	err := syntax.WithTree(ctx, lang, source, func(root syntax.Node, hasError bool) error {
		span := root.Range()
		m.nodes = append(m.nodes,
			domain.Node{ID: m.fileID, Kind: "File", Name: basename(file), QualifiedName: file, Language: string(lang), Path: file, Range: &span},
			domain.Node{ID: m.id, Kind: "Module", Name: file, QualifiedName: file, Language: string(lang), Path: file, Range: &span})
		m.edges = append(m.edges, fact(m.fileID, m.id, "CONTAINS", "", file, span, "syntax-structure", "confirmed", "high", "File contains module"))
		if hasError {
			m.diagnostics = append(m.diagnostics, domain.Diagnostic{Path: file, Code: "syntax_error", Message: "Syntax errors detected; facts from this file are downgraded"})
		}
		m.root = newScope(nil, "module", m.id, "", "")
		e := extractor{ctx: ctx, source: source, m: m}
		if err := e.walk(root, m.root, "", 0); err != nil {
			return err
		}
		// A reassigned binding can no longer be treated as a unique static target.
		for _, w := range m.writes {
			if bindings, ok := lookup(w.scope, w.name); ok {
				for i := range bindings {
					bindings[i].blocked = true
				}
			}
		}
		_, moduleShadowed := lookup(m.root, "module")
		_, exportsShadowed := lookup(m.root, "exports")
		if moduleShadowed || exportsShadowed {
			for i := range m.edges {
				edge := &m.edges[i]
				if edge.Evidence[0].Detector != "commonjs-export" {
					continue
				}
				edge.Target, edge.Resolution, edge.Confidence = "", "unresolved", "unknown"
				edge.Evidence[0].Basis, edge.Evidence[0].Reason = "inference", "CommonJS globals are shadowed"
				edge.ID = domain.ID("Edge", edge.Source, edge.Target, edge.Kind, edge.Reference, edge.Resolution)
			}
		}
		return nil
	})
	return m, err
}

func basename(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

func (e *extractor) text(n syntax.Node) string {
	r := n.Range()
	if !n.Valid() || r.StartByte < 0 || r.EndByte > len(e.source) || r.EndByte < r.StartByte {
		return ""
	}
	return string(e.source[r.StartByte:r.EndByte])
}

func (e *extractor) prefix(n syntax.Node) string {
	if !n.Valid() {
		return ""
	}
	r := n.Range()
	if r.StartByte < 0 || r.StartByte > len(e.source) {
		return ""
	}
	end := min(r.EndByte, r.StartByte+256, len(e.source))
	return string(e.source[r.StartByte:end])
}

func same(a, b syntax.Node) bool {
	return a.Valid() && b.Valid() && a.Range().StartByte == b.Range().StartByte && a.Range().EndByte == b.Range().EndByte
}

func childKind(n syntax.Node, kind string) syntax.Node {
	for _, c := range n.Children() {
		if c.Kind() == kind {
			return c
		}
	}
	return syntax.Node{}
}

func fact(source, target, kind, ref, file string, span domain.Range, detector, resolution, confidence, reason string) domain.Edge {
	return domain.Edge{
		ID:     domain.ID("Edge", source, target, kind, ref, resolution),
		Source: source, Target: target, Kind: kind, Reference: ref, Resolution: resolution, Confidence: confidence,
		Evidence: []domain.Evidence{{Path: file, Range: span, Detector: detector, RuleVersion: "1", Basis: "syntax", Reason: reason}},
	}
}

func (e *extractor) declare(n syntax.Node, s *scope, kind, name, export string, member bool) string {
	if name == "" {
		return ""
	}
	qualified := name
	if s.qualified != "" {
		qualified = s.qualified + "." + name
	}
	key := kind + "\x00" + qualified
	ordinal := e.m.ordinals[key]
	e.m.ordinals[key]++
	id := domain.ID(kind, e.m.path, qualified, strconv.Itoa(ordinal))
	r := n.Range()
	e.m.nodes = append(e.m.nodes, domain.Node{ID: id, Kind: kind, Name: name, QualifiedName: qualified, Language: string(e.m.language), Path: e.m.path, Range: &r})
	e.m.edges = append(e.m.edges, fact(s.owner, id, "CONTAINS", "", e.m.path, r, "syntax-structure", "confirmed", "high", "Declaration containment"))
	if member && s.classID != "" {
		if e.m.members[s.classID] == nil {
			e.m.members[s.classID] = map[string][]string{}
		}
		e.m.members[s.classID][name] = append(e.m.members[s.classID][name], id)
	} else {
		s.bindings[name] = append(s.bindings[name], binding{id: id})
	}
	if export != "" {
		as := name
		if export == "default" {
			as = "default"
		}
		e.m.exports[as] = append(e.m.exports[as], exportTarget{local: name})
		mode := "export_local"
		if kind == "Interface" || kind == "Type" {
			mode = "type"
		}
		e.reference(e.m.root, "EXPORTS", name, "", "", mode, n)
	}
	return id
}

func (e *extractor) reference(s *scope, kind, name, receiver, spec, mode string, n syntax.Node) {
	if len(name) > 256 {
		name = "<dynamic>"
	}
	contexts := []domain.SyntaxContext{}
	if kind == "CALLS" {
		for _, control := range e.controls {
			if control.owner == s.owner {
				contexts = append(contexts, control.context)
			}
		}
	}
	e.m.refs = append(e.m.refs, pending{source: s.owner, kind: kind, name: name, receiver: receiver, spec: spec, scope: s, span: n.Range(), mode: mode, context: contexts})
}

func (e *extractor) walk(n syntax.Node, s *scope, export string, depth int) error {
	if !n.Valid() {
		return nil
	}
	e.steps++
	if e.steps%256 == 0 {
		if err := e.ctx.Err(); err != nil {
			return err
		}
	}
	if depth > 512 {
		e.m.diagnostics = append(e.m.diagnostics, domain.Diagnostic{Path: e.m.path, Code: "depth_limit", Message: "Syntax nesting exceeds extraction limit"})
		return nil
	}
	kind := n.Kind()
	// Record lexical branches around calls. Conditions themselves are traversed
	// without the branch annotation. Nested function owners do not inherit it.
	if kind == "if_statement" || kind == "ternary_expression" {
		consequence, alternative := n.Field("consequence"), n.Field("alternative")
		for _, child := range n.Children() {
			label := ""
			if consequence.Valid() && same(child, consequence) {
				label = "then"
			}
			if alternative.Valid() && same(child, alternative) {
				label = "else"
			}
			if label != "" {
				e.controls = append(e.controls, controlScope{s.owner, domain.SyntaxContext{Kind: label, Range: child.Range()}})
			}
			err := e.walk(child, s, "", depth+1)
			if label != "" {
				e.controls = e.controls[:len(e.controls)-1]
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	if kind == "switch_case" || kind == "switch_default" || kind == "catch_clause" || kind == "await_expression" {
		e.controls = append(e.controls, controlScope{s.owner, domain.SyntaxContext{Kind: kind, Range: n.Range()}})
		defer func() { e.controls = e.controls[:len(e.controls)-1] }()
	}
	switch kind {
	case "comment", "string", "template_string", "regex", "ERROR":
		// Template substitutions are visited separately below.
		if kind != "template_string" {
			return nil
		}
		for _, c := range n.Children() {
			if c.Kind() == "template_substitution" {
				if err := e.walk(c, s, "", depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	case "import_statement":
		e.importStatement(n, s)
		return nil
	case "export_statement":
		return e.exportStatement(n, s, depth)
	case "class_declaration", "abstract_class_declaration", "interface_declaration", "class":
		nameNode := n.Field("name")
		name := e.text(nameNode)
		if name == "" && export == "default" {
			name = "default"
		}
		nodeKind := "Class"
		if kind == "interface_declaration" {
			nodeKind = "Interface"
		}
		id := e.declare(n, s, nodeKind, name, export, false)
		if id == "" {
			return nil
		}
		inner := newScope(s, "class", id, qualified(s, name), id)
		if kind == "class" && export == "" && name != "" {
			removeLastBinding(s, name)
			inner.bindings[name] = []binding{{id: id}}
		}
		return e.childrenExcept(n, inner, nameNode, depth)
	case "function_declaration", "generator_function_declaration", "function_expression", "generator_function":
		nameNode := n.Field("name")
		name := e.text(nameNode)
		if name == "" && export == "default" {
			name = "default"
		}
		id := e.declare(n, s, "Function", name, export, false)
		if id == "" {
			// Anonymous callbacks have their own scope and dynamic this.
			id = s.owner
		}
		inner := newScope(s, "function", id, qualified(s, name), "")
		if (kind == "function_expression" || kind == "generator_function") && name != "" && export == "" {
			removeLastBinding(s, name)
			inner.bindings[name] = []binding{{id: id}}
		}
		e.parameters(n, inner)
		return e.childrenExcept(n, inner, nameNode, depth)
	case "method_definition", "method_signature", "abstract_method_signature":
		nameNode := n.Field("name")
		name := e.text(nameNode)
		id := e.declare(n, s, "Method", name, "", true)
		if id == "" {
			return nil
		}
		inner := newScope(s, "function", id, qualified(s, name), s.classID)
		e.parameters(n, inner)
		return e.childrenExcept(n, inner, nameNode, depth)
	case "public_field_definition", "property_signature", "field_definition":
		nameNode := n.Field("name")
		if !nameNode.Valid() {
			nameNode = n.Field("property")
		}
		e.declare(n, s, "Property", e.text(nameNode), "", true)
		return e.childrenExcept(n, s, nameNode, depth)
	case "variable_declarator":
		nameNode, value := n.Field("name"), n.Field("value")
		name := e.text(nameNode)
		if nameNode.Kind() == "identifier" && value.Kind() == "class" {
			id := e.declare(n, s, "Class", name, export, false)
			inner := newScope(s, "class", id, qualified(s, name), id)
			if local := value.Field("name"); local.Valid() {
				inner.bindings[e.text(local)] = []binding{{id: id}}
			}
			return e.childrenExcept(value, inner, value.Field("name"), depth+1)
		}
		if value.Kind() == "call_expression" && e.text(value.Field("function")) == "require" {
			e.requireBinding(n, nameNode, value, s, export)
			return e.childrenExcept(n, s, nameNode, depth)
		}
		if nameNode.Kind() == "identifier" && (value.Kind() == "arrow_function" || value.Kind() == "function_expression") {
			id := e.declare(n, s, "Function", name, export, false)
			classID := ""
			if value.Kind() == "arrow_function" {
				classID = s.classID
			}
			inner := newScope(s, "function", id, qualified(s, name), classID)
			if local := value.Field("name"); local.Valid() {
				inner.bindings[e.text(local)] = []binding{{id: id}}
			}
			e.parameters(value, inner)
			return e.childrenExcept(value, inner, syntax.Node{}, depth+1)
		}
		if nameNode.Kind() == "identifier" {
			e.declare(n, s, "Variable", name, export, false)
			if value.Kind() == "identifier" {
				e.reference(s, "REFERENCES", e.text(value), "", "", "value", value)
			}
		} else {
			e.blockPattern(nameNode, s)
		}
		return e.childrenExcept(n, s, nameNode, depth)
	case "type_alias_declaration", "enum_declaration":
		nameNode := n.Field("name")
		nodeKind := "Type"
		if kind == "enum_declaration" {
			nodeKind = "Enum"
		}
		e.declare(n, s, nodeKind, e.text(nameNode), export, false)
		return e.childrenExcept(n, s, nameNode, depth)
	case "arrow_function":
		inner := newScope(s, "function", s.owner, s.qualified, s.classID)
		e.parameters(n, inner)
		return e.childrenExcept(n, inner, n.Field("parameter"), depth)
	case "statement_block":
		inner := newScope(s, "block", s.owner, s.qualified, s.classID)
		return e.childrenExcept(n, inner, syntax.Node{}, depth)
	case "call_expression", "new_expression":
		e.call(n, s)
	case "return_statement", "arguments", "binary_expression":
		for _, c := range n.Children() {
			if c.Kind() == "identifier" {
				e.reference(s, "REFERENCES", e.text(c), "", "", "value", c)
			}
		}
	case "assignment_expression":
		handled, err := e.commonJSExport(n, s, depth)
		if handled || err != nil {
			return err
		}
		if left := n.Field("left"); left.Kind() == "identifier" {
			e.m.writes = append(e.m.writes, write{s, e.text(left)})
		}
	case "augmented_assignment_expression", "update_expression":
		left := n.Field("left")
		if !left.Valid() {
			left = n.Field("argument")
		}
		if left.Kind() == "identifier" {
			e.m.writes = append(e.m.writes, write{s, e.text(left)})
		}
	case "variable_declaration":
		// var is function-scoped. Block the outer binding when its declaration
		// occurs in a nested block, where lexical extraction would miss hoisting.
		if s.kind == "block" {
			outer := s.parent
			for outer != nil && outer.kind != "function" && outer.kind != "module" {
				outer = outer.parent
			}
			if outer != nil {
				for _, c := range n.Children() {
					if c.Kind() == "variable_declarator" {
						e.blockPattern(c.Field("name"), outer)
					}
				}
			}
		}
	case "implements_clause", "extends_type_clause":
		rel := "IMPLEMENTS"
		if kind == "extends_type_clause" {
			rel = "EXTENDS"
		}
		for _, c := range n.Children() {
			if c.Kind() == "type_identifier" || c.Kind() == "generic_type" || c.Kind() == "nested_type_identifier" {
				e.typeReference(s, rel, c, "type")
			}
		}
	case "extends_clause":
		v := n.Field("value")
		e.typeReference(s, "EXTENDS", v, "heritage")
	case "nested_type_identifier":
		e.typeReference(s, "REFERENCES", n, "type")
		return nil
	case "type_identifier":
		e.reference(s, "REFERENCES", e.text(n), "", "", "type", n)
	}
	// Declaration names and heritage clauses are handled explicitly above.
	return e.childrenExcept(n, s, syntax.Node{}, depth)
}

func (e *extractor) typeReference(s *scope, kind string, n syntax.Node, mode string) {
	name := n
	if n.Kind() == "generic_type" {
		name = n.Field("name")
	}
	switch name.Kind() {
	case "nested_type_identifier":
		e.reference(s, kind, e.text(name.Field("name")), e.text(name.Field("module")), "", mode, n)
	case "member_expression":
		e.reference(s, kind, e.text(name.Field("property")), e.text(name.Field("object")), "", mode, n)
	default:
		e.reference(s, kind, e.text(name), "", "", mode, n)
	}
}

func qualified(s *scope, name string) string {
	if name == "" {
		return s.qualified
	}
	if s.qualified == "" {
		return name
	}
	return s.qualified + "." + name
}

func removeLastBinding(s *scope, name string) {
	bindings := s.bindings[name]
	if len(bindings) == 0 {
		return
	}
	s.bindings[name] = bindings[:len(bindings)-1]
	if len(s.bindings[name]) == 0 {
		delete(s.bindings, name)
	}
}

func (e *extractor) childrenExcept(n syntax.Node, s *scope, skip syntax.Node, depth int) error {
	for _, c := range n.Children() {
		if same(c, skip) {
			continue
		}
		if err := e.walk(c, s, "", depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (e *extractor) parameters(n syntax.Node, s *scope) {
	params := n.Field("parameters")
	if params.Valid() {
		for _, p := range params.Children() {
			name := p.Field("pattern")
			if !name.Valid() {
				name = p.Field("name")
			}
			if name.Valid() {
				e.blockPattern(name, s)
			} else if p.Kind() == "identifier" {
				e.blockPattern(p, s)
			}
		}
	}
	if p := n.Field("parameter"); p.Valid() {
		e.blockPattern(p, s)
	}
}

func (e *extractor) blockPattern(n syntax.Node, s *scope) {
	if !n.Valid() {
		return
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := e.text(n)
		s.bindings[name] = append(s.bindings[name], binding{blocked: true})
	case "pair_pattern":
		e.blockPattern(n.Field("value"), s)
	case "assignment_pattern", "object_assignment_pattern":
		e.blockPattern(n.Field("left"), s)
	default:
		for _, c := range n.Children() {
			e.blockPattern(c, s)
		}
	}
}
