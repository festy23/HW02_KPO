package facades

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/factories"
	"hw02_kpo/domain/repositories"
)

type CategoryFacade struct {
	repo    repositories.CategoryRepository
	factory factories.CategoryFactory
}

func NewCategoryFacade(repo repositories.CategoryRepository, factory factories.CategoryFactory) *CategoryFacade {
	return &CategoryFacade{
		repo:    repo,
		factory: factory,
	}
}

func (f *CategoryFacade) CreateCategory(ctx context.Context, id uuid.UUID, operationType enums.OperationType, name string) (*entities.Category, error) {
	category, err := f.factory.CreateCategory(id, operationType, name)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

func (f *CategoryFacade) UpdateCategory(ctx context.Context, id uuid.UUID, operationType enums.OperationType, name string) (*entities.Category, error) {
	category, err := f.factory.CreateCategory(id, operationType, name)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

func (f *CategoryFacade) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *CategoryFacade) GetCategory(ctx context.Context, id uuid.UUID) (*entities.Category, error) {
	return f.repo.GetByID(ctx, id)
}

func (f *CategoryFacade) ListCategories(ctx context.Context) ([]*entities.Category, error) {
	return f.repo.List(ctx)
}
