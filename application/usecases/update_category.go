package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type UpdateCategoryCommand struct {
	Facade       *facades.CategoryFacade
	ID           uuid.UUID
	Type         enums.OperationType
	CategoryName string
	Result       *entities.Category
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
