package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type UpdateCategoryCommand struct {
	Facade       *facades.CategoryFacade
	ID           uuid.UUID
	Type         facades.OperationType
	CategoryName string
	Result       *facades.Category
}

func (c *UpdateCategoryCommand) Name() string {
	return "UpdateCategory"
}

func (c *UpdateCategoryCommand) Execute(ctx context.Context) error {
	category, err := c.Facade.UpdateCategory(ctx, c.ID, c.Type, c.CategoryName)
	if err != nil {
		return err
	}

	c.Result = category
	return nil
}
