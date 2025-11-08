package usecases

import (
	"context"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/repositories"
)

type CalculateCashFlowCommand struct {
	Facade *facades.AnalyticsFacade
	Filter repositories.OperationFilter
	Result facades.CashFlowSummary
}

func (c *CalculateCashFlowCommand) Name() string {
	return "CalculateCashFlow"
}

func (c *CalculateCashFlowCommand) Execute(ctx context.Context) error {
	summary, err := c.Facade.CalculateCashFlow(ctx, c.Filter)
	if err != nil {
		return err
	}

	c.Result = summary
	return nil
}
