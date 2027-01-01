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

func runAnnotations(ctx context.Context, args []string, out, errOut io.Writer) int {
	f := flag.NewFlagSet("annotations", flag.ContinueOnError)
	f.SetOutput(errOut)
	storePath := f.String("store", "", "Almacén")
	input := f.String("input", "", "Documento lateral para validar")
	output := f.String("output", "", "Nuevo archivo externo para exportar")
	reconcile := f.Bool("reconcile", false, "Proponer revisión para la captura actual")
	if err := f.Parse(args); err != nil {
		return 2
	}
	if f.NArg() != 1 {
		fmt.Fprintln(errOut, "Uso: codeatlas annotations [--input archivo] [--output nuevo] ID")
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
	s := annotations.Sidecar{Version: annotations.Version, RootID: snap.RootID, GraphFingerprint: p.Fingerprint, Revision: 1, Groups: []annotations.Group{}}
	if *input != "" {
		s, err = annotations.Read(*input)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	if *reconcile {
		if *input == "" {
			fmt.Fprintln(errOut, "--reconcile requiere --input")
			return 2
		}
		result, err := annotations.Reconcile(s, snap.RootID, p.Fingerprint, snap.Graph)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		if *output != "" {
			if err = annotations.Write(*output, snap.RootPath, result.Sidecar); err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
		}
		return outputJSON(result, out, errOut)
	}
	if err = s.Validate(snap.RootID, p.Fingerprint, snap.Graph); err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if *output != "" {
		if err = annotations.Write(*output, snap.RootPath, s); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	}
	return outputJSON(s, out, errOut)
}
