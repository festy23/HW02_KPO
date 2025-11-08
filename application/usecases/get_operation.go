package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
)

type GetOperationCommand struct {
	Facade *facades.OperationFacade
	ID     uuid.UUID
	Result *entities.Operation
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
