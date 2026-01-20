package pipeline

import (
	"context"
)

// Stage represents a processing stage in the pipeline.
type Stage interface {
	// Name returns the stage name for logging/metrics.
	Name() string

	// Start begins processing. Should be called in a goroutine.
	Start(ctx context.Context) error

	// Stop gracefully stops the stage.
	Stop() error
}

// StageFunc is a function adapter for simple stages.
type StageFunc func(ctx context.Context) error

func (f StageFunc) Start(ctx context.Context) error {
	return f(ctx)
}

func (f StageFunc) Stop() error {
	return nil
}

func (f StageFunc) Name() string {
	return "anonymous"
}

// NamedStageFunc wraps a StageFunc with a name.
type NamedStageFunc struct {
	name string
	fn   StageFunc
}

// NewNamedStage creates a named stage from a function.
func NewNamedStage(name string, fn func(ctx context.Context) error) *NamedStageFunc {
	return &NamedStageFunc{
		name: name,
		fn:   StageFunc(fn),
	}
}

func (s *NamedStageFunc) Name() string {
	return s.name
}

func (s *NamedStageFunc) Start(ctx context.Context) error {
	return s.fn(ctx)
}

func (s *NamedStageFunc) Stop() error {
	return nil
}
