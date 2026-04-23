package repository

import (
	"context"

	"github.com/tablelink/backend/internal/domain/entity"
)

type ItemRepository interface {
	FindAll(ctx context.Context, page, limit int) ([]*entity.Item, int, error)
	FindByID(ctx context.Context, uuid string) (*entity.Item, error)
	FindByName(ctx context.Context, name string) (*entity.Item, error)
	FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Item, error)
	Create(ctx context.Context, item *entity.Item) error
	Update(ctx context.Context, item *entity.Item) error
	SoftDelete(ctx context.Context, uuid string) error
}

type ItemIngredientRepository interface {
	AddIngredients(ctx context.Context, uuidItem string, uuidIngredients []string) error
	DeleteByItemID(ctx context.Context, uuidItem string) error
	GetIngredientsByItemID(ctx context.Context, uuidItem string) ([]*entity.Ingredient, error)
}
