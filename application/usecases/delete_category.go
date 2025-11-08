package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type DeleteCategoryCommand struct {
	Facade  *facades.CategoryFacade
	ID      uuid.UUID
	Deleted bool
}

func (c *DeleteCategoryCommand) Name() string {
	return "DeleteCategory"
}

func (c *DeleteCategoryCommand) Execute(ctx context.Context) error {
	if err := c.Facade.DeleteCategory(ctx, c.ID); err != nil {
		return err
	}

	c.Deleted = true
	return nil
}
