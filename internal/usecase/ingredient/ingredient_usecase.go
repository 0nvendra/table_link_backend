package ingredient

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/tablelink/backend/internal/domain/entity"
	"github.com/tablelink/backend/internal/domain/repository"
)

type IngredientUseCase interface {
	GetAll(ctx context.Context, page, limit int) ([]*entity.Ingredient, int, error)
	GetByID(ctx context.Context, uuid string) (*entity.Ingredient, error)
	Create(ctx context.Context, req *CreateIngredientRequest) (*entity.Ingredient, error)
	Update(ctx context.Context, uuid string, req *UpdateIngredientRequest) (*entity.Ingredient, error)
	Delete(ctx context.Context, uuid string) error
}

type CreateIngredientRequest struct {
	Name        string `json:"name" validate:"required"`
	CauseAlergy bool   `json:"cause_alergy"`
	Type        int    `json:"type"`
	Status      int    `json:"status"`
}

type UpdateIngredientRequest struct {
	Name        string `json:"name" validate:"required"`
	CauseAlergy bool   `json:"cause_alergy"`
	Type        int    `json:"type"`
	Status      int    `json:"status"`
}

type ingredientUseCase struct {
	repo repository.IngredientRepository
}

func NewIngredientUseCase(repo repository.IngredientRepository) IngredientUseCase {
	return &ingredientUseCase{repo: repo}
}

func (uc *ingredientUseCase) GetAll(ctx context.Context, page, limit int) ([]*entity.Ingredient, int, error) {
	if page < 1 {
		page = 1
	}
	if limit != 10 && limit != 20 && limit != 50 {
		limit = 10
	}
	return uc.repo.FindAll(ctx, page, limit)
}

func (uc *ingredientUseCase) GetByID(ctx context.Context, uuid string) (*entity.Ingredient, error) {
	return uc.repo.FindByID(ctx, uuid)
}

func (uc *ingredientUseCase) Create(ctx context.Context, req *CreateIngredientRequest) (*entity.Ingredient, error) {
	// Validate name uniqueness
	existing, err := uc.repo.FindByName(ctx, req.Name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("ingredient name already exists")
	}

	ing := &entity.Ingredient{
		Name:        req.Name,
		CauseAlergy: req.CauseAlergy,
		Type:        req.Type,
		Status:      req.Status,
	}
	if err := uc.repo.Create(ctx, ing); err != nil {
		return nil, err
	}
	return ing, nil
}

func (uc *ingredientUseCase) Update(ctx context.Context, uuid string, req *UpdateIngredientRequest) (*entity.Ingredient, error) {
	ing, err := uc.repo.FindByID(ctx, uuid)
	if err != nil {
		return nil, errors.New("ingredient not found")
	}

	// Validate name uniqueness (excluding current)
	existing, err := uc.repo.FindByNameExcludeID(ctx, req.Name, uuid)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("ingredient name already exists")
	}

	ing.Name = req.Name
	ing.CauseAlergy = req.CauseAlergy
	ing.Type = req.Type
	ing.Status = req.Status

	if err := uc.repo.Update(ctx, ing); err != nil {
		return nil, err
	}
	return ing, nil
}

func (uc *ingredientUseCase) Delete(ctx context.Context, uuid string) error {
	_, err := uc.repo.FindByID(ctx, uuid)
	if err != nil {
		return errors.New("ingredient not found")
	}
	return uc.repo.SoftDelete(ctx, uuid)
}
