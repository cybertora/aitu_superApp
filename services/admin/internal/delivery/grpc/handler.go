// Package grpc converts protobuf DTOs ↔ domain and delegates to use-cases.
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/common/v1"
	pb "github.com/aitu-superapp/aitu-superapp/proto/gen/admin/v1"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/usecase"
)

// Handler is the gRPC server implementation.
type Handler struct {
	auth *usecase.Auth
	fin  *usecase.Finance
}

// New wires the handler.
func New(auth *usecase.Auth, fin *usecase.Finance) *Handler { return &Handler{auth: auth, fin: fin} }

// ----- Business -----

func (h *Handler) InitiatePayment(ctx context.Context, req *pb.InitiatePaymentRequest) (*pb.InitiatePaymentResponse, error) {
	id, st, err := h.fin.InitiatePayment(ctx, req.UserID, req.Amount, req.Purpose)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &pb.InitiatePaymentResponse{PaymentID: id, Status: st}, nil
}

func (h *Handler) RequestCertificate(ctx context.Context, req *pb.RequestCertificateRequest) (*pb.RequestCertificateResponse, error) {
	id, st, err := h.fin.RequestCertificate(ctx, req.StudentID, req.Type)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &pb.RequestCertificateResponse{RequestID: id, Status: st}, nil
}

func (h *Handler) UpdateStudentProfile(ctx context.Context, req *pb.UpdateStudentProfileRequest) (*pb.UpdateStudentProfileResponse, error) {
	if err := h.fin.UpdateProfile(ctx, req.UserID, req.FullName, req.Phone, req.AvatarURL); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.UpdateStudentProfileResponse{OK: true}, nil
}

func (h *Handler) GetAccountBalance(ctx context.Context, req *pb.GetAccountBalanceRequest) (*pb.GetAccountBalanceResponse, error) {
	acc, err := h.fin.Balance(ctx, req.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.GetAccountBalanceResponse{Balance: acc.Balance, Currency: acc.Currency}, nil
}

// ----- Auth -----

func (h *Handler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	id, err := h.auth.Register(ctx, req.Email, req.Password, req.FullName)
	if err != nil {
		switch err {
		case domain.ErrEmailTaken:
			return nil, status.Error(codes.AlreadyExists, "email already used")
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &pb.RegisterResponse{UserID: id, Message: "verification code sent"}, nil
}

func (h *Handler) VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequestExplicit) (*pb.VerifyEmailResponse, error) {
	if err := h.auth.VerifyEmail(ctx, req.Email, req.Code); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &pb.VerifyEmailResponse{OK: true}, nil
}

func (h *Handler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	res, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	return loginResp(res), nil
}

func (h *Handler) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.LoginResponse, error) {
	res, err := h.auth.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	return loginResp(res), nil
}

func (h *Handler) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := h.auth.Logout(ctx, req.UserID, req.JTI); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.LogoutResponse{OK: true}, nil
}

func (h *Handler) Me(ctx context.Context, req *pb.MeRequest) (*commonv1.User, error) {
	u, err := h.auth.Me(ctx, req.UserID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return &commonv1.User{
		ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role, Status: u.Status, CreatedAt: u.CreatedAt,
	}, nil
}

func loginResp(res *usecase.LoginResult) *pb.LoginResponse {
	return &pb.LoginResponse{
		AccessToken:  res.Pair.AccessToken,
		RefreshToken: res.Pair.RefreshToken,
		ExpiresAt:    res.Pair.ExpiresAt.Unix(),
		User: commonv1.User{
			ID: res.User.ID, Email: res.User.Email, FullName: res.User.FullName,
			Role: res.User.Role, Status: res.User.Status, CreatedAt: res.User.CreatedAt,
		},
	}
}
