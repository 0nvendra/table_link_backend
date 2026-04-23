package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tablelink/backend/internal/domain/entity"
	domainRepo "github.com/tablelink/backend/internal/domain/repository"
)

type itemRepository struct {
	db *pgxpool.Pool
}

func NewItemRepository(db *pgxpool.Pool) domainRepo.ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) FindAll(ctx context.Context, page, limit int) ([]*entity.Item, int, error) {
	offset := (page - 1) * limit

	var total int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM tm_item WHERE deleted_at IS NULL`,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count items: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, price, status, created_at, updated_at
		 FROM tm_item WHERE deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query items: %w", err)
	}
	defer rows.Close()

	var result []*entity.Item
	for rows.Next() {
		item := &entity.Item{}
		if err := rows.Scan(
			&item.UUID, &item.Name, &item.Price,
			&item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan item: %w", err)
		}
		result = append(result, item)
	}
	return result, total, rows.Err()
}

func (r *itemRepository) FindByID(ctx context.Context, id string) (*entity.Item, error) {
	item := &entity.Item{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name, price, status, created_at, updated_at
		 FROM tm_item WHERE uuid=$1 AND deleted_at IS NULL`,
		id,
	).Scan(&item.UUID, &item.Name, &item.Price, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("find item by id: %w", err)
	}
	return item, nil
}

func (r *itemRepository) FindByName(ctx context.Context, name string) (*entity.Item, error) {
	item := &entity.Item{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name FROM tm_item WHERE LOWER(name)=LOWER($1) AND deleted_at IS NULL`,
		name,
	).Scan(&item.UUID, &item.Name)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *itemRepository) FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Item, error) {
	item := &entity.Item{}
	err := r.db.QueryRow(ctx,
		`SELECT uuid, name FROM tm_item
		 WHERE LOWER(name)=LOWER($1) AND uuid<>$2 AND deleted_at IS NULL`,
		name, excludeUUID,
	).Scan(&item.UUID, &item.Name)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *itemRepository) Create(ctx context.Context, item *entity.Item) error {
	item.UUID = uuid.New().String()
	now := time.Now()
	item.CreatedAt = &now
	_, err := r.db.Exec(ctx,
		`INSERT INTO tm_item (uuid, name, price, status, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		item.UUID, item.Name, item.Price, item.Status, now,
	)
	return err
}

func (r *itemRepository) Update(ctx context.Context, item *entity.Item) error {
	now := time.Now()
	item.UpdatedAt = &now
	_, err := r.db.Exec(ctx,
		`UPDATE tm_item SET name=$1, price=$2, status=$3, updated_at=$4
		 WHERE uuid=$5 AND deleted_at IS NULL`,
		item.Name, item.Price, item.Status, now, item.UUID,
	)
	return err
}

func (r *itemRepository) SoftDelete(ctx context.Context, id string) error {
	now := time.Now()
	_, err := r.db.Exec(ctx,
		`UPDATE tm_item SET deleted_at=$1 WHERE uuid=$2 AND deleted_at IS NULL`,
		now, id,
	)
	return err
}
