package commands

import (
	"context"
	"fmt"
	"sort"

	"hw02_kpo/application/usecases"
)

type Factory func() usecases.Command

type Registry struct {
	factories map[string]Factory
	recorder  usecases.MetricsRecorder
}

func NewRegistry(recorder usecases.MetricsRecorder) *Registry {
	if recorder == nil {
		recorder = usecases.StdoutMetricsRecorder{}
	}

	return &Registry{
		factories: make(map[string]Factory),
		recorder:  recorder,
	}
}

func (r *Registry) Register(name string, factory Factory) error {
	if name == "" {
		return fmt.Errorf("command name is required")
	}
	if factory == nil {
		return fmt.Errorf("factory for %s is nil", name)
	}
	if _, exists := r.factories[name]; exists {
		return fmt.Errorf("command %s already registered", name)
	}

	r.factories[name] = factory
	return nil
}

func (r *Registry) MustRegister(name string, factory Factory) {
	if err := r.Register(name, factory); err != nil {
		panic(err)
	}
}

func (r *Registry) Invoke(ctx context.Context, name string, configure func(usecases.Command) error) error {
	factory, ok := r.factories[name]
	if !ok {
		return fmt.Errorf("command %s is not registered", name)
	}

	command := factory()
	if configure != nil {
		if err := configure(command); err != nil {
			return err
		}
	}

	timed := usecases.NewTimedCommand(command, r.recorder)
	return timed.Execute(ctx)
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}

	sort.Strings(names)
	return names
}
