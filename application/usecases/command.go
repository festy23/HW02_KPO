package usecases

import (
	"context"
	"log"
	"time"
)

type Command interface {
	Name() string
	Execute(ctx context.Context) error
}

type MetricsRecorder interface {
	Record(commandName string, duration time.Duration)
}

type TimedCommand struct {
	inner    Command
	recorder MetricsRecorder
}

func NewTimedCommand(inner Command, recorder MetricsRecorder) Command {
	if recorder == nil {
		recorder = StdoutMetricsRecorder{}
	}

	return &TimedCommand{
		inner:    inner,
		recorder: recorder,
	}
}

func (c *TimedCommand) Name() string {
	return c.inner.Name()
}

func (c *TimedCommand) Execute(ctx context.Context) error {
	start := time.Now()
	err := c.inner.Execute(ctx)
	c.recorder.Record(c.inner.Name(), time.Since(start))
	return err
}

type StdoutMetricsRecorder struct{}

func (StdoutMetricsRecorder) Record(commandName string, duration time.Duration) {
	log.Printf("command %s finished in %s", commandName, duration)
}
