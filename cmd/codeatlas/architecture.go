package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/annotations"
	"codeatlas/internal/architecture"
	"codeatlas/internal/storage"
)

func runArchitecture(ctx context.Context, args []string, out, errOut io.Writer) int {
	f := flag.NewFlagSet("architecture", flag.ContinueOnError)
	f.SetOutput(errOut)
	dir := f.String("store", "", "Almacén local")
	depth := f.Int("depth", 2, "Profundidad estructural (1..8)")
	reviewFile := f.String("annotations", "", "Sidecar de revisiones validado")
	if err := f.Parse(args); err != nil {
		return 2
	}
	if f.NArg() != 1 || *depth < 1 || *depth > 8 {
		fmt.Fprintln(errOut, "Uso: codeatlas architecture [--store ruta] [--depth 1..8] ID")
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
	p, err := architecture.Build(ctx, snap.ID, snap.Graph, architecture.Options{Depth: *depth})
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
	return outputJSON(p, out, errOut)
}
