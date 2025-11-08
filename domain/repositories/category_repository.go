package repositories

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type CategoryRepository interface {
	Create(ctx context.Context, category *entities.Category) error
	Update(ctx context.Context, category *entities.Category) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Category, error)
	List(ctx context.Context) ([]*entities.Category, error)
}
