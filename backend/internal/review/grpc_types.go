package review

// Manual gRPC type definitions matching review.proto

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

type CreateReviewRequest struct {
	Title       string `protobuf:"bytes,1,opt,name=title,proto3" json:"title,omitempty"`
	Description string `protobuf:"bytes,2,opt,name=description,proto3" json:"description,omitempty"`
	CodeContent string `protobuf:"bytes,3,opt,name=code_content,json=codeContent,proto3" json:"code_content,omitempty"`
	Language    string `protobuf:"bytes,4,opt,name=language,proto3" json:"language,omitempty"`
	AuthorId    string `protobuf:"bytes,5,opt,name=author_id,json=authorId,proto3" json:"author_id,omitempty"`
}

func (m *CreateReviewRequest) Reset()         { *m = CreateReviewRequest{} }
func (m *CreateReviewRequest) String() string { return fmt.Sprintf("CreateReviewRequest{%v}", m) }
func (m *CreateReviewRequest) ProtoMessage()  {}

type GetReviewRequest struct {
	ReviewId string `protobuf:"bytes,1,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
}

func (m *GetReviewRequest) Reset()         { *m = GetReviewRequest{} }
func (m *GetReviewRequest) String() string { return fmt.Sprintf("GetReviewRequest{%v}", m) }
func (m *GetReviewRequest) ProtoMessage()  {}

type ListReviewsRequest struct {
	AuthorId string `protobuf:"bytes,1,opt,name=author_id,json=authorId,proto3" json:"author_id,omitempty"`
	Status   string `protobuf:"bytes,2,opt,name=status,proto3" json:"status,omitempty"`
	Limit    int32  `protobuf:"varint,3,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset   int32  `protobuf:"varint,4,opt,name=offset,proto3" json:"offset,omitempty"`
}

func (m *ListReviewsRequest) Reset()         { *m = ListReviewsRequest{} }
func (m *ListReviewsRequest) String() string { return fmt.Sprintf("ListReviewsRequest{%v}", m) }
func (m *ListReviewsRequest) ProtoMessage()  {}

type ListReviewsResponse struct {
	Reviews []*Review `protobuf:"bytes,1,rep,name=reviews,proto3" json:"reviews,omitempty"`
	Total   int32     `protobuf:"varint,2,opt,name=total,proto3" json:"total,omitempty"`
}

func (m *ListReviewsResponse) Reset()         { *m = ListReviewsResponse{} }
func (m *ListReviewsResponse) String() string { return fmt.Sprintf("ListReviewsResponse{%v}", m) }
func (m *ListReviewsResponse) ProtoMessage()  {}

