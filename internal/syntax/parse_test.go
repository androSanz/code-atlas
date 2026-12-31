package syntax

import "testing"

func TestGrammars(t *testing.T) {
	for _, tc := range []struct {
		language Language
		source   string
	}{
		{TypeScript, "interface Item { id: number }"},
		{TSX, "const view = <div>{value}</div>;"},
		{JavaScript, "export const value = 1;"},
		{JSX, "const view = <span>Hello</span>;"},
	} {
		t.Run(string(tc.language), func(t *testing.T) {
			result, err := Parse(tc.language, []byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			if result.RootKind != "program" || result.HasError {
				t.Fatalf("unexpected parse result: %+v", result)
			}
		})
	}
}

func TestInvalidSyntax(t *testing.T) {
	result, err := Parse(TypeScript, []byte("const = ;"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.HasError {
		t.Fatal("expected syntax errors")
	}
}

func TestUnsupportedLanguage(t *testing.T) {
	if _, err := Parse(Language("unknown"), nil); err == nil {
		t.Fatal("expected unsupported language error")
	}
}
