package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/annotations"
	"codeatlas/internal/architecture"
	"codeatlas/internal/graph"
	"codeatlas/internal/investigation"
	"codeatlas/internal/storage"
)

func runInvestigate(ctx context.Context, args []string, out, errOut io.Writer) int {
	f := flag.NewFlagSet("investigate", flag.ContinueOnError)
	f.SetOutput(errOut)
	storePath := f.String("store", "", "Almacén local")
	intent := f.String("intent", "investigate", "locate, understand, investigate o impact")
	focus := f.String("focus", "", "ID de símbolo")
	text := f.String("text", "", "Texto a buscar")
	direction := f.String("direction", "in", "in, out o both")
	depth := f.Int("depth", 2, "Profundidad")
	limit := f.Int("limit", 100, "Máximo de resultados")
	probable := f.Bool("probable", false, "Incluir relaciones probables")
	reviewFile := f.String("annotations", "", "Sidecar de revisiones validado")
	if err := f.Parse(args); err != nil {
		return 2
	}
	if f.NArg() != 1 {
		fmt.Fprintln(errOut, "Uso: codeatlas investigate [opciones] ID")
		return 2
	}
	store, err := storage.Open(*storePath)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	snap, err := store.Load(f.Arg(0))
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	p, err := architecture.Build(ctx, snap.ID, snap.Graph, architecture.Options{})
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if *reviewFile != "" {
		review, readErr := annotations.Read(*reviewFile)
		if readErr != nil {
			fmt.Fprintln(errOut, readErr)
			return 1
		}
		p, err = architecture.ApplyAnnotations(ctx, p, review, snap.RootID, snap.Graph)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
	}
	result, err := investigation.Run(ctx, snap.Graph, p, investigation.Query{Intent: *intent, Focus: *focus, Text: *text, Direction: graph.Direction(*direction), Depth: *depth, Limit: *limit, Probable: *probable})
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	return outputJSON(result, out, errOut)
}
