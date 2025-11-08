package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type CreateOperationCommand struct {
	Facade        *facades.OperationFacade
	ID            uuid.UUID
	Type          enums.OperationType
	BankAccountID uuid.UUID
	Amount        float64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
	Result        *entities.Operation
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
