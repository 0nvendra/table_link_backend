package repository

import (
	"context"

	"github.com/tablelink/backend/internal/domain/entity"
)

type IngredientRepository interface {
	FindAll(ctx context.Context, page, limit int) ([]*entity.Ingredient, int, error)
	FindByID(ctx context.Context, uuid string) (*entity.Ingredient, error)
	FindByName(ctx context.Context, name string) (*entity.Ingredient, error)
	FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Ingredient, error)
	Create(ctx context.Context, ing *entity.Ingredient) error
	Update(ctx context.Context, ing *entity.Ingredient) error
	SoftDelete(ctx context.Context, uuid string) error
}
