package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type GetOperationCommand struct {
	Facade *facades.OperationFacade
	ID     uuid.UUID
	Result *facades.Operation
}

func (c *GetOperationCommand) Name() string {
	return "GetOperation"
}

func (c *GetOperationCommand) Execute(ctx context.Context) error {
	operation, err := c.Facade.GetOperation(ctx, c.ID)
	if err != nil {
		return err
	}

	c.Result = operation
	return nil
}
