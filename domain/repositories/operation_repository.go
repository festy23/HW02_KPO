package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type OperationFilter struct {
	BankAccountID *uuid.UUID
	CategoryID    *uuid.UUID
	Type          *enums.OperationType
	DateFrom      *time.Time
	DateTo        *time.Time
}

type OperationRepository interface {
	Create(ctx context.Context, operation *entities.Operation) error
	Update(ctx context.Context, operation *entities.Operation) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Operation, error)
	List(ctx context.Context, filter OperationFilter) ([]*entities.Operation, error)
}
