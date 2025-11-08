package usecases

import (
	"context"

	"hw02_kpo/application/facades"
)

type ListOperationsCommand struct {
	Facade *facades.OperationFacade
	Filter facades.OperationFilter
	Result []facades.Operation
}

func (c *ListOperationsCommand) Name() string {
	return "ListOperations"
}

func (c *ListOperationsCommand) Execute(ctx context.Context) error {
	operations, err := c.Facade.ListOperations(ctx, c.Filter)
	if err != nil {
		return err
	}

	c.Result = operations
	return nil
}
