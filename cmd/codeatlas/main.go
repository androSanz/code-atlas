// Command codeatlas is the local entry point for CodeAtlas.
package main

import (
	"fmt"
	"io"
	"os"

	"codeatlas/internal/syntax"
)

var version = "dev"

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h")) {
		fmt.Fprintln(stdout, "CodeAtlas — analizador local de dependencias")
		fmt.Fprintln(stdout, "Uso: codeatlas [help | version | doctor]")
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if len(args) == 1 && args[0] == "doctor" {
		checks := []struct {
			language syntax.Language
			source   string
		}{
			{syntax.TypeScript, "interface Item { id: number }"},
			{syntax.TSX, "const view = <div />;"},
			{syntax.JavaScript, "export const value = 1;"},
			{syntax.JSX, "const view = <span />;"},
		}
		for _, check := range checks {
			result, err := syntax.Parse(check.language, []byte(check.source))
			if err != nil || result.HasError {
				fmt.Fprintf(stderr, "%s: fallo de Tree-sitter (%v)\n", check.language, err)
				return 1
			}
			fmt.Fprintf(stdout, "%s: OK\n", check.language)
		}
		return 0
	}
	fmt.Fprintln(stderr, "Comando desconocido. Usa codeatlas help.")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
