package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	"github.com/tablelink/backend/config"
	grpcServer "github.com/tablelink/backend/internal/delivery/grpc"
	httpDelivery "github.com/tablelink/backend/internal/delivery/http"
	"github.com/tablelink/backend/internal/delivery/http/handler"
	infraRepo "github.com/tablelink/backend/internal/infrastructure/repository"
	ingredientUC "github.com/tablelink/backend/internal/usecase/ingredient"
	itemUC "github.com/tablelink/backend/internal/usecase/item"
	pb "github.com/tablelink/backend/proto/generated"

	// Register JSON codec
	_ "github.com/tablelink/backend/proto/generated"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	// Database connection
	db, err := config.NewPgxPool(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✅ Database connected")

	// Repositories
	ingRepo := infraRepo.NewIngredientRepository(db)
	itmRepo := infraRepo.NewItemRepository(db)
	iiRepo := infraRepo.NewItemIngredientRepository(db)

	// gRPC server
	grpcAddr := fmt.Sprintf(":%s", cfg.GRPCPort)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("Failed to listen gRPC: %v", err)
	}

	grpcSrv := grpc.NewServer()
	iiServer := grpcServer.NewItemIngredientServer(iiRepo, ingRepo)
	pb.RegisterItemIngredientServiceServer(grpcSrv, iiServer)

	go func() {
		log.Printf("🚀 gRPC server listening on %s", grpcAddr)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Printf("gRPC serve error: %v", err)
		}
	}()

	// gRPC client (connects to self)
	grpcConn, err := grpc.Dial(
		fmt.Sprintf("localhost:%s", cfg.GRPCPort),
		grpc.WithInsecure(),
	)
	if err != nil {
		log.Fatalf("Failed to connect gRPC: %v", err)
	}
	defer grpcConn.Close()

	grpcClient := pb.NewItemIngredientServiceClient(grpcConn)

	// Use cases
	ingUseCase := ingredientUC.NewIngredientUseCase(ingRepo)
	itmUseCase := itemUC.NewItemUseCase(itmRepo, grpcClient)

	// HTTP handlers
	ingHandler := handler.NewIngredientHandler(ingUseCase)
	itmHandler := handler.NewItemHandler(itmUseCase)

	// HTTP router
	app := httpDelivery.NewRouter(ingHandler, itmHandler)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		httpAddr := fmt.Sprintf(":%s", cfg.HTTPPort)
		log.Printf("🚀 HTTP server listening on %s", httpAddr)
		if err := app.Listen(httpAddr); err != nil {
			log.Printf("HTTP serve error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down...")
	grpcSrv.GracefulStop()
	app.Shutdown()
}
