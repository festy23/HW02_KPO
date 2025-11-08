package usecases

import (
	"context"
	"sort"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/repositories"
)

type CategorySpending struct {
	ID     uuid.UUID
	Name   string
	Amount float64
}

type SpendingByCategoryCommand struct {
	Analytics  *facades.AnalyticsFacade
	Categories *facades.CategoryFacade
	Filter     repositories.OperationFilter
	Result     []CategorySpending
}

func (c *SpendingByCategoryCommand) Name() string {
	return "SpendingByCategory"
}

func (c *SpendingByCategoryCommand) Execute(ctx context.Context) error {
	if c.Analytics == nil {
		return nil
	}

	data, err := c.Analytics.SpendingByCategory(ctx, c.Filter)
	if err != nil {
		return err
	}

	result := make([]CategorySpending, 0, len(data))
	for id, amount := range data {
		spending := CategorySpending{
			ID:     id,
			Amount: amount,
		}

		if c.Categories != nil {
			if category, err := c.Categories.GetCategory(ctx, id); err == nil && category != nil {
				spending.Name = category.Name
			}
		}

		result = append(result, spending)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Amount == result[j].Amount {
			return result[i].Name < result[j].Name
		}
		return result[i].Amount > result[j].Amount
	})

	c.Result = result
	return nil
}
