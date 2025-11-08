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

func NewOperationFacade(repo repositories.OperationRepository) *OperationFacade {
	return &OperationFacade{
		repo:    repo,
		factory: factories.OperationFactory{},
	}
}

func (f *OperationFacade) CreateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType OperationType,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) (*Operation, error) {
	operation, err := f.factory.CreateOperation(id, enums.OperationType(operationType), bankAccountID, amount, date, description, categoryID)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, operation); err != nil {
		return nil, err
	}

	dto := toOperation(operation)
	return &dto, nil
}

func (f *OperationFacade) UpdateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType OperationType,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) (*Operation, error) {
	operation, err := f.factory.CreateOperation(id, enums.OperationType(operationType), bankAccountID, amount, date, description, categoryID)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, operation); err != nil {
		return nil, err
	}

	dto := toOperation(operation)
	return &dto, nil
}

func (f *OperationFacade) DeleteOperation(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *OperationFacade) GetOperation(ctx context.Context, id uuid.UUID) (*Operation, error) {
	operation, err := f.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dto := toOperation(operation)
	return &dto, nil
}

func (f *OperationFacade) ListOperations(ctx context.Context, filter OperationFilter) ([]Operation, error) {
	items, err := f.repo.List(ctx, toOperationFilter(filter))
	if err != nil {
		return nil, err
	}
	return toOperations(items), nil
}

func toOperation(op *entities.Operation) Operation {
	if op == nil {
		return Operation{}
	}
	return Operation{
		ID:            op.ID,
		Type:          OperationType(op.Type),
		BankAccountID: op.BankAccountID,
		Amount:        op.Amount,
		Date:          op.Date,
		Description:   op.Description,
		CategoryID:    op.CategoryID,
	}
}

func toOperations(ops []*entities.Operation) []Operation {
	result := make([]Operation, 0, len(ops))
	for _, op := range ops {
		result = append(result, toOperation(op))
	}
	return result
}

func toOperationFilter(filter OperationFilter) repositories.OperationFilter {
	result := repositories.OperationFilter{
		BankAccountID: filter.BankAccountID,
		CategoryID:    filter.CategoryID,
		DateFrom:      filter.DateFrom,
		DateTo:        filter.DateTo,
	}
	if filter.Type != nil {
		value := enums.OperationType(*filter.Type)
		result.Type = &value
	}
	return result
}
