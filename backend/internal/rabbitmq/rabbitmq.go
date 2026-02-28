package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func New(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	log.Println("Connected to RabbitMQ successfully")
	return &RabbitMQ{conn: conn, channel: ch}, nil
}

func (r *RabbitMQ) DeclareQueue(name string) (amqp.Queue, error) {
	return r.channel.QueueDeclare(name, true, false, false, false, nil)
}

func (r *RabbitMQ) Publish(queueName string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return r.channel.Publish(
		"",
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        data,
		},
	)
}

func (r *RabbitMQ) Consume(queueName string) (<-chan amqp.Delivery, error) {
	return r.channel.Consume(queueName, "", false, false, false, false, nil)
}

func (r *RabbitMQ) Close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}

// Event types for RabbitMQ messages
const (
	QueueReviewCreated    = "review.created"
	QueueCommentAdded     = "comment.added"
	QueueAnalysisComplete = "analysis.completed"
	QueueStatusChanged    = "review.status_changed"
)

type ReviewEvent struct {
	ReviewID    string `json:"review_id"`
	AuthorID    string `json:"author_id"`
	Title       string `json:"title"`
	CodeContent string `json:"code_content"`
	Language    string `json:"language"`
}

type CommentEvent struct {
	ReviewID   string `json:"review_id"`
	AuthorID   string `json:"author_id"`
	AuthorName string `json:"author_name"`
	CommentID  string `json:"comment_id"`
	LineNumber int    `json:"line_number"`
	Content    string `json:"content"`
}

type AnalysisCompleteEvent struct {
	ReviewID     string `json:"review_id"`
	FindingCount int    `json:"finding_count"`
}

type StatusChangedEvent struct {
	ReviewID  string `json:"review_id"`
	AuthorID  string `json:"author_id"`
	Status    string `json:"status"`
	ChangedBy string `json:"changed_by"`
}
