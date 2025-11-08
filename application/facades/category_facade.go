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

func NewCategoryFacade(repo repositories.CategoryRepository) *CategoryFacade {
	return &CategoryFacade{
		repo:    repo,
		factory: factories.CategoryFactory{},
	}
}

func (f *CategoryFacade) CreateCategory(ctx context.Context, id uuid.UUID, operationType OperationType, name string) (*Category, error) {
	category, err := f.factory.CreateCategory(id, enums.OperationType(operationType), name)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, category); err != nil {
		return nil, err
	}

	dto := toCategory(category)
	return &dto, nil
}

func (f *CategoryFacade) UpdateCategory(ctx context.Context, id uuid.UUID, operationType OperationType, name string) (*Category, error) {
	category, err := f.factory.CreateCategory(id, enums.OperationType(operationType), name)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, category); err != nil {
		return nil, err
	}

	dto := toCategory(category)
	return &dto, nil
}

func (f *CategoryFacade) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *CategoryFacade) GetCategory(ctx context.Context, id uuid.UUID) (*Category, error) {
	category, err := f.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dto := toCategory(category)
	return &dto, nil
}

func (f *CategoryFacade) ListCategories(ctx context.Context) ([]Category, error) {
	categories, err := f.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return toCategories(categories), nil
}

func toCategory(category *entities.Category) Category {
	if category == nil {
		return Category{}
	}
	return Category{
		ID:   category.ID,
		Type: OperationType(category.Type),
		Name: category.Name,
	}
}

func toCategories(categories []*entities.Category) []Category {
	result := make([]Category, 0, len(categories))
	for _, category := range categories {
		result = append(result, toCategory(category))
	}
	return result
}
