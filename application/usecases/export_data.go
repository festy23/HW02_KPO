package usecases

import (
	"context"
	"hw02_kpo/application/facades"
)

type ExportDataCommand struct {
	Facade *facades.DataIOFacade
	Format string
	Path   string
}

func (c *ExportDataCommand) Name() string {
	return "ExportData"
}

func (c *ExportDataCommand) Execute(ctx context.Context) error {
	if c.Facade == nil {
		return nil
	}
	return c.Facade.Export(ctx, c.Format, c.Path)
}
