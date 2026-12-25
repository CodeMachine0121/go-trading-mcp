package main

import (
	"context"
	_ "embed"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	databaseImage     = "postgres:17-alpine"
	databaseUser      = "postgres"
	databaseWaitLimit = time.Minute
)

// seedSQL fills a migrated database with made-up market data. The dates and the formula are fixed, so that every
// recording sees the same candles.
//
//go:embed seed.sql
var seedSQL string

// throwawayDatabase is a PostgreSQL container of this run only.
type throwawayDatabase struct {
	container string
	port      string
}

// newThrowawayDatabase returns once the database takes connections.
func newThrowawayDatabase(ctx context.Context) (*throwawayDatabase, error) {
	output, err := exec.CommandContext(ctx, "docker", "run", "--detach", "--rm", "--publish", "127.0.0.1::5432",
		"--env", "POSTGRES_HOST_AUTH_METHOD=trust", databaseImage).Output()
	if err != nil {
		return nil, fmt.Errorf("start %s with Docker: %w", databaseImage, err)
	}
	database := &throwawayDatabase{container: strings.TrimSpace(string(output))}

	deadline := time.Now().Add(databaseWaitLimit)
	// Over TCP: while the image sets itself up, its server only listens on the socket and will stop once more.
	for exec.CommandContext(ctx, "docker", "exec", database.container, "pg_isready", "--host", "127.0.0.1").Run() != nil {
		if time.Now().After(deadline) || ctx.Err() != nil {
			_ = database.Remove()
			return nil, fmt.Errorf("the database was not ready within %s", databaseWaitLimit)
		}
		time.Sleep(200 * time.Millisecond)
	}
	address, err := exec.CommandContext(ctx, "docker", "port", database.container, "5432/tcp").Output()
	if err != nil {
		_ = database.Remove()
		return nil, fmt.Errorf("find the port of the database: %w", err)
	}
	_, database.port, _ = strings.Cut(strings.TrimSpace(string(address)), ":")

	return database, nil
}

// Execute runs the statements in one transaction.
func (d *throwawayDatabase) Execute(ctx context.Context, statements string) error {
	command := exec.CommandContext(ctx, "docker", "exec", "--interactive", d.container,
		"psql", "--username", databaseUser, "--quiet", "--single-transaction", "--set", "ON_ERROR_STOP=1")
	command.Stdin = strings.NewReader(statements)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("psql: %w: %s", err, output)
	}

	return nil
}

// Environment is how the trading service finds this database.
func (d *throwawayDatabase) Environment() []string {
	return []string{
		"POSTGRES_HOST=127.0.0.1", "POSTGRES_PORT=" + d.port, "POSTGRES_USER=" + databaseUser,
		"POSTGRES_PASSWORD=unused", "POSTGRES_DATABASE=postgres", "POSTGRES_SSL_MODE=disable",
	}
}

// Remove takes no context: the container has to go also after an interrupt.
func (d *throwawayDatabase) Remove() error {
	if output, err := exec.Command("docker", "rm", "--force", "--volumes", d.container).CombinedOutput(); err != nil {
		return fmt.Errorf("remove the database container %s: %w: %s", d.container, err, output)
	}

	return nil
}
