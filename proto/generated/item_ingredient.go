// Code generated manually from item_ingredient.proto
// Run `make proto` to regenerate from source

package generated

import (
	"context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// ──────────────────────────────────────────────
// Message types
// ──────────────────────────────────────────────

type DeleteByItemIDRequest struct {
	UuidItem string `json:"uuid_item"`
}

type DeleteByItemIDResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type AddItemIngredientsRequest struct {
	UuidItem        string   `json:"uuid_item"`
	UuidIngredients []string `json:"uuid_ingredients"`
}

type AddItemIngredientsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type GetIngredientsByItemIDRequest struct {
	UuidItem string `json:"uuid_item"`
}

type IngredientInfo struct {
	Uuid        string `json:"uuid"`
	Name        string `json:"name"`
	CauseAlergy bool   `json:"cause_alergy"`
	Type        int32  `json:"type"`
	Status      int32  `json:"status"`
}

type GetIngredientsByItemIDResponse struct {
	Ingredients []*IngredientInfo `json:"ingredients"`
}

// ──────────────────────────────────────────────
// Client interface & implementation
// ──────────────────────────────────────────────

type ItemIngredientServiceClient interface {
	DeleteByItemID(ctx context.Context, in *DeleteByItemIDRequest, opts ...grpc.CallOption) (*DeleteByItemIDResponse, error)
	AddItemIngredients(ctx context.Context, in *AddItemIngredientsRequest, opts ...grpc.CallOption) (*AddItemIngredientsResponse, error)
	GetIngredientsByItemID(ctx context.Context, in *GetIngredientsByItemIDRequest, opts ...grpc.CallOption) (*GetIngredientsByItemIDResponse, error)
}

type itemIngredientServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewItemIngredientServiceClient(cc grpc.ClientConnInterface) ItemIngredientServiceClient {
	return &itemIngredientServiceClient{cc}
}

func (c *itemIngredientServiceClient) DeleteByItemID(ctx context.Context, in *DeleteByItemIDRequest, opts ...grpc.CallOption) (*DeleteByItemIDResponse, error) {
	out := new(DeleteByItemIDResponse)
	err := c.cc.Invoke(ctx, "/itemingredient.ItemIngredientService/DeleteByItemID", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *itemIngredientServiceClient) AddItemIngredients(ctx context.Context, in *AddItemIngredientsRequest, opts ...grpc.CallOption) (*AddItemIngredientsResponse, error) {
	out := new(AddItemIngredientsResponse)
	err := c.cc.Invoke(ctx, "/itemingredient.ItemIngredientService/AddItemIngredients", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *itemIngredientServiceClient) GetIngredientsByItemID(ctx context.Context, in *GetIngredientsByItemIDRequest, opts ...grpc.CallOption) (*GetIngredientsByItemIDResponse, error) {
	out := new(GetIngredientsByItemIDResponse)
	err := c.cc.Invoke(ctx, "/itemingredient.ItemIngredientService/GetIngredientsByItemID", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ──────────────────────────────────────────────
// Server interface
// ──────────────────────────────────────────────

type ItemIngredientServiceServer interface {
	DeleteByItemID(context.Context, *DeleteByItemIDRequest) (*DeleteByItemIDResponse, error)
	AddItemIngredients(context.Context, *AddItemIngredientsRequest) (*AddItemIngredientsResponse, error)
	GetIngredientsByItemID(context.Context, *GetIngredientsByItemIDRequest) (*GetIngredientsByItemIDResponse, error)
	mustEmbedUnimplementedItemIngredientServiceServer()
}

type UnimplementedItemIngredientServiceServer struct{}

func (UnimplementedItemIngredientServiceServer) DeleteByItemID(context.Context, *DeleteByItemIDRequest) (*DeleteByItemIDResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeleteByItemID not implemented")
}
func (UnimplementedItemIngredientServiceServer) AddItemIngredients(context.Context, *AddItemIngredientsRequest) (*AddItemIngredientsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddItemIngredients not implemented")
}
func (UnimplementedItemIngredientServiceServer) GetIngredientsByItemID(context.Context, *GetIngredientsByItemIDRequest) (*GetIngredientsByItemIDResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetIngredientsByItemID not implemented")
}
func (UnimplementedItemIngredientServiceServer) mustEmbedUnimplementedItemIngredientServiceServer() {}

type UnsafeItemIngredientServiceServer interface {
	mustEmbedUnimplementedItemIngredientServiceServer()
}

func RegisterItemIngredientServiceServer(s grpc.ServiceRegistrar, srv ItemIngredientServiceServer) {
	s.RegisterService(&ItemIngredientService_ServiceDesc, srv)
}

func _ItemIngredientService_DeleteByItemID_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeleteByItemIDRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ItemIngredientServiceServer).DeleteByItemID(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/itemingredient.ItemIngredientService/DeleteByItemID"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ItemIngredientServiceServer).DeleteByItemID(ctx, req.(*DeleteByItemIDRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ItemIngredientService_AddItemIngredients_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddItemIngredientsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ItemIngredientServiceServer).AddItemIngredients(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/itemingredient.ItemIngredientService/AddItemIngredients"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ItemIngredientServiceServer).AddItemIngredients(ctx, req.(*AddItemIngredientsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ItemIngredientService_GetIngredientsByItemID_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetIngredientsByItemIDRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ItemIngredientServiceServer).GetIngredientsByItemID(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/itemingredient.ItemIngredientService/GetIngredientsByItemID"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ItemIngredientServiceServer).GetIngredientsByItemID(ctx, req.(*GetIngredientsByItemIDRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var ItemIngredientService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "itemingredient.ItemIngredientService",
	HandlerType: (*ItemIngredientServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "DeleteByItemID", Handler: _ItemIngredientService_DeleteByItemID_Handler},
		{MethodName: "AddItemIngredients", Handler: _ItemIngredientService_AddItemIngredients_Handler},
		{MethodName: "GetIngredientsByItemID", Handler: _ItemIngredientService_GetIngredientsByItemID_Handler},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "item_ingredient.proto",
}
