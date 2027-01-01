package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/analyzer"
	"codeatlas/internal/scanner"
)

type stringList []string

func (s *stringList) String() string { return fmt.Sprint([]string(*s)) }
func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func runScan(ctx context.Context, command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	config := flags.String("config", "", "Archivo JSON local de opciones")
	maxFiles := flags.Int("max-files", 0, "Máximo de archivos elegibles")
	maxBytes := flags.Int64("max-file-bytes", 0, "Tamaño máximo por archivo en bytes")
	var exclude stringList
	flags.Var(&exclude, "exclude", "Nombre de directorio a excluir (repetible)")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Uso: codeatlas %s [opciones] <directorio>\n", command)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	var opts scanner.Options
	if *config != "" {
		var err error
		opts, err = scanner.LoadOptions(*config)
		if err != nil {
			fmt.Fprintln(stderr, "Configuración:", err)
			return 2
		}
	}
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "max-files":
			opts.MaxFiles = *maxFiles
		case "max-file-bytes":
			opts.MaxFileBytes = *maxBytes
		}
	})
	opts.ExcludeDirs = append(opts.ExcludeDirs, exclude...)
	if err := opts.Validate(); err != nil {
		fmt.Fprintln(stderr, "Opciones:", err)
		return 2
	}
	inventory, err := scanner.Discover(ctx, flags.Arg(0), opts)
	if err != nil {
		fmt.Fprintln(stderr, "Análisis:", err)
		return 1
	}
	var result any = inventory
	complete := inventory.Complete
	if command == "analyze" {
		graph, err := analyzer.Analyze(ctx, flags.Arg(0), inventory)
		if err != nil {
			fmt.Fprintln(stderr, "Análisis:", err)
			return 1
		}
		result, complete = graph, graph.Complete
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(stderr, "Salida:", err)
		return 1
	}
	if !complete {
		return 3
	}
	return 0
}
