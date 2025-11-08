package usecases

import (
	"context"

	"hw02_kpo/application/facades"
)

type ListCategoriesCommand struct {
	Facade *facades.CategoryFacade
	Result []facades.Category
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
