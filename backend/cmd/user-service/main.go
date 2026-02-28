package main

import (
	"log"
	"net"

	"codereview/internal/database"
	"codereview/internal/user"
	"codereview/pkg/config"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	db, err := database.NewMySQL(cfg.DBDsn)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	userSvc := user.NewService(db, cfg.JWTSecret)
	user.RegisterUserServiceServer(grpcServer, userSvc)

	log.Println("User Service started on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
