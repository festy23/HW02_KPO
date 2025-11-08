package usecases

import (
	"context"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
)

type ListCategoriesCommand struct {
	Facade *facades.CategoryFacade
	Result []*entities.Category
}

func (c *ListCategoriesCommand) Name() string {
	return "ListCategories"
}

func (c *ListCategoriesCommand) Execute(ctx context.Context) error {
	categories, err := c.Facade.ListCategories(ctx)
	if err != nil {
		return err
	}

	c.Result = categories
	return nil
}
