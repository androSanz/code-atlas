// Command codeatlas is the local entry point for CodeAtlas.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"codeatlas/internal/syntax"
)

var version = "dev"

func run(args []string, stdout, stderr io.Writer) int {
	return runContext(context.Background(), args, stdout, stderr)
}

func runContext(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "annotations" {
		return runAnnotations(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "flow" {
		return runFlow(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "investigate" {
		return runInvestigate(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "architecture" {
		return runArchitecture(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "diff" || args[0] == "export") {
		return runExchange(args[0], args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "serve" {
		return runServe(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "snapshot" {
		return runSnapshot(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "query" || args[0] == "cycles" || args[0] == "search" || args[0] == "inspect") {
		return runGraphCommand(args[0], args[1:], stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "scan" || args[0] == "analyze") {
		return runScan(ctx, args[0], args[1:], stdout, stderr)
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h")) {
		fmt.Fprintln(stdout, "CodeAtlas — analizador local de dependencias")
		fmt.Fprintln(stdout, "Uso: codeatlas [help | version | doctor | scan | analyze | snapshot | query | cycles | search | inspect | serve | diff | export | architecture | investigate | flow | annotations]")
		fmt.Fprintln(stdout, "Análisis: codeatlas analyze [opciones] <directorio>")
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := runContext(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
