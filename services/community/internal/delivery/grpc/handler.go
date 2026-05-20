// Package grpc converts protobuf DTOs ↔ domain and delegates to use-cases.
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/aitu-superapp/aitu-superapp/proto/gen/community/v1"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/usecase"
)

// Handler is the Community gRPC server.
type Handler struct{ uc *usecase.Community }

// New wires the handler.
func New(uc *usecase.Community) *Handler { return &Handler{uc: uc} }

func (h *Handler) BookCoworkingSpace(ctx context.Context, req *pb.BookCoworkingSpaceRequest) (*pb.BookCoworkingSpaceResponse, error) {
	id, err := h.uc.BookCoworkingSpace(ctx, domain.Booking{
		SpaceID: req.SpaceID, StudentID: req.StudentID,
		StartsAt: req.StartAt, EndsAt: req.EndAt,
	})
	if err != nil {
		switch err {
		case domain.ErrTimeBusy:
			return nil, status.Error(codes.AlreadyExists, "time slot busy")
		case domain.ErrLockBusy:
			return nil, status.Error(codes.Unavailable, "concurrent booking, retry")
		default:
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}
	return &pb.BookCoworkingSpaceResponse{BookingID: id, Status: "confirmed"}, nil
}

func (h *Handler) RegisterForEvent(ctx context.Context, req *pb.RegisterForEventRequest) (*pb.RegisterForEventResponse, error) {
	res, err := h.uc.RegisterForEvent(ctx, req.EventID, req.StudentID)
	if err != nil {
		switch err {
		case domain.ErrEventFull:
			return nil, status.Error(codes.ResourceExhausted, "event full")
		case domain.ErrNotFound:
			return nil, status.Error(codes.NotFound, "event not found")
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &pb.RegisterForEventResponse{
		RegistrationID: res.RegistrationID,
		SeatsLeft:      res.SeatsLeft,
		NeedsPayment:   res.NeedsPayment,
	}, nil
}

func (h *Handler) CreateMarketplaceAd(ctx context.Context, req *pb.CreateMarketplaceAdRequest) (*pb.CreateMarketplaceAdResponse, error) {
	res, err := h.uc.CreateMarketplaceAd(ctx, req.SellerID, req.Title, req.Price, req.Description)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &pb.CreateMarketplaceAdResponse{ItemID: res.ItemID, Status: res.Status}, nil
}

func (h *Handler) SubmitFeedback(ctx context.Context, req *pb.SubmitFeedbackRequest) (*pb.SubmitFeedbackResponse, error) {
	id, err := h.uc.SubmitFeedback(ctx, req.StudentID, req.Text, req.IsAnonymous)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.SubmitFeedbackResponse{FeedbackID: id}, nil
}
