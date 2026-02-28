package main

import (
	"log"
	"net"

	"codereview/internal/database"
	"codereview/internal/rabbitmq"
	"codereview/internal/review"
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

	mq, err := rabbitmq.New(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer mq.Close()

	// Declare queues
	mq.DeclareQueue(rabbitmq.QueueReviewCreated)
	mq.DeclareQueue(rabbitmq.QueueCommentAdded)
	mq.DeclareQueue(rabbitmq.QueueAnalysisComplete)
	mq.DeclareQueue(rabbitmq.QueueStatusChanged)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	reviewSvc := review.NewService(db, mq)
	review.RegisterReviewServiceServer(grpcServer, reviewSvc)

	log.Println("Review Service started on :50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
