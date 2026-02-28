package review

import (
	"context"

	"google.golang.org/grpc"
)

// GRPCClient is a client for the ReviewService used by analysis-service
type GRPCClient struct {
	conn *grpc.ClientConn
}

func NewGRPCClient(conn *grpc.ClientConn) *GRPCClient {
	return &GRPCClient{conn: conn}
}

func (c *GRPCClient) AddAnalysisResult(reviewID string, lineNumber int32, severity, message, ruleName string) error {
	req := &AddAnalysisResultRequest{
		ReviewId:   reviewID,
		LineNumber: lineNumber,
		Severity:   severity,
		Message:    message,
		RuleName:   ruleName,
	}
	out := new(AnalysisResult)
	err := c.conn.Invoke(context.Background(), "/review.ReviewService/AddAnalysisResult", req, out)
	return err
}
