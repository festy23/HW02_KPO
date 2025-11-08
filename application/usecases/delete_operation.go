package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type DeleteOperationCommand struct {
	Facade  *facades.OperationFacade
	ID      uuid.UUID
	Deleted bool
}

func (c *DeleteOperationCommand) Name() string {
	return "DeleteOperation"
}

func (c *DeleteOperationCommand) Execute(ctx context.Context) error {
	if err := c.Facade.DeleteOperation(ctx, c.ID); err != nil {
		return err
	}

	c.Deleted = true
	return nil
}
