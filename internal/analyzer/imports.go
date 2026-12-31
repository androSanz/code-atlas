package analyzer

import (
	"strings"

	"codeatlas/internal/syntax"
)

// literal accepts simple quoted module names. Escapes that could change module
// resolution are deliberately left unresolved.
func (e *extractor) literal(n syntax.Node) string {
	text := e.text(n)
	if len(text) < 2 || len(text) > 4096 || (text[0] != '\'' && text[0] != '"') || text[len(text)-1] != text[0] {
		return ""
	}
	body := text[1 : len(text)-1]
	if strings.ContainsAny(body, "\\\r\n") {
		return ""
	}
	return body
}

func (e *extractor) importStatement(n syntax.Node, s *scope) {
	spec := e.literal(n.Field("source"))
	if clause := childKind(n, "import_require_clause"); clause.Valid() {
		spec = e.literal(clause.Field("source"))
		name := e.text(childKind(clause, "identifier"))
		if name != "" {
			s.bindings[name] = append(s.bindings[name], binding{spec: spec, imported: "default", namespace: true, requireScope: s})
		}
		e.reference(s, "IMPORTS", spec, "", spec, "require", n)
		return
	}
	e.reference(s, "IMPORTS", spec, "", spec, "module", n)
	clause := childKind(n, "import_clause")
	typeOnly := hasWordPrefix(e.prefix(n), "import", "type")
	for _, c := range clause.Children() {
		switch c.Kind() {
		case "identifier":
			name := e.text(c)
			s.bindings[name] = append(s.bindings[name], binding{spec: spec, imported: "default", typeOnly: typeOnly})
		case "namespace_import":
			name := e.text(childKind(c, "identifier"))
			s.bindings[name] = append(s.bindings[name], binding{spec: spec, namespace: true, typeOnly: typeOnly})
		case "named_imports":
			for _, item := range c.Children() {
				if item.Kind() != "import_specifier" {
					continue
				}
				imported := e.text(item.Field("name"))
				local := e.text(item.Field("alias"))
				if local == "" {
					local = imported
				}
				only := typeOnly || hasWordPrefix(e.text(item), "type")
				s.bindings[local] = append(s.bindings[local], binding{spec: spec, imported: imported, typeOnly: only})
			}
		}
	}
}

func hasWordPrefix(text string, words ...string) bool {
	for _, word := range words {
		for {
			text = strings.TrimLeft(text, " \t\r\n")
			if strings.HasPrefix(text, "/*") {
				end := strings.Index(text[2:], "*/")
				if end < 0 {
					return false
				}
				text = text[end+4:]
				continue
			}
			if strings.HasPrefix(text, "//") {
				end := strings.IndexByte(text, '\n')
				if end < 0 {
					return false
				}
				text = text[end+1:]
				continue
			}
			break
		}
		if !strings.HasPrefix(text, word) {
			return false
		}
		text = text[len(word):]
		if len(text) > 0 && ((text[0] >= 'a' && text[0] <= 'z') || (text[0] >= 'A' && text[0] <= 'Z') || (text[0] >= '0' && text[0] <= '9') || text[0] == '_' || text[0] == '$') {
			return false
		}
	}
	return true
}

func (e *extractor) requireBinding(decl, name, call syntax.Node, s *scope, export string) {
	args := call.Field("arguments").Children()
	spec := ""
	if len(args) == 1 {
		spec = e.literal(args[0])
	}
	if name.Kind() == "identifier" {
		local := e.text(name)
		e.declare(decl, s, "Variable", local, export, false)
		bindings := s.bindings[local]
		bindings[len(bindings)-1] = binding{spec: spec, imported: "default", namespace: true, requireScope: s}
		return
	}
	if name.Kind() == "object_pattern" {
		for _, item := range name.Children() {
			var local, imported string
			switch item.Kind() {
			case "shorthand_property_identifier_pattern":
				local, imported = e.text(item), e.text(item)
			case "pair_pattern":
				local, imported = e.text(item.Field("value")), e.text(item.Field("key"))
			}
			if local != "" && imported != "" {
				s.bindings[local] = append(s.bindings[local], binding{spec: spec, imported: imported, requireScope: s})
			} else {
				e.blockPattern(item, s)
			}
		}
		return
	}
	e.blockPattern(name, s)
}

