package grpcserver

import (
	"context"

	"github.com/tablelink/backend/internal/domain/repository"
	pb "github.com/tablelink/backend/proto/generated"
)

type ItemIngredientServer struct {
	pb.UnimplementedItemIngredientServiceServer
	repo repository.ItemIngredientRepository
	ingRepo repository.IngredientRepository
}

func NewItemIngredientServer(repo repository.ItemIngredientRepository, ingRepo repository.IngredientRepository) *ItemIngredientServer {
	return &ItemIngredientServer{repo: repo, ingRepo: ingRepo}
}

func (s *ItemIngredientServer) DeleteByItemID(ctx context.Context, req *pb.DeleteByItemIDRequest) (*pb.DeleteByItemIDResponse, error) {
	if err := s.repo.DeleteByItemID(ctx, req.UuidItem); err != nil {
		return &pb.DeleteByItemIDResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.DeleteByItemIDResponse{Success: true, Message: "deleted"}, nil
}

func (s *ItemIngredientServer) AddItemIngredients(ctx context.Context, req *pb.AddItemIngredientsRequest) (*pb.AddItemIngredientsResponse, error) {
	if err := s.repo.AddIngredients(ctx, req.UuidItem, req.UuidIngredients); err != nil {
		return &pb.AddItemIngredientsResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.AddItemIngredientsResponse{Success: true, Message: "added"}, nil
}

func (s *ItemIngredientServer) GetIngredientsByItemID(ctx context.Context, req *pb.GetIngredientsByItemIDRequest) (*pb.GetIngredientsByItemIDResponse, error) {
	ingredients, err := s.repo.GetIngredientsByItemID(ctx, req.UuidItem)
	if err != nil {
		return &pb.GetIngredientsByItemIDResponse{}, nil
	}
	var result []*pb.IngredientInfo
	for _, ing := range ingredients {
		result = append(result, &pb.IngredientInfo{
			Uuid:        ing.UUID,
			Name:        ing.Name,
			CauseAlergy: ing.CauseAlergy,
			Type:        int32(ing.Type),
			Status:      int32(ing.Status),
		})
	}
	return &pb.GetIngredientsByItemIDResponse{Ingredients: result}, nil
}
