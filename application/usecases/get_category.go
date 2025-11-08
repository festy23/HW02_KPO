package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
)

type GetCategoryCommand struct {
	Facade *facades.CategoryFacade
	ID     uuid.UUID
	Result *entities.Category
}

func (c *GetCategoryCommand) Name() string {
	return "GetCategory"
}

func (c *GetCategoryCommand) Execute(ctx context.Context) error {
	category, err := c.Facade.GetCategory(ctx, c.ID)
	if err != nil {
		return err
	}

	c.Result = category
	return nil
}
