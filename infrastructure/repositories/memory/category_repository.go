package memory

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type CategoryRepository struct {
	mu     sync.RWMutex
	record map[uuid.UUID]*entities.Category
}

func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{
		record: make(map[uuid.UUID]*entities.Category),
	}
}

func (r *CategoryRepository) Create(_ context.Context, category *entities.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[category.ID]; exists {
		return ErrAlreadyExists
	}

	r.record[category.ID] = cloneCategory(category)
	return nil
}

func (r *CategoryRepository) Update(_ context.Context, category *entities.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[category.ID]; !exists {
		return ErrNotFound
	}

	r.record[category.ID] = cloneCategory(category)
	return nil
}

func (r *CategoryRepository) Delete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[id]; !exists {
		return ErrNotFound
	}

	delete(r.record, id)
	return nil
}

func (r *CategoryRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	category, exists := r.record[id]
	if !exists {
		return nil, ErrNotFound
	}

	return cloneCategory(category), nil
}

func (r *CategoryRepository) List(_ context.Context) ([]*entities.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*entities.Category, 0, len(r.record))
	for _, category := range r.record {
		result = append(result, cloneCategory(category))
	}

	return result, nil
}

func cloneCategory(category *entities.Category) *entities.Category {
	if category == nil {
		return nil
	}

	copy := *category
	return &copy
}
