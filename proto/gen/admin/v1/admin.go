// Package adminv1 contains generated stubs for the Admin gRPC service.
package adminv1

import (
	"context"

	"google.golang.org/grpc"

	commonv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/common/v1"
)

// ----- Messages -----

type InitiatePaymentRequest struct {
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
	Purpose string `json:"purpose"`
}
type InitiatePaymentResponse struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
}

type RequestCertificateRequest struct {
	StudentID string `json:"student_id"`
	Type      string `json:"type"`
}
type RequestCertificateResponse struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}

type UpdateStudentProfileRequest struct {
	UserID    string `json:"user_id"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
}
type UpdateStudentProfileResponse struct {
	OK bool `json:"ok"`
}

type GetAccountBalanceRequest  struct{ UserID string `json:"user_id"` }
type GetAccountBalanceResponse struct {
	Balance  int64  `json:"balance"`
	Currency string `json:"currency"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}
type RegisterResponse struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

type VerifyEmailRequest  struct{ Email, Code string `json:"-"` }
type VerifyEmailResponse struct{ OK bool `json:"ok"` }

// We use explicit-tagged versions because embedding two strings in a struct
// requires per-field tags. Done manually below to avoid Go's struct-tag
// limitation when sharing one tag for two fields.
type VerifyEmailRequestExplicit struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	ExpiresAt    int64          `json:"expires_at"`
	User         commonv1.User  `json:"user"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type LogoutRequest struct {
	UserID string `json:"user_id"`
	JTI    string `json:"jti"`
}
type LogoutResponse struct {
	OK bool `json:"ok"`
}
type MeRequest struct {
	UserID string `json:"user_id"`
}

// ----- Server -----

type AdminServiceServer interface {
	InitiatePayment(context.Context, *InitiatePaymentRequest) (*InitiatePaymentResponse, error)
	RequestCertificate(context.Context, *RequestCertificateRequest) (*RequestCertificateResponse, error)
	UpdateStudentProfile(context.Context, *UpdateStudentProfileRequest) (*UpdateStudentProfileResponse, error)
	GetAccountBalance(context.Context, *GetAccountBalanceRequest) (*GetAccountBalanceResponse, error)

	Register(context.Context, *RegisterRequest) (*RegisterResponse, error)
	VerifyEmail(context.Context, *VerifyEmailRequestExplicit) (*VerifyEmailResponse, error)
	Login(context.Context, *LoginRequest) (*LoginResponse, error)
	Refresh(context.Context, *RefreshRequest) (*LoginResponse, error)
	Logout(context.Context, *LogoutRequest) (*LogoutResponse, error)
	Me(context.Context, *MeRequest) (*commonv1.User, error)
}

const ServiceName = "admin.v1.AdminService"

func RegisterAdminServiceServer(s *grpc.Server, impl AdminServiceServer) {
	s.RegisterService(&serviceDesc, impl)
}

func mkHandler[Req any, Res any](method string, call func(AdminServiceServer, context.Context, *Req) (*Res, error)) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method,
		Handler: func(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
			in := new(Req)
			if err := dec(in); err != nil {
				return nil, err
			}
			if ic == nil {
				return call(srv.(AdminServiceServer), ctx, in)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/" + method}
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return call(srv.(AdminServiceServer), ctx, req.(*Req))
			}
			return ic(ctx, in, info, handler)
		},
	}
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: ServiceName,
	HandlerType: (*AdminServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		mkHandler("InitiatePayment",      func(s AdminServiceServer, c context.Context, r *InitiatePaymentRequest) (*InitiatePaymentResponse, error) { return s.InitiatePayment(c, r) }),
		mkHandler("RequestCertificate",   func(s AdminServiceServer, c context.Context, r *RequestCertificateRequest) (*RequestCertificateResponse, error) { return s.RequestCertificate(c, r) }),
		mkHandler("UpdateStudentProfile", func(s AdminServiceServer, c context.Context, r *UpdateStudentProfileRequest) (*UpdateStudentProfileResponse, error) { return s.UpdateStudentProfile(c, r) }),
		mkHandler("GetAccountBalance",    func(s AdminServiceServer, c context.Context, r *GetAccountBalanceRequest) (*GetAccountBalanceResponse, error) { return s.GetAccountBalance(c, r) }),
		mkHandler("Register",             func(s AdminServiceServer, c context.Context, r *RegisterRequest) (*RegisterResponse, error) { return s.Register(c, r) }),
		mkHandler("VerifyEmail",          func(s AdminServiceServer, c context.Context, r *VerifyEmailRequestExplicit) (*VerifyEmailResponse, error) { return s.VerifyEmail(c, r) }),
		mkHandler("Login",                func(s AdminServiceServer, c context.Context, r *LoginRequest) (*LoginResponse, error) { return s.Login(c, r) }),
		mkHandler("Refresh",              func(s AdminServiceServer, c context.Context, r *RefreshRequest) (*LoginResponse, error) { return s.Refresh(c, r) }),
		mkHandler("Logout",               func(s AdminServiceServer, c context.Context, r *LogoutRequest) (*LogoutResponse, error) { return s.Logout(c, r) }),
		mkHandler("Me",                   func(s AdminServiceServer, c context.Context, r *MeRequest) (*commonv1.User, error) { return s.Me(c, r) }),
	},
	Metadata: "admin/v1/admin.proto",
}

// ----- Client -----

type AdminServiceClient interface {
	InitiatePayment(ctx context.Context, in *InitiatePaymentRequest, opts ...grpc.CallOption) (*InitiatePaymentResponse, error)
	RequestCertificate(ctx context.Context, in *RequestCertificateRequest, opts ...grpc.CallOption) (*RequestCertificateResponse, error)
	UpdateStudentProfile(ctx context.Context, in *UpdateStudentProfileRequest, opts ...grpc.CallOption) (*UpdateStudentProfileResponse, error)
	GetAccountBalance(ctx context.Context, in *GetAccountBalanceRequest, opts ...grpc.CallOption) (*GetAccountBalanceResponse, error)

	Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*RegisterResponse, error)
	VerifyEmail(ctx context.Context, in *VerifyEmailRequestExplicit, opts ...grpc.CallOption) (*VerifyEmailResponse, error)
	Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	Refresh(ctx context.Context, in *RefreshRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	Logout(ctx context.Context, in *LogoutRequest, opts ...grpc.CallOption) (*LogoutResponse, error)
	Me(ctx context.Context, in *MeRequest, opts ...grpc.CallOption) (*commonv1.User, error)
}

type adminServiceClient struct{ cc grpc.ClientConnInterface }

func NewAdminServiceClient(cc grpc.ClientConnInterface) AdminServiceClient { return &adminServiceClient{cc} }

func (c *adminServiceClient) InitiatePayment(ctx context.Context, in *InitiatePaymentRequest, opts ...grpc.CallOption) (*InitiatePaymentResponse, error) {
	out := new(InitiatePaymentResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/InitiatePayment", in, out, opts...)
}
func (c *adminServiceClient) RequestCertificate(ctx context.Context, in *RequestCertificateRequest, opts ...grpc.CallOption) (*RequestCertificateResponse, error) {
	out := new(RequestCertificateResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/RequestCertificate", in, out, opts...)
}
func (c *adminServiceClient) UpdateStudentProfile(ctx context.Context, in *UpdateStudentProfileRequest, opts ...grpc.CallOption) (*UpdateStudentProfileResponse, error) {
	out := new(UpdateStudentProfileResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/UpdateStudentProfile", in, out, opts...)
}
func (c *adminServiceClient) GetAccountBalance(ctx context.Context, in *GetAccountBalanceRequest, opts ...grpc.CallOption) (*GetAccountBalanceResponse, error) {
	out := new(GetAccountBalanceResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/GetAccountBalance", in, out, opts...)
}
func (c *adminServiceClient) Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*RegisterResponse, error) {
	out := new(RegisterResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/Register", in, out, opts...)
}
func (c *adminServiceClient) VerifyEmail(ctx context.Context, in *VerifyEmailRequestExplicit, opts ...grpc.CallOption) (*VerifyEmailResponse, error) {
	out := new(VerifyEmailResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/VerifyEmail", in, out, opts...)
}
func (c *adminServiceClient) Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	out := new(LoginResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/Login", in, out, opts...)
}
func (c *adminServiceClient) Refresh(ctx context.Context, in *RefreshRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	out := new(LoginResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/Refresh", in, out, opts...)
}
func (c *adminServiceClient) Logout(ctx context.Context, in *LogoutRequest, opts ...grpc.CallOption) (*LogoutResponse, error) {
	out := new(LogoutResponse)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/Logout", in, out, opts...)
}
func (c *adminServiceClient) Me(ctx context.Context, in *MeRequest, opts ...grpc.CallOption) (*commonv1.User, error) {
	out := new(commonv1.User)
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/Me", in, out, opts...)
}
