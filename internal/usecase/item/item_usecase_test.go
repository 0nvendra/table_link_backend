package item_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/tablelink/backend/internal/domain/entity"
	itemUC "github.com/tablelink/backend/internal/usecase/item"
	pb "github.com/tablelink/backend/proto/generated"
	"google.golang.org/grpc"
)

// ─── Mock Item Repository ────────────────────────────────────────────────────

type mockItemRepo struct{ mock.Mock }

func (m *mockItemRepo) FindAll(ctx context.Context, page, limit int) ([]*entity.Item, int, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]*entity.Item), args.Int(1), args.Error(2)
}
func (m *mockItemRepo) FindByID(ctx context.Context, uuid string) (*entity.Item, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Item), args.Error(1)
}
func (m *mockItemRepo) FindByName(ctx context.Context, name string) (*entity.Item, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Item), args.Error(1)
}
func (m *mockItemRepo) FindByNameExcludeID(ctx context.Context, name, excludeUUID string) (*entity.Item, error) {
	args := m.Called(ctx, name, excludeUUID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Item), args.Error(1)
}
func (m *mockItemRepo) Create(ctx context.Context, item *entity.Item) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}
func (m *mockItemRepo) Update(ctx context.Context, item *entity.Item) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}
func (m *mockItemRepo) SoftDelete(ctx context.Context, uuid string) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

// ─── Mock gRPC Client ─────────────────────────────────────────────────────────

type mockGRPCClient struct{ mock.Mock }

func (m *mockGRPCClient) DeleteByItemID(ctx context.Context, in *pb.DeleteByItemIDRequest, opts ...grpc.CallOption) (*pb.DeleteByItemIDResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*pb.DeleteByItemIDResponse), args.Error(1)
}
func (m *mockGRPCClient) AddItemIngredients(ctx context.Context, in *pb.AddItemIngredientsRequest, opts ...grpc.CallOption) (*pb.AddItemIngredientsResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*pb.AddItemIngredientsResponse), args.Error(1)
}
func (m *mockGRPCClient) GetIngredientsByItemID(ctx context.Context, in *pb.GetIngredientsByItemIDRequest, opts ...grpc.CallOption) (*pb.GetIngredientsByItemIDResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*pb.GetIngredientsByItemIDResponse), args.Error(1)
}

// ─── Tests ───────────────────────────────────────────────────────────────────

func TestItemCreate_Success(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	repo.On("FindByName", mock.Anything, "Chicken Pork").Return(nil, pgx.ErrNoRows)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Item")).Return(nil)
	grpcClient.On("AddItemIngredients", mock.Anything, mock.Anything).Return(&pb.AddItemIngredientsResponse{Success: true}, nil)
	grpcClient.On("GetIngredientsByItemID", mock.Anything, mock.Anything).Return(&pb.GetIngredientsByItemIDResponse{}, nil)
	repo.On("FindByID", mock.Anything, mock.Anything).Return(&entity.Item{UUID: "uuid-1", Name: "Chicken Pork", Price: 30000, Status: 1}, nil)

	req := &itemUC.CreateItemRequest{
		Name:            "Chicken Pork",
		Price:           30000,
		Status:          1,
		IngredientUUIDs: []string{"ing-uuid-1"},
	}
	item, err := uc.Create(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "Chicken Pork", item.Name)
}

func TestItemCreate_MissingName(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	req := &itemUC.CreateItemRequest{Price: 10000}
	_, err := uc.Create(context.Background(), req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")
}

func TestItemCreate_InvalidPrice(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	req := &itemUC.CreateItemRequest{Name: "Test", Price: 0}
	_, err := uc.Create(context.Background(), req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "price")
}

func TestItemCreate_DuplicateName(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	repo.On("FindByName", mock.Anything, "Chicken Pork").Return(&entity.Item{UUID: "existing"}, nil)

	req := &itemUC.CreateItemRequest{Name: "Chicken Pork", Price: 30000}
	_, err := uc.Create(context.Background(), req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestItemDelete_NotFound(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	repo.On("FindByID", mock.Anything, "uuid-404").Return(nil, errors.New("not found"))

	err := uc.Delete(context.Background(), "uuid-404")
	assert.Error(t, err)
}

func TestItemDelete_Success(t *testing.T) {
	repo := new(mockItemRepo)
	grpcClient := new(mockGRPCClient)
	uc := itemUC.NewItemUseCase(repo, grpcClient)

	item := &entity.Item{UUID: "uuid-1", Name: "Chicken Pork"}
	repo.On("FindByID", mock.Anything, "uuid-1").Return(item, nil)
	grpcClient.On("DeleteByItemID", mock.Anything, mock.Anything).Return(&pb.DeleteByItemIDResponse{Success: true}, nil)
	repo.On("SoftDelete", mock.Anything, "uuid-1").Return(nil)

	err := uc.Delete(context.Background(), "uuid-1")
	assert.NoError(t, err)
}
