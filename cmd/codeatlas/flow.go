package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/flows"
	"codeatlas/internal/storage"
)

func runFlow(ctx context.Context, args []string, out, errOut io.Writer) int {
	f := flag.NewFlagSet("flow", flag.ContinueOnError)
	f.SetOutput(errOut)
	dir := f.String("store", "", "Almacén local")
	entry := f.String("entry", "", "ID de entrada candidata")
	depth := f.Int("depth", 3, "Profundidad 0..20")
	limit := f.Int("limit", 100, "Límite 1..1000")
	if err := f.Parse(args); err != nil {
		return 2
	}
	if f.NArg() != 1 || *entry == "" {
		fmt.Fprintln(errOut, "Uso: codeatlas flow --entry ID_NODO [opciones] ID_CAPTURA")
		return 2
	}
	store, err := storage.Open(*dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	snap, err := store.Load(f.Arg(0))
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	result, err := flows.Build(ctx, snap.Graph, *entry, *depth, *limit)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	return outputJSON(result, out, errOut)
}
