package usecases

import (
	"context"
	"sort"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/repositories"
)

type MonthlyCashFlow struct {
	Month   string
	Income  float64
	Expense float64
}

type MonthlyCashFlowCommand struct {
	Facade *facades.AnalyticsFacade
	Filter repositories.OperationFilter
	Result []MonthlyCashFlow
}

func (c *MonthlyCashFlowCommand) Name() string {
	return "MonthlyCashFlow"
}

func (c *MonthlyCashFlowCommand) Execute(ctx context.Context) error {
	if c.Facade == nil {
		return nil
	}

	data, err := c.Facade.MonthlyCashFlow(ctx, c.Filter)
	if err != nil {
		return err
	}

	result := make([]MonthlyCashFlow, 0, len(data))
	for month, summary := range data {
		result = append(result, MonthlyCashFlow{
			Month:   month,
			Income:  summary.Income,
			Expense: summary.Expense,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Month < result[j].Month
	})

	c.Result = result
	return nil
}
