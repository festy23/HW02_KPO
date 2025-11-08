package usecases

import (
	"context"
	"hw02_kpo/application/facades"
)

type ImportDataCommand struct {
	Facade *facades.DataIOFacade
	Format string
	Path   string
}

func (c *ImportDataCommand) Name() string {
	return "ImportData"
}

func (c *ImportDataCommand) Execute(ctx context.Context) error {
	if c.Facade == nil {
		return nil
	}
	return c.Facade.Import(ctx, c.Format, c.Path)
}