func (e *extractor) exportStatement(n syntax.Node, s *scope, depth int) error {
	specNode := n.Field("source")
	spec := e.literal(specNode)
	typeOnly := hasWordPrefix(e.prefix(n), "export", "type")
	if specNode.Valid() {
		e.reference(s, "EXPORTS", spec, "", spec, "module", n)
		clause := childKind(n, "export_clause")
		if clause.Valid() {
			for _, item := range clause.Children() {
				if item.Kind() != "export_specifier" {
					continue
				}
				name := e.text(item.Field("name"))
				alias := e.text(item.Field("alias"))
				if alias == "" {
					alias = name
				}
				e.m.exports[alias] = append(e.m.exports[alias], exportTarget{spec: spec, imported: name, typeOnly: typeOnly || hasWordPrefix(e.text(item), "type")})
			}
		} else if !childKind(n, "namespace_export").Valid() && spec != "" {
			e.m.stars = append(e.m.stars, exportTarget{spec: spec, typeOnly: typeOnly})
		}
		return nil
	}
	clause := childKind(n, "export_clause")
	if clause.Valid() {
		for _, item := range clause.Children() {
			if item.Kind() != "export_specifier" {
				continue
			}
			name := e.text(item.Field("name"))
			alias := e.text(item.Field("alias"))
			if alias == "" {
				alias = name
			}
			e.m.exports[alias] = append(e.m.exports[alias], exportTarget{local: name, typeOnly: typeOnly || hasWordPrefix(e.text(item), "type")})
			mode := "export_local"
			if typeOnly || hasWordPrefix(e.text(item), "type") {
				mode = "type"
			}
			e.reference(s, "EXPORTS", name, "", "", mode, item)
		}
		return nil
	}
	mode := "named"
	if hasWordPrefix(e.prefix(n), "export", "default") {
		mode = "default"
	}
	decl := n.Field("declaration")
	if decl.Valid() {
		if decl.Kind() == "lexical_declaration" || decl.Kind() == "variable_declaration" {
			for _, c := range decl.Children() {
				if c.Kind() == "variable_declarator" {
					if err := e.walk(c, s, mode, depth+1); err != nil {
						return err
					}
				}
			}
			return nil
		}
		return e.walk(decl, s, mode, depth+1)
	}
	value := n.Field("value")
	if mode == "default" && value.Valid() {
		if value.Kind() == "identifier" {
			e.m.exports["default"] = append(e.m.exports["default"], exportTarget{local: e.text(value)})
			e.reference(s, "EXPORTS", e.text(value), "", "", "export_local", value)
			return nil
		}
		if value.Kind() == "arrow_function" || value.Kind() == "function_expression" || value.Kind() == "class" {
			kind := "Function"
			if value.Kind() == "class" {
				kind = "Class"
			}
			id := e.declare(value, s, kind, "default", "default", false)
			inner := newScope(s, "function", id, qualified(s, "default"), "")
			if kind == "Class" {
				inner.kind, inner.classID = "class", id
			}
			e.parameters(value, inner)
			return e.childrenExcept(value, inner, value.Field("name"), depth+1)
		}
	}
	return e.childrenExcept(n, s, syntax.Node{}, depth)
}

func (e *extractor) call(n syntax.Node, s *scope) {
	fn := n.Field("function")
	mode := "call"
	if n.Kind() == "new_expression" {
		fn = n.Field("constructor")
		mode = "construct"
	}
	name := e.text(fn)
	if name == "require" || name == "import" {
		args := n.Field("arguments").Children()
		spec := ""
		if len(args) == 1 {
			spec = e.literal(args[0])
		}
		kind := "dynamic_import"
		if name == "require" {
			kind = "require"
		}
		e.reference(s, "IMPORTS", spec, name, spec, kind, n)
		return
	}
	receiver := ""
	if fn.Kind() == "member_expression" {
		obj, prop := fn.Field("object"), fn.Field("property")
		receiver, name = e.text(obj), e.text(prop)
		if obj.Kind() != "identifier" && obj.Kind() != "this" {
			receiver, name = "<dynamic>", "<dynamic>"
		}
	} else if fn.Kind() != "identifier" {
		name = "<dynamic>"
	}
	e.reference(s, "CALLS", name, receiver, "", mode, n)
}

func (e *extractor) commonJSExport(n syntax.Node, s *scope, depth int) (bool, error) {
	if s.kind != "module" {
		return false, nil
	}
	left, right := n.Field("left"), n.Field("right")
	lhs := e.text(left)
	name := ""
	switch {
	case lhs == "module.exports":
		name = "default"
	case strings.HasPrefix(lhs, "exports."):
		name = strings.TrimPrefix(lhs, "exports.")
	case strings.HasPrefix(lhs, "module.exports."):
		name = strings.TrimPrefix(lhs, "module.exports.")
	}
	if name == "" || strings.ContainsAny(name, ".[]") {
		return false, nil
	}
	add := func(as string, target exportTarget) {
		target.commonJS = true
		e.m.exports[as] = append(e.m.exports[as], target)
		if target.local != "" {
			e.reference(s, "EXPORTS", target.local, "", "", "commonjs_export", n)
		} else if target.id != "" {
			e.m.edges = append(e.m.edges, fact(s.owner, target.id, "EXPORTS", "", e.m.path, right.Range(), "commonjs-export", "confirmed", "high", "Explicit CommonJS export"))
		}
	}
	if right.Kind() == "identifier" {
		add(name, exportTarget{local: e.text(right)})
	} else if lhs == "module.exports" && right.Kind() == "object" {
		for _, item := range right.Children() {
			switch item.Kind() {
			case "shorthand_property_identifier":
				add(e.text(item), exportTarget{local: e.text(item)})
			case "pair":
				key, value := item.Field("key"), item.Field("value")
				if key.Kind() == "property_identifier" && value.Kind() == "identifier" {
					add(e.text(key), exportTarget{local: e.text(value)})
				}
			}
		}
	} else if right.Kind() == "arrow_function" || right.Kind() == "function_expression" {
		id := e.declare(right, s, "Function", name, "", false)
		// An assignment to exports does not declare a local variable.
		bindings := s.bindings[name]
		s.bindings[name] = bindings[:len(bindings)-1]
		if len(s.bindings[name]) == 0 {
			delete(s.bindings, name)
		}
		add(name, exportTarget{id: id})
		inner := newScope(s, "function", id, qualified(s, name), "")
		e.parameters(right, inner)
		return true, e.childrenExcept(right, inner, right.Field("name"), depth+1)
	}
	return false, nil
}
