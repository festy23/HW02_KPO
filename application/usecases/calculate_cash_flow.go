package usecases

import (
	"context"

	"hw02_kpo/application/facades"
)

type CalculateCashFlowCommand struct {
	Facade *facades.AnalyticsFacade
	Filter facades.OperationFilter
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
