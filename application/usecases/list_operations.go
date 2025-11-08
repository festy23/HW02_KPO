package usecases

import (
	"context"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/repositories"
)

type ListOperationsCommand struct {
	Facade *facades.OperationFacade
	Filter repositories.OperationFilter
	Result []*entities.Operation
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
