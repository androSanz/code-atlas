package application

import (
	"context"

	"codeatlas/internal/analyzer"
	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
	"codeatlas/internal/storage"
)

// CaptureProgress reports coarse phases. Callbacks must return promptly.
type CaptureProgress func(phase string)

func Capture(ctx context.Context, root string, options scanner.Options, store *storage.Store) (snapshot.Snapshot, error) {
	return CaptureWithProgress(ctx, root, options, store, nil)
}

func CaptureWithProgress(ctx context.Context, root string, options scanner.Options, store *storage.Store, progress CaptureProgress) (snapshot.Snapshot, error) {
	report := func(phase string) {
		if progress != nil {
			progress(phase)
		}
	}
	if err := store.ValidateFor(root); err != nil {
		return snapshot.Snapshot{}, err
	}
	report("discovering")
	inv, err := scanner.Discover(ctx, root, options)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	report("analyzing")
	g, err := analyzer.Analyze(ctx, root, inv)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	report("validating")
	snap, err := snapshot.New(root, options, inv, g)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	report("saving")
	if err := store.Save(ctx, snap); err != nil {
		return snapshot.Snapshot{}, err
	}
	return snap, nil
}
