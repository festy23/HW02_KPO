package usecases

import (
	"context"
	"fmt"

	"hw02_kpo/application/importers"
)

type ImporterResolver func(format string) (importers.Importer, error)

type ImportDataCommand struct {
	Resolve ImporterResolver
	Format  string
	Path    string
}

func (c *ImportDataCommand) Name() string {
	return "ImportData"
}

func (c *ImportDataCommand) Execute(ctx context.Context) error {
	if c.Resolve == nil {
		return fmt.Errorf("import resolver is not configured")
	}

	importer, err := c.Resolve(c.Format)
	if err != nil {
		return err
	}
	if importer == nil {
		return fmt.Errorf("no importer for format %q", c.Format)
	}

	return importer.Import(ctx, c.Path)
}
