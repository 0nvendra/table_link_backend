package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	domainRepo "github.com/tablelink/backend/internal/domain/repository"
	"github.com/tablelink/backend/internal/domain/entity"
)

type ingredientRepository struct {
	db *pgxpool.Pool
}

func NewIngredientRepository(db *pgxpool.Pool) domainRepo.IngredientRepository {
	return &ingredientRepository{db: db}
}

func (r *ingredientRepository) FindAll(ctx context.Context, page, limit int) ([]*entity.Ingredient, int, error) {
	offset := (page - 1) * limit

	// Count total
	var total int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM tm_ingredient WHERE deleted_at IS NULL`,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count ingredients: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, cause_alergy, type, status, created_at, updated_at
		 FROM tm_ingredient
		 WHERE deleted_at IS NULL
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query ingredients: %w", err)
	}
	defer rows.Close()

	var result []*entity.Ingredient
	for rows.Next() {
		ing := &entity.Ingredient{}
		if err := rows.Scan(
			&ing.UUID, &ing.Name, &ing.CauseAlergy,
			&ing.Type, &ing.Status, &ing.CreatedAt, &ing.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan ingredient: %w", err)
		}
		result = append(result, ing)
	}
	return result, total, rows.Err()
}

func (r *ingredientRepository) FindByID(ctx context.Context, id string) (*entity.Ingredient, error) {
	ing := &entity.Ingredient{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name, cause_alergy, type, status, created_at, updated_at
		 FROM tm_ingredient WHERE uuid=$1 AND deleted_at IS NULL`,
		id,
	).Scan(&ing.UUID, &ing.Name, &ing.CauseAlergy, &ing.Type, &ing.Status, &ing.CreatedAt, &ing.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("find ingredient by id: %w", err)
	}
	return ing, nil
}

func (r *ingredientRepository) FindByName(ctx context.Context, name string) (*entity.Ingredient, error) {
	ing := &entity.Ingredient{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name FROM tm_ingredient WHERE LOWER(name)=LOWER($1) AND deleted_at IS NULL`,
		name,
	).Scan(&ing.UUID, &ing.Name)
	if err != nil {
		return nil, err
	}
	return ing, nil
}

func (r *ingredientRepository) FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Ingredient, error) {
	ing := &entity.Ingredient{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name FROM tm_ingredient
		 WHERE LOWER(name)=LOWER($1) AND uuid<>$2 AND deleted_at IS NULL`,
		name, excludeUUID,
	).Scan(&ing.UUID, &ing.Name)
	if err != nil {
		return nil, err
	}
	return ing, nil
}

func (r *ingredientRepository) Create(ctx context.Context, ing *entity.Ingredient) error {
	ing.UUID = uuid.New().String()
	now := time.Now()
	ing.CreatedAt = &now
	_, err := r.db.Exec(ctx,
		`INSERT INTO tm_ingredient (uuid, name, cause_alergy, type, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		ing.UUID, ing.Name, ing.CauseAlergy, ing.Type, ing.Status, now,
	)
	return err
}

func (r *ingredientRepository) Update(ctx context.Context, ing *entity.Ingredient) error {
	now := time.Now()
	ing.UpdatedAt = &now
	_, err := r.db.Exec(ctx,
		`UPDATE tm_ingredient
		 SET name=$1, cause_alergy=$2, type=$3, status=$4, updated_at=$5
		 WHERE uuid=$6 AND deleted_at IS NULL`,
		ing.Name, ing.CauseAlergy, ing.Type, ing.Status, now, ing.UUID,
	)
	return err
}

func (r *ingredientRepository) SoftDelete(ctx context.Context, id string) error {
	now := time.Now()
	_, err := r.db.Exec(ctx,
		`UPDATE tm_ingredient SET deleted_at=$1 WHERE uuid=$2 AND deleted_at IS NULL`,
		now, id,
	)
	return err
}
