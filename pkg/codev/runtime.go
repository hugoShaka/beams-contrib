package codev

import (
	"context"
	"time"
)

type Instance struct {
	Name    string
	Running bool
	Runtime string
	Created time.Time
}

type Runtime interface {
	// Name returns the runtime name.
	Name() string
	// New creates a new codev and starts it.
	New(ctx context.Context, authServer, name, token, image string) (Instance, error)
	// List returns the existing codevs, running or not.
	List(ctx context.Context) ([]Instance, error)
	// Start a stopped codev. No effect on an already started one.
	Start(ctx context.Context, instance Instance) (Instance, error)
	// Stop a running codev. No effect on an already stopped one.
	Stop(ctx context.Context, instance Instance) (Instance, error)
	// Remove a codev, even if running.
	Remove(ctx context.Context, instance Instance) error
	// Build installs Teleport from authServer on top of source and tags the result as target.
	Build(ctx context.Context, authServer, source, target string) error
}