type UpdateStatusRequest struct {
	ReviewId string `protobuf:"bytes,1,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
	Status   string `protobuf:"bytes,2,opt,name=status,proto3" json:"status,omitempty"`
	UserId   string `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (m *UpdateStatusRequest) Reset()         { *m = UpdateStatusRequest{} }
func (m *UpdateStatusRequest) String() string { return fmt.Sprintf("UpdateStatusRequest{%v}", m) }
func (m *UpdateStatusRequest) ProtoMessage()  {}

type AddCommentRequest struct {
	ReviewId   string `protobuf:"bytes,1,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
	AuthorId   string `protobuf:"bytes,2,opt,name=author_id,json=authorId,proto3" json:"author_id,omitempty"`
	LineNumber int32  `protobuf:"varint,3,opt,name=line_number,json=lineNumber,proto3" json:"line_number,omitempty"`
	Content    string `protobuf:"bytes,4,opt,name=content,proto3" json:"content,omitempty"`
	ParentId   string `protobuf:"bytes,5,opt,name=parent_id,json=parentId,proto3" json:"parent_id,omitempty"`
}

func (m *AddCommentRequest) Reset()         { *m = AddCommentRequest{} }
func (m *AddCommentRequest) String() string { return fmt.Sprintf("AddCommentRequest{%v}", m) }
func (m *AddCommentRequest) ProtoMessage()  {}

type ListCommentsRequest struct {
	ReviewId string `protobuf:"bytes,1,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
}

func (m *ListCommentsRequest) Reset()         { *m = ListCommentsRequest{} }
func (m *ListCommentsRequest) String() string { return fmt.Sprintf("ListCommentsRequest{%v}", m) }
func (m *ListCommentsRequest) ProtoMessage()  {}

type ListCommentsResponse struct {
	Comments []*Comment `protobuf:"bytes,1,rep,name=comments,proto3" json:"comments,omitempty"`
}

func (m *ListCommentsResponse) Reset()         { *m = ListCommentsResponse{} }
func (m *ListCommentsResponse) String() string { return fmt.Sprintf("ListCommentsResponse{%v}", m) }
func (m *ListCommentsResponse) ProtoMessage()  {}

type AddAnalysisResultRequest struct {
	ReviewId   string `protobuf:"bytes,1,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
	LineNumber int32  `protobuf:"varint,2,opt,name=line_number,json=lineNumber,proto3" json:"line_number,omitempty"`
	Severity   string `protobuf:"bytes,3,opt,name=severity,proto3" json:"severity,omitempty"`
	Message    string `protobuf:"bytes,4,opt,name=message,proto3" json:"message,omitempty"`
	RuleName   string `protobuf:"bytes,5,opt,name=rule_name,json=ruleName,proto3" json:"rule_name,omitempty"`
}

func (m *AddAnalysisResultRequest) Reset() { *m = AddAnalysisResultRequest{} }
func (m *AddAnalysisResultRequest) String() string {
	return fmt.Sprintf("AddAnalysisResultRequest{%v}", m)
}
func (m *AddAnalysisResultRequest) ProtoMessage() {}

type Review struct {
	Id           string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Title        string `protobuf:"bytes,2,opt,name=title,proto3" json:"title,omitempty"`
	Description  string `protobuf:"bytes,3,opt,name=description,proto3" json:"description,omitempty"`
	CodeContent  string `protobuf:"bytes,4,opt,name=code_content,json=codeContent,proto3" json:"code_content,omitempty"`
	Language     string `protobuf:"bytes,5,opt,name=language,proto3" json:"language,omitempty"`
	Status       string `protobuf:"bytes,6,opt,name=status,proto3" json:"status,omitempty"`
	AuthorId     string `protobuf:"bytes,7,opt,name=author_id,json=authorId,proto3" json:"author_id,omitempty"`
	AuthorName   string `protobuf:"bytes,8,opt,name=author_name,json=authorName,proto3" json:"author_name,omitempty"`
	CreatedAt    string `protobuf:"bytes,9,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt    string `protobuf:"bytes,10,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	CommentCount int32  `protobuf:"varint,11,opt,name=comment_count,json=commentCount,proto3" json:"comment_count,omitempty"`
}

func (m *Review) Reset()         { *m = Review{} }
func (m *Review) String() string { return fmt.Sprintf("Review{%v}", m) }
func (m *Review) ProtoMessage()  {}

type Comment struct {
	Id         string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	ReviewId   string `protobuf:"bytes,2,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
	AuthorId   string `protobuf:"bytes,3,opt,name=author_id,json=authorId,proto3" json:"author_id,omitempty"`
	AuthorName string `protobuf:"bytes,4,opt,name=author_name,json=authorName,proto3" json:"author_name,omitempty"`
	LineNumber int32  `protobuf:"varint,5,opt,name=line_number,json=lineNumber,proto3" json:"line_number,omitempty"`
	Content    string `protobuf:"bytes,6,opt,name=content,proto3" json:"content,omitempty"`
	ParentId   string `protobuf:"bytes,7,opt,name=parent_id,json=parentId,proto3" json:"parent_id,omitempty"`
	CreatedAt  string `protobuf:"bytes,8,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
}

func (m *Comment) Reset()         { *m = Comment{} }
func (m *Comment) String() string { return fmt.Sprintf("Comment{%v}", m) }
func (m *Comment) ProtoMessage()  {}

type AnalysisResult struct {
	Id         string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	ReviewId   string `protobuf:"bytes,2,opt,name=review_id,json=reviewId,proto3" json:"review_id,omitempty"`
	LineNumber int32  `protobuf:"varint,3,opt,name=line_number,json=lineNumber,proto3" json:"line_number,omitempty"`
	Severity   string `protobuf:"bytes,4,opt,name=severity,proto3" json:"severity,omitempty"`
	Message    string `protobuf:"bytes,5,opt,name=message,proto3" json:"message,omitempty"`
	RuleName   string `protobuf:"bytes,6,opt,name=rule_name,json=ruleName,proto3" json:"rule_name,omitempty"`
	CreatedAt  string `protobuf:"bytes,7,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
}

func (m *AnalysisResult) Reset()         { *m = AnalysisResult{} }
func (m *AnalysisResult) String() string { return fmt.Sprintf("AnalysisResult{%v}", m) }
func (m *AnalysisResult) ProtoMessage()  {}

// Server interface
type ReviewServiceServer interface {
	CreateReview(context.Context, *CreateReviewRequest) (*Review, error)
	GetReview(context.Context, *GetReviewRequest) (*Review, error)
	ListReviews(context.Context, *ListReviewsRequest) (*ListReviewsResponse, error)
	AddComment(context.Context, *AddCommentRequest) (*Comment, error)
	ListComments(context.Context, *ListCommentsRequest) (*ListCommentsResponse, error)
	UpdateReviewStatus(context.Context, *UpdateStatusRequest) (*Review, error)
	AddAnalysisResult(context.Context, *AddAnalysisResultRequest) (*AnalysisResult, error)
}

type UnimplementedReviewServiceServer struct{}

func (UnimplementedReviewServiceServer) CreateReview(context.Context, *CreateReviewRequest) (*Review, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) GetReview(context.Context, *GetReviewRequest) (*Review, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) ListReviews(context.Context, *ListReviewsRequest) (*ListReviewsResponse, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) AddComment(context.Context, *AddCommentRequest) (*Comment, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) ListComments(context.Context, *ListCommentsRequest) (*ListCommentsResponse, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) UpdateReviewStatus(context.Context, *UpdateStatusRequest) (*Review, error) {
	return nil, nil
}
func (UnimplementedReviewServiceServer) AddAnalysisResult(context.Context, *AddAnalysisResultRequest) (*AnalysisResult, error) {
	return nil, nil
}

func RegisterReviewServiceServer(s *grpc.Server, srv ReviewServiceServer) {
	s.RegisterService(&_ReviewService_serviceDesc, srv)
}

var _ReviewService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "review.ReviewService",
	HandlerType: (*ReviewServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateReview", Handler: _ReviewService_CreateReview_Handler},
		{MethodName: "GetReview", Handler: _ReviewService_GetReview_Handler},
		{MethodName: "ListReviews", Handler: _ReviewService_ListReviews_Handler},
		{MethodName: "AddComment", Handler: _ReviewService_AddComment_Handler},
		{MethodName: "ListComments", Handler: _ReviewService_ListComments_Handler},
		{MethodName: "UpdateReviewStatus", Handler: _ReviewService_UpdateReviewStatus_Handler},
		{MethodName: "AddAnalysisResult", Handler: _ReviewService_AddAnalysisResult_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

func _ReviewService_CreateReview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateReviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).CreateReview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/CreateReview"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).CreateReview(ctx, req.(*CreateReviewRequest))
	})
}

func _ReviewService_GetReview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetReviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).GetReview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/GetReview"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).GetReview(ctx, req.(*GetReviewRequest))
	})
}

func _ReviewService_ListReviews_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListReviewsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).ListReviews(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/ListReviews"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).ListReviews(ctx, req.(*ListReviewsRequest))
	})
}

func _ReviewService_AddComment_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddCommentRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).AddComment(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/AddComment"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).AddComment(ctx, req.(*AddCommentRequest))
	})
}

func _ReviewService_ListComments_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListCommentsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).ListComments(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/ListComments"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).ListComments(ctx, req.(*ListCommentsRequest))
	})
}

func _ReviewService_UpdateReviewStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).UpdateReviewStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/UpdateReviewStatus"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).UpdateReviewStatus(ctx, req.(*UpdateStatusRequest))
	})
}

func _ReviewService_AddAnalysisResult_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddAnalysisResultRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ReviewServiceServer).AddAnalysisResult(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/review.ReviewService/AddAnalysisResult"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ReviewServiceServer).AddAnalysisResult(ctx, req.(*AddAnalysisResultRequest))
	})
}
