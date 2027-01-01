package syntax

import (
	"context"
	"fmt"

	tree "github.com/tree-sitter/go-tree-sitter"

	"codeatlas/internal/domain"
)

// Node is valid only during the WithTree callback. It never owns native memory.
type Node struct{ raw *tree.Node }

func (n Node) Valid() bool { return n.raw != nil }
func (n Node) Kind() string {
	if !n.Valid() {
		return ""
	}
	return n.raw.Kind()
}
func (n Node) Missing() bool { return n.Valid() && n.raw.IsMissing() }
func (n Node) Field(name string) Node {
	if !n.Valid() {
		return Node{}
	}
	return Node{n.raw.ChildByFieldName(name)}
}
func (n Node) Range() domain.Range {
	if !n.Valid() {
		return domain.Range{}
	}
	a, b := n.raw.StartPosition(), n.raw.EndPosition()
	return domain.Range{
		StartByte: int(n.raw.StartByte()), EndByte: int(n.raw.EndByte()),
		StartLine: int(a.Row) + 1, StartColumn: int(a.Column) + 1,
		EndLine: int(b.Row) + 1, EndColumn: int(b.Column) + 1,
	}
}
func (n Node) Children() []Node {
	if !n.Valid() {
		return nil
	}
	cursor := n.raw.Walk()
	defer cursor.Close()
	children := n.raw.NamedChildren(cursor)
	out := make([]Node, len(children))
	for i := range children {
		out[i] = Node{&children[i]}
	}
	return out
}

// WithTree parses source and releases all native resources after visit returns.
// Parsing is bounded by the caller's file-size limit. Cancellation is checked
// before and after the native parse.
func WithTree(ctx context.Context, language Language, source []byte, visit func(Node, bool) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	grammar, err := languageFor(language)
	if err != nil {
		return err
	}
	parser := tree.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar); err != nil {
		return fmt.Errorf("set %s grammar: %w", language, err)
	}
	parsed := parser.Parse(source, nil)
	if parsed == nil {
		return fmt.Errorf("parse %s: no syntax tree", language)
	}
	defer parsed.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	root := parsed.RootNode()
	return visit(Node{root}, root.HasError())
}
