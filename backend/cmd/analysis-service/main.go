package main

import (
	"encoding/json"
	"log"

	"codereview/internal/analysis"
	"codereview/internal/rabbitmq"
	"codereview/internal/review"
	"codereview/pkg/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.Load()

	mq, err := rabbitmq.New(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer mq.Close()

	// Connect to Review Service via gRPC
	conn, err := grpc.NewClient(cfg.ReviewSvcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to Review Service: %v", err)
	}
	defer conn.Close()

	// Declare and consume queue
	mq.DeclareQueue(rabbitmq.QueueReviewCreated)
	mq.DeclareQueue(rabbitmq.QueueAnalysisComplete)

	msgs, err := mq.Consume(rabbitmq.QueueReviewCreated)
	if err != nil {
		log.Fatalf("Failed to consume queue: %v", err)
	}

	log.Println("Analysis Service started, waiting for review.created events...")

	reviewClient := review.NewGRPCClient(conn)

	for msg := range msgs {
		var event rabbitmq.ReviewEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			log.Printf("Failed to unmarshal event: %v", err)
			msg.Nack(false, false)
			continue
		}

		log.Printf("Analyzing review %s (language: %s)", event.ReviewID, event.Language)

		// Run analysis
		findings := analysis.AnalyzeCode(event.CodeContent, event.Language)
		log.Printf("Found %d issues in review %s", len(findings), event.ReviewID)

		// Store results via gRPC callback to Review Service
		for _, f := range findings {
			err := reviewClient.AddAnalysisResult(
				event.ReviewID, int32(f.LineNumber), f.Severity, f.Message, f.RuleName,
			)
			if err != nil {
				log.Printf("Failed to store analysis result: %v", err)
			}
		}

		// Publish analysis.completed event
		completeEvent := rabbitmq.AnalysisCompleteEvent{
			ReviewID:     event.ReviewID,
			FindingCount: len(findings),
		}
		if err := mq.Publish(rabbitmq.QueueAnalysisComplete, completeEvent); err != nil {
			log.Printf("Failed to publish analysis.completed: %v", err)
		}

		msg.Ack(false)
	}
}
