package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type CreateOperationCommand struct {
	Facade        *facades.OperationFacade
	ID            uuid.UUID
	Type          facades.OperationType
	BankAccountID uuid.UUID
	Amount        float64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
	Result        *facades.Operation
}

func (c *CreateOperationCommand) Name() string {
	return "CreateOperation"
}

func (c *CreateOperationCommand) Execute(ctx context.Context) error {
	operation, err := c.Facade.CreateOperation(
		ctx,
		c.ID,
		c.Type,
		c.BankAccountID,
		c.Amount,
		c.Date,
		c.Description,
		c.CategoryID,
	)
	if err != nil {
		return err
	}

	c.Result = operation
	return nil
}
