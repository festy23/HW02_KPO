package facades

import (
	"context"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/factories"
	"hw02_kpo/domain/repositories"
)

type OperationFacade struct {
	repo    repositories.OperationRepository
	factory factories.OperationFactory
}

func NewOperationFacade(repo repositories.OperationRepository, factory factories.OperationFactory) *OperationFacade {
	return &OperationFacade{
		repo:    repo,
		factory: factory,
	}
}

func (f *OperationFacade) CreateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType enums.OperationType,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) (*entities.Operation, error) {
	operation, err := f.factory.CreateOperation(id, operationType, bankAccountID, amount, date, description, categoryID)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, operation); err != nil {
		return nil, err
	}

	return operation, nil
}

func (f *OperationFacade) UpdateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType enums.OperationType,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) (*entities.Operation, error) {
	operation, err := f.factory.CreateOperation(id, operationType, bankAccountID, amount, date, description, categoryID)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, operation); err != nil {
		return nil, err
	}

	return operation, nil
}

func (f *OperationFacade) DeleteOperation(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *OperationFacade) GetOperation(ctx context.Context, id uuid.UUID) (*entities.Operation, error) {
	return f.repo.GetByID(ctx, id)
}

func (f *OperationFacade) ListOperations(ctx context.Context, filter repositories.OperationFilter) ([]*entities.Operation, error) {
	return f.repo.List(ctx, filter)
}
