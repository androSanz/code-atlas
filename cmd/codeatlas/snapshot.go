package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"codeatlas/internal/application"
	"codeatlas/internal/graph"
	"codeatlas/internal/scanner"
	"codeatlas/internal/storage"
)

func outputJSON(value any, stdout, stderr io.Writer) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		fmt.Fprintln(stderr, "Salida:", err)
		return 1
	}
	return 0
}

func parseFlags(flags *flag.FlagSet, args []string) int {
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	return -1
}

func runSnapshot(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Uso: codeatlas snapshot <save|list|show> [opciones] [argumentos]")
		return 2
	}
	command := args[0]
	if command != "save" && command != "list" && command != "show" {
		fmt.Fprintln(stderr, "Comando snapshot desconocido")
		return 2
	}
	flags := flag.NewFlagSet("snapshot "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("store", "", "Directorio local de snapshots")
	var config string
	if command == "save" {
		flags.StringVar(&config, "config", "", "Archivo JSON local de opciones")
	}
	if code := parseFlags(flags, args[1:]); code >= 0 {
		return code
	}
	expected := 1
	if command == "list" {
		expected = 0
	}
	if flags.NArg() != expected {
		fmt.Fprintln(stderr, "Cantidad de argumentos inválida")
		return 2
	}
	store, err := storage.Open(*dir)
	if err != nil {
		fmt.Fprintln(stderr, "Almacén:", err)
		return 1
	}
	switch command {
	case "save":
		var options scanner.Options
		if config != "" {
			options, err = scanner.LoadOptions(config)
			if err != nil {
				fmt.Fprintln(stderr, "Configuración:", err)
				return 2
			}
		}
		snap, err := application.Capture(ctx, flags.Arg(0), options, store)
		if err != nil {
			fmt.Fprintln(stderr, "Snapshot:", err)
			return 1
		}
		code := outputJSON(storage.Summary{ID: snap.ID, CreatedAt: snap.CreatedAt, RootID: snap.RootID, RootPath: snap.RootPath, Complete: snap.Graph.Complete, NodeCount: len(snap.Graph.Nodes), EdgeCount: len(snap.Graph.Edges)}, stdout, stderr)
		if code != 0 {
			return code
		}
		if !snap.Graph.Complete {
			return 3
		}
		return 0
	case "list":
		list, err := store.List()
		if err != nil {
			fmt.Fprintln(stderr, "Almacén:", err)
			return 1
		}
		if code := outputJSON(list, stdout, stderr); code != 0 {
			return code
		}
		if len(list.Issues) > 0 {
			return 3
		}
		return 0
	default:
		snap, err := store.Load(flags.Arg(0))
		if err != nil {
			fmt.Fprintln(stderr, "Snapshot:", err)
			return 1
		}
		return outputJSON(snap, stdout, stderr)
	}
}

func runGraphCommand(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("store", "", "Directorio local de snapshots")
	var kinds stringList
	var probable bool
	var direction string
	var depth, limit, offset int
	switch command {
	case "query", "cycles":
		flags.Var(&kinds, "kind", "Tipo de relación (repetible)")
		flags.BoolVar(&probable, "probable", false, "Incluir relaciones probables")
	}
	if command == "query" {
		flags.StringVar(&direction, "direction", "in", "Dirección in, out o both")
		flags.IntVar(&depth, "depth", 2, "Profundidad máxima")
		flags.IntVar(&limit, "limit", 100, "Máximo de nodos")
	}
	if command == "search" {
		flags.IntVar(&limit, "limit", 50, "Máximo de resultados")
		flags.IntVar(&offset, "offset", 0, "Desplazamiento")
	}
	if code := parseFlags(flags, args); code >= 0 {
		return code
	}
	expected := 2
	if command == "cycles" {
		expected = 1
	}
	if flags.NArg() != expected {
		fmt.Fprintln(stderr, "Argumentos esperados: snapshot-id y, para query/search, nodo o texto")
		return 2
	}
	store, err := storage.Open(*dir)
	if err != nil {
		fmt.Fprintln(stderr, "Almacén:", err)
		return 1
	}
	snap, err := store.Load(flags.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "Snapshot:", err)
		return 1
	}
	index, err := graph.New(snap.Graph)
	if err != nil {
		fmt.Fprintln(stderr, "Grafo:", err)
		return 1
	}
	var result any
	switch command {
	case "query":
		result, err = index.Impact(flags.Arg(1), graph.Direction(direction), depth, limit, graph.Filter{Kinds: kinds, IncludeProbable: probable})
	case "cycles":
		result, err = index.Cycles(graph.Filter{Kinds: kinds, IncludeProbable: probable})
	case "search":
		result, err = index.Search(flags.Arg(1), offset, limit)
	case "inspect":
		if node, ok := index.Node(flags.Arg(1)); ok {
			result = node
		} else if edge, ok := index.Edge(flags.Arg(1)); ok {
			result = edge
		} else {
			err = fmt.Errorf("identificador de nodo o relación desconocido")
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "Consulta:", err)
		return 2
	}
	return outputJSON(result, stdout, stderr)
}
