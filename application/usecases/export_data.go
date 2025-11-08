package usecases

import (
	"context"
	"fmt"

	"hw02_kpo/application/exporters"
)

type ExporterResolver func(format string) (exporters.Exporter, error)

type ExportDataCommand struct {
	Resolve ExporterResolver
	Format  string
	Path    string
}

func (c *ExportDataCommand) Name() string {
	return "ExportData"
}

func (c *ExportDataCommand) Execute(ctx context.Context) error {
	if c.Resolve == nil {
		return fmt.Errorf("export resolver is not configured")
	}

	exporter, err := c.Resolve(c.Format)
	if err != nil {
		return err
	}
	if exporter == nil {
		return fmt.Errorf("no exporter for format %q", c.Format)
	}

	return exporter.Export(ctx, c.Path)
}
