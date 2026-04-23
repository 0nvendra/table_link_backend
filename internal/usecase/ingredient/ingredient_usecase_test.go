package ingredient_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/tablelink/backend/internal/domain/entity"
	ingredientUC "github.com/tablelink/backend/internal/usecase/ingredient"
)

// ─── Mock Repository ────────────────────────────────────────────────────────

type mockIngredientRepo struct{ mock.Mock }

func (m *mockIngredientRepo) FindAll(ctx context.Context, page, limit int) ([]*entity.Ingredient, int, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]*entity.Ingredient), args.Int(1), args.Error(2)
}
func (m *mockIngredientRepo) FindByID(ctx context.Context, uuid string) (*entity.Ingredient, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Ingredient), args.Error(1)
}
func (m *mockIngredientRepo) FindByName(ctx context.Context, name string) (*entity.Ingredient, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Ingredient), args.Error(1)
}
func (m *mockIngredientRepo) FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Ingredient, error) {
	args := m.Called(ctx, name, excludeUUID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Ingredient), args.Error(1)
}
func (m *mockIngredientRepo) Create(ctx context.Context, ing *entity.Ingredient) error {
	args := m.Called(ctx, ing)
	return args.Error(0)
}
func (m *mockIngredientRepo) Update(ctx context.Context, ing *entity.Ingredient) error {
	args := m.Called(ctx, ing)
	return args.Error(0)
}
func (m *mockIngredientRepo) SoftDelete(ctx context.Context, uuid string) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

// ─── Tests ───────────────────────────────────────────────────────────────────

func TestGetAll_Success(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	expected := []*entity.Ingredient{{UUID: "abc", Name: "Chicken"}}
	repo.On("FindAll", mock.Anything, 1, 10).Return(expected, 1, nil)

	items, total, err := uc.GetAll(context.Background(), 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, items, 1)
}

func TestCreate_Success(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	repo.On("FindByName", mock.Anything, "Chicken").Return(nil, pgx.ErrNoRows)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Ingredient")).Return(nil)

	req := &ingredientUC.CreateIngredientRequest{Name: "Chicken", CauseAlergy: false, Type: 0, Status: 1}
	ing, err := uc.Create(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, "Chicken", ing.Name)
}

func TestCreate_DuplicateName(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	existing := &entity.Ingredient{UUID: "existing-uuid", Name: "Chicken"}
	repo.On("FindByName", mock.Anything, "Chicken").Return(existing, nil)

	req := &ingredientUC.CreateIngredientRequest{Name: "Chicken"}
	_, err := uc.Create(context.Background(), req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestUpdate_Success(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	ing := &entity.Ingredient{UUID: "uuid-1", Name: "Chicken"}
	repo.On("FindByID", mock.Anything, "uuid-1").Return(ing, nil)
	repo.On("FindByNameExcludeID", mock.Anything, "Chicken Updated", "uuid-1").Return(nil, pgx.ErrNoRows)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*entity.Ingredient")).Return(nil)

	req := &ingredientUC.UpdateIngredientRequest{Name: "Chicken Updated", Type: 1, Status: 1}
	updated, err := uc.Update(context.Background(), "uuid-1", req)

	assert.NoError(t, err)
	assert.Equal(t, "Chicken Updated", updated.Name)
}

func TestDelete_NotFound(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	repo.On("FindByID", mock.Anything, "nonexistent").Return(nil, errors.New("not found"))

	err := uc.Delete(context.Background(), "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestDelete_Success(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	ing := &entity.Ingredient{UUID: "uuid-1", Name: "Chicken"}
	repo.On("FindByID", mock.Anything, "uuid-1").Return(ing, nil)
	repo.On("SoftDelete", mock.Anything, "uuid-1").Return(nil)

	err := uc.Delete(context.Background(), "uuid-1")
	assert.NoError(t, err)
}

func TestGetAll_InvalidLimit_DefaultsTo10(t *testing.T) {
	repo := new(mockIngredientRepo)
	uc := ingredientUC.NewIngredientUseCase(repo)

	repo.On("FindAll", mock.Anything, 1, 10).Return([]*entity.Ingredient{}, 0, nil)

	_, _, err := uc.GetAll(context.Background(), 1, 99) // invalid limit → defaults to 10
	assert.NoError(t, err)
}
