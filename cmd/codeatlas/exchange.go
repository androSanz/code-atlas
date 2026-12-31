package main

import (
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/diff"
	"codeatlas/internal/exporter"
	"codeatlas/internal/storage"
)

func runExchange(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("store", "", "Directorio local de snapshots")
	var format, output string
	var allow bool
	if command == "export" {
		flags.StringVar(&format, "format", "json", "json, graphml, dot o mermaid")
		flags.StringVar(&output, "output", "", "Archivo nuevo fuera del proyecto; por defecto stdout")
	} else {
		flags.BoolVar(&allow, "allow-different-roots", false, "Asociar explícitamente raíces distintas")
	}
	if code := parseFlags(flags, args); code >= 0 {
		return code
	}
	want := 1
	if command == "diff" {
		want = 2
	}
	if flags.NArg() != want || (command == "export" && !exporter.ValidFormat(format)) {
		fmt.Fprintln(stderr, "Argumentos o formato inválidos")
		return 2
	}
	store, err := storage.Open(*dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	before, err := store.Load(flags.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "Snapshot:", err)
		return 1
	}
	if command == "diff" {
		after, err := store.Load(flags.Arg(1))
		if err != nil {
			fmt.Fprintln(stderr, "Snapshot:", err)
			return 1
		}
		result, err := diff.Compare(before, after, allow)
		if err != nil {
			fmt.Fprintln(stderr, "Comparación:", err)
			return 2
		}
		return outputJSON(result, stdout, stderr)
	}
	if output == "" {
		err = exporter.Write(stdout, before, format)
	} else {
		err = exporter.WriteFile(output, before, format)
	}
	if err != nil {
		fmt.Fprintln(stderr, "Exportación:", err)
		return 1
	}
	return 0
}
