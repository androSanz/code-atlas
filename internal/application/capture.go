// Package application coordinates local CodeAtlas use cases.
package application

import (
	"context"

	"codeatlas/internal/analyzer"
	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
	"codeatlas/internal/storage"
)

// Capture discovers, analyzes and persists a snapshot outside the project.
func Capture(ctx context.Context, root string, options scanner.Options, store *storage.Store) (snapshot.Snapshot, error) {
	if err := store.ValidateFor(root); err != nil {
		return snapshot.Snapshot{}, err
	}
	inv, err := scanner.Discover(ctx, root, options)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	g, err := analyzer.Analyze(ctx, root, inv)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	snap, err := snapshot.New(root, options, inv, g)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	if err := store.Save(ctx, snap); err != nil {
		return snapshot.Snapshot{}, err
	}
	return snap, nil
}
