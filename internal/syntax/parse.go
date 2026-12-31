// Package syntax owns the native Tree-sitter integration. Native objects do
// not escape this package.
package syntax

import (
	"fmt"

	tree "github.com/tree-sitter/go-tree-sitter"
	javascript "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

// Language identifies a supported Tree-sitter grammar.
type Language string

const (
	TypeScript Language = "typescript"
	TSX        Language = "tsx"
	JavaScript Language = "javascript"
	JSX        Language = "jsx"
)

// Result describes the parse without retaining native resources.
type Result struct {
	RootKind string
	HasError bool
}

func languageFor(language Language) (*tree.Language, error) {
	switch language {
	case TypeScript:
		return tree.NewLanguage(typescript.LanguageTypescript()), nil
	case TSX:
		return tree.NewLanguage(typescript.LanguageTSX()), nil
	case JavaScript, JSX:
		return tree.NewLanguage(javascript.Language()), nil
	default:
		return nil, fmt.Errorf("unsupported language %q", language)
	}
}

// Parse checks syntax using the selected grammar. Syntax errors are reported
// in Result; failures to initialize or complete parsing are returned as errors.
func Parse(language Language, source []byte) (Result, error) {
	grammar, err := languageFor(language)
	if err != nil {
		return Result{}, err
	}
	parser := tree.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar); err != nil {
		return Result{}, fmt.Errorf("set %s grammar: %w", language, err)
	}
	parsed := parser.Parse(source, nil)
	if parsed == nil {
		return Result{}, fmt.Errorf("parse %s: no syntax tree", language)
	}
	defer parsed.Close()
	root := parsed.RootNode()
	return Result{RootKind: root.Kind(), HasError: root.HasError()}, nil
}
