// Package communityv1 contains generated stubs for the Community gRPC service.
package communityv1

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

// ----- Messages -----

type BookCoworkingSpaceRequest struct {
	SpaceID   string    `json:"space_id"`
	StudentID string    `json:"student_id"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
}
type BookCoworkingSpaceResponse struct {
	BookingID string `json:"booking_id"`
	Status    string `json:"status"`
}

type RegisterForEventRequest struct {
	EventID   string `json:"event_id"`
	StudentID string `json:"student_id"`
}
type RegisterForEventResponse struct {
	RegistrationID string `json:"registration_id"`
	SeatsLeft      int32  `json:"seats_left"`
	NeedsPayment   bool   `json:"needs_payment"`
}

type CreateMarketplaceAdRequest struct {
	SellerID    string `json:"seller_id"`
	Title       string `json:"title"`
	Price       int64  `json:"price"`
	Description string `json:"description"`
}
type CreateMarketplaceAdResponse struct {
	ItemID string `json:"item_id"`
	Status string `json:"status"`
}

type SubmitFeedbackRequest struct {
	StudentID   string `json:"student_id"`
	Text        string `json:"text"`
	IsAnonymous bool   `json:"is_anonymous"`
}
type SubmitFeedbackResponse struct {
	FeedbackID string `json:"feedback_id"`
}

// ----- Server -----

type CommunityServiceServer interface {
	BookCoworkingSpace(context.Context, *BookCoworkingSpaceRequest) (*BookCoworkingSpaceResponse, error)
	RegisterForEvent(context.Context, *RegisterForEventRequest) (*RegisterForEventResponse, error)
	CreateMarketplaceAd(context.Context, *CreateMarketplaceAdRequest) (*CreateMarketplaceAdResponse, error)
	SubmitFeedback(context.Context, *SubmitFeedbackRequest) (*SubmitFeedbackResponse, error)
}

const ServiceName = "community.v1.CommunityService"

func RegisterCommunityServiceServer(s *grpc.Server, impl CommunityServiceServer) {
	s.RegisterService(&serviceDesc, impl)
}

func mkHandler[Req any, Res any](method string, call func(CommunityServiceServer, context.Context, *Req) (*Res, error)) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method,
		Handler: func(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
			in := new(Req)
			if err := dec(in); err != nil {
				return nil, err
			}
			if ic == nil {
				return call(srv.(CommunityServiceServer), ctx, in)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/" + method}
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return call(srv.(CommunityServiceServer), ctx, req.(*Req))
			}
			return ic(ctx, in, info, handler)
		},
	}
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: ServiceName,
	HandlerType: (*CommunityServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		mkHandler("BookCoworkingSpace",  func(s CommunityServiceServer, c context.Context, r *BookCoworkingSpaceRequest) (*BookCoworkingSpaceResponse, error) { return s.BookCoworkingSpace(c, r) }),
		mkHandler("RegisterForEvent",    func(s CommunityServiceServer, c context.Context, r *RegisterForEventRequest) (*RegisterForEventResponse, error) { return s.RegisterForEvent(c, r) }),
		mkHandler("CreateMarketplaceAd", func(s CommunityServiceServer, c context.Context, r *CreateMarketplaceAdRequest) (*CreateMarketplaceAdResponse, error) { return s.CreateMarketplaceAd(c, r) }),
		mkHandler("SubmitFeedback",      func(s CommunityServiceServer, c context.Context, r *SubmitFeedbackRequest) (*SubmitFeedbackResponse, error) { return s.SubmitFeedback(c, r) }),
	},
	Metadata: "community/v1/community.proto",
}

// ----- Client -----

type CommunityServiceClient interface {
	BookCoworkingSpace(ctx context.Context, in *BookCoworkingSpaceRequest, opts ...grpc.CallOption) (*BookCoworkingSpaceResponse, error)
	RegisterForEvent(ctx context.Context, in *RegisterForEventRequest, opts ...grpc.CallOption) (*RegisterForEventResponse, error)
	CreateMarketplaceAd(ctx context.Context, in *CreateMarketplaceAdRequest, opts ...grpc.CallOption) (*CreateMarketplaceAdResponse, error)
	SubmitFeedback(ctx context.Context, in *SubmitFeedbackRequest, opts ...grpc.CallOption) (*SubmitFeedbackResponse, error)
}

type communityServiceClient struct{ cc grpc.ClientConnInterface }

func NewCommunityServiceClient(cc grpc.ClientConnInterface) CommunityServiceClient {
	return &communityServiceClient{cc}
}

func (c *communityServiceClient) BookCoworkingSpace(ctx context.Context, in *BookCoworkingSpaceRequest, opts ...grpc.CallOption) (*BookCoworkingSpaceResponse, error) {
	out := new(BookCoworkingSpaceResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/BookCoworkingSpace", in, out, opts...)
}
func (c *communityServiceClient) RegisterForEvent(ctx context.Context, in *RegisterForEventRequest, opts ...grpc.CallOption) (*RegisterForEventResponse, error) {
	out := new(RegisterForEventResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/RegisterForEvent", in, out, opts...)
}
func (c *communityServiceClient) CreateMarketplaceAd(ctx context.Context, in *CreateMarketplaceAdRequest, opts ...grpc.CallOption) (*CreateMarketplaceAdResponse, error) {
	out := new(CreateMarketplaceAdResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/CreateMarketplaceAd", in, out, opts...)
}
func (c *communityServiceClient) SubmitFeedback(ctx context.Context, in *SubmitFeedbackRequest, opts ...grpc.CallOption) (*SubmitFeedbackResponse, error) {
	out := new(SubmitFeedbackResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/SubmitFeedback", in, out, opts...)
}
