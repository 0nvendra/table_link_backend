package item

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/tablelink/backend/internal/domain/entity"
	"github.com/tablelink/backend/internal/domain/repository"
	pb "github.com/tablelink/backend/proto/generated"
)

type ItemUseCase interface {
	GetAll(ctx context.Context, page, limit int) ([]*entity.Item, int, error)
	GetByID(ctx context.Context, uuid string) (*entity.Item, error)
	Create(ctx context.Context, req *CreateItemRequest) (*entity.Item, error)
	Update(ctx context.Context, uuid string, req *UpdateItemRequest) (*entity.Item, error)
	Delete(ctx context.Context, uuid string) error
}

type CreateItemRequest struct {
	Name            string   `json:"name"`
	Price           float64  `json:"price"`
	Status          int      `json:"status"`
	IngredientUUIDs []string `json:"ingredient_uuids"`
}

type UpdateItemRequest struct {
	Name            string   `json:"name"`
	Price           float64  `json:"price"`
	Status          int      `json:"status"`
	IngredientUUIDs []string `json:"ingredient_uuids"`
}

type itemUseCase struct {
	itemRepo   repository.ItemRepository
	grpcClient pb.ItemIngredientServiceClient
}

func NewItemUseCase(itemRepo repository.ItemRepository, grpcClient pb.ItemIngredientServiceClient) ItemUseCase {
	return &itemUseCase{itemRepo: itemRepo, grpcClient: grpcClient}
}

func (uc *itemUseCase) GetAll(ctx context.Context, page, limit int) ([]*entity.Item, int, error) {
	if page < 1 {
		page = 1
	}
	if limit != 10 && limit != 20 && limit != 50 {
		limit = 10
	}
	items, total, err := uc.itemRepo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Attach ingredients via gRPC
	for _, item := range items {
		resp, err := uc.grpcClient.GetIngredientsByItemID(ctx, &pb.GetIngredientsByItemIDRequest{UuidItem: item.UUID})
		if err == nil && resp != nil {
			for _, ing := range resp.Ingredients {
				item.Ingredients = append(item.Ingredients, entity.Ingredient{
					UUID:        ing.Uuid,
					Name:        ing.Name,
					CauseAlergy: ing.CauseAlergy,
					Type:        int(ing.Type),
					Status:      int(ing.Status),
				})
			}
		}
	}
	return items, total, nil
}

func (uc *itemUseCase) GetByID(ctx context.Context, uuid string) (*entity.Item, error) {
	item, err := uc.itemRepo.FindByID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	resp, err := uc.grpcClient.GetIngredientsByItemID(ctx, &pb.GetIngredientsByItemIDRequest{UuidItem: uuid})
	if err == nil && resp != nil {
		for _, ing := range resp.Ingredients {
			item.Ingredients = append(item.Ingredients, entity.Ingredient{
				UUID:        ing.Uuid,
				Name:        ing.Name,
				CauseAlergy: ing.CauseAlergy,
				Type:        int(ing.Type),
				Status:      int(ing.Status),
			})
		}
	}
	return item, nil
}

func (uc *itemUseCase) Create(ctx context.Context, req *CreateItemRequest) (*entity.Item, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	if req.Price <= 0 {
		return nil, errors.New("price must be greater than 0")
	}

	existing, err := uc.itemRepo.FindByName(ctx, req.Name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("item name already exists")
	}

	item := &entity.Item{
		Name:   req.Name,
		Price:  req.Price,
		Status: req.Status,
	}
	if err := uc.itemRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	// Add ingredients via gRPC
	if len(req.IngredientUUIDs) > 0 {
		_, err = uc.grpcClient.AddItemIngredients(ctx, &pb.AddItemIngredientsRequest{
			UuidItem:        item.UUID,
			UuidIngredients: req.IngredientUUIDs,
		})
		if err != nil {
			return nil, fmt.Errorf("add ingredients: %w", err)
		}
	}

	return uc.GetByID(ctx, item.UUID)
}

func (uc *itemUseCase) Update(ctx context.Context, uuid string, req *UpdateItemRequest) (*entity.Item, error) {
	item, err := uc.itemRepo.FindByID(ctx, uuid)
	if err != nil {
		return nil, errors.New("item not found")
	}

	existing, err := uc.itemRepo.FindByNameExcludeID(ctx, req.Name, uuid)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("item name already exists")
	}

	item.Name = req.Name
	item.Price = req.Price
	item.Status = req.Status

	if err := uc.itemRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	// Replace ingredients via gRPC: delete all then re-add
	uc.grpcClient.DeleteByItemID(ctx, &pb.DeleteByItemIDRequest{UuidItem: uuid})
	if len(req.IngredientUUIDs) > 0 {
		uc.grpcClient.AddItemIngredients(ctx, &pb.AddItemIngredientsRequest{
			UuidItem:        uuid,
			UuidIngredients: req.IngredientUUIDs,
		})
	}

	return uc.GetByID(ctx, uuid)
}

func (uc *itemUseCase) Delete(ctx context.Context, uuid string) error {
	_, err := uc.itemRepo.FindByID(ctx, uuid)
	if err != nil {
		return errors.New("item not found")
	}
	// Hard delete item-ingredient relations via gRPC
	uc.grpcClient.DeleteByItemID(ctx, &pb.DeleteByItemIDRequest{UuidItem: uuid})
	return uc.itemRepo.SoftDelete(ctx, uuid)
}
