package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tablelink/backend/internal/domain/entity"
	domainRepo "github.com/tablelink/backend/internal/domain/repository"
)

type itemIngredientRepository struct {
	db *pgxpool.Pool
}

func NewItemIngredientRepository(db *pgxpool.Pool) domainRepo.ItemIngredientRepository {
	return &itemIngredientRepository{db: db}
}

func (r *itemIngredientRepository) AddIngredients(ctx context.Context, uuidItem string, uuidIngredients []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	for _, ingID := range uuidIngredients {
		_, err := tx.Exec(ctx,
			`INSERT INTO tm_item_ingredient (uuid_item, uuid_ingredient)
			 VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			uuidItem, ingID,
		)
		if err != nil {
			return fmt.Errorf("insert item_ingredient: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (r *itemIngredientRepository) DeleteByItemID(ctx context.Context, uuidItem string) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM tm_item_ingredient WHERE uuid_item=$1`,
		uuidItem,
	)
	return err
}

func (r *itemIngredientRepository) GetIngredientsByItemID(ctx context.Context, uuidItem string) ([]*entity.Ingredient, error) {
	rows, err := r.db.Query(ctx,
		`SELECT i.uuid, i.name, i.cause_alergy, i.type, i.status
		 FROM tm_ingredient i
		 JOIN tm_item_ingredient ii ON ii.uuid_ingredient = i.uuid
		 WHERE ii.uuid_item=$1 AND i.deleted_at IS NULL`,
		uuidItem,
	)
	if err != nil {
		return nil, fmt.Errorf("get ingredients by item: %w", err)
	}
	defer rows.Close()

	var result []*entity.Ingredient
	for rows.Next() {
		ing := &entity.Ingredient{}
		if err := rows.Scan(&ing.UUID, &ing.Name, &ing.CauseAlergy, &ing.Type, &ing.Status); err != nil {
			return nil, err
		}
		result = append(result, ing)
	}
	return result, rows.Err()
}
