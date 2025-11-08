package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type CreateCategoryCommand struct {
	Facade       *facades.CategoryFacade
	ID           uuid.UUID
	Type         facades.OperationType
	CategoryName string
	Result       *facades.Category
}

func (c *CreateCategoryCommand) Name() string {
	return "CreateCategory"
}

func (c *CreateCategoryCommand) Execute(ctx context.Context) error {
	category, err := c.Facade.CreateCategory(ctx, c.ID, c.Type, c.CategoryName)
	if err != nil {
		return err
	}

	c.Result = category
	return nil
}
