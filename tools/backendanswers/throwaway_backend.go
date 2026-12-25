package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// throwawayBackend is the trading service of one commit with a database of its own, both of this run only.
type throwawayBackend struct {
	workFolder string
	program    *backendProgram
	// database is nil until Start made it.
	database *throwawayDatabase
}

// newThrowawayBackend takes a folder for the run. Remove has to be called, also when Start fails.
func newThrowawayBackend() (*throwawayBackend, error) {
	workFolder, err := os.MkdirTemp("", "backendanswers-")
	if err != nil {
		return nil, err
	}

	return &throwawayBackend{workFolder: workFolder, program: newBackendProgram(workFolder)}, nil
}

// Start returns once the trading service of the commit is healthy and its database is filled with candles.
func (b *throwawayBackend) Start(ctx context.Context, checkout, commit string) error {
	if err := b.program.Build(ctx, checkout, commit); err != nil {
		return err
	}
	database, err := newThrowawayDatabase(ctx)
	if err != nil {
		return err
	}
	b.database = database
	if err := b.program.Migrate(ctx, database); err != nil {
		return err
	}
	if err := database.Execute(ctx, seedSQL); err != nil {
		return fmt.Errorf("seed the database: %w", err)
	}

	return b.program.Start(ctx, withBackgroundJobs)
}

// Remove leaves nothing of the run behind.
func (b *throwawayBackend) Remove() error {
	err := b.program.Stop()
	if b.database != nil {
		err = errors.Join(err, b.database.Remove())
	}

	return errors.Join(err, os.RemoveAll(b.workFolder))
}
