package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"

	"codereview/internal/database"
	"codereview/internal/notification"
	"codereview/internal/rabbitmq"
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

	notifSvc := notification.NewService(db)

	// Start RabbitMQ consumers in goroutines
	go consumeCommentEvents(mq, notifSvc, db)
	go consumeAnalysisEvents(mq, notifSvc, db)
	go consumeStatusEvents(mq, notifSvc, db)

	// Start gRPC server
	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	notification.RegisterNotificationServiceServer(grpcServer, notifSvc)

	log.Println("Notification Service started on :50054")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func consumeCommentEvents(mq *rabbitmq.RabbitMQ, svc *notification.Service, db *sql.DB) {
	mq.DeclareQueue(rabbitmq.QueueCommentAdded)
	msgs, err := mq.Consume(rabbitmq.QueueCommentAdded)
	if err != nil {
		log.Printf("Failed to consume comment events: %v", err)
		return
	}

	log.Println("Listening for comment.added events...")
	for msg := range msgs {
		var event rabbitmq.CommentEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			msg.Nack(false, false)
			continue
		}

		// Get review author to notify them
		var authorID string
		db.QueryRow("SELECT author_id FROM reviews WHERE id = ?", event.ReviewID).Scan(&authorID)

		if authorID != "" && authorID != event.AuthorID {
			notifMsg := fmt.Sprintf("%s commented on line %d: %s", event.AuthorName, event.LineNumber, truncate(event.Content, 50))
			svc.CreateNotification(authorID, "comment", notifMsg, event.ReviewID)
		}
		msg.Ack(false)
	}
}

func consumeAnalysisEvents(mq *rabbitmq.RabbitMQ, svc *notification.Service, db *sql.DB) {
	mq.DeclareQueue(rabbitmq.QueueAnalysisComplete)
	msgs, err := mq.Consume(rabbitmq.QueueAnalysisComplete)
	if err != nil {
		log.Printf("Failed to consume analysis events: %v", err)
		return
	}

	log.Println("Listening for analysis.completed events...")
	for msg := range msgs {
		var event rabbitmq.AnalysisCompleteEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			msg.Nack(false, false)
			continue
		}

		// Get review author to notify
		var authorID string
		db.QueryRow("SELECT author_id FROM reviews WHERE id = ?", event.ReviewID).Scan(&authorID)

		if authorID != "" {
			notifMsg := fmt.Sprintf("Code analysis completed — %d issues found", event.FindingCount)
			svc.CreateNotification(authorID, "analysis", notifMsg, event.ReviewID)
		}

		log.Printf("Analysis completed for review %s with %d findings", event.ReviewID, event.FindingCount)
		msg.Ack(false)
	}
}

func consumeStatusEvents(mq *rabbitmq.RabbitMQ, svc *notification.Service, db *sql.DB) {
	mq.DeclareQueue(rabbitmq.QueueStatusChanged)
	msgs, err := mq.Consume(rabbitmq.QueueStatusChanged)
	if err != nil {
		log.Printf("Failed to consume status events: %v", err)
		return
	}

	log.Println("Listening for review.status_changed events...")
	for msg := range msgs {
		var event rabbitmq.StatusChangedEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			msg.Nack(false, false)
			continue
		}

		if event.AuthorID != "" {
			notifMsg := "Review status changed to: " + event.Status
			svc.CreateNotification(event.AuthorID, "status_change", notifMsg, event.ReviewID)
		}
		msg.Ack(false)
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
