// Package client owns the gRPC client connections to the three internal services.
package client

import (
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pkggrpc "github.com/aitu-superapp/aitu-superapp/pkg/grpcinterceptor"

	adminv1     "github.com/aitu-superapp/aitu-superapp/proto/gen/admin/v1"
	communityv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/community/v1"
	educationv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/education/v1"
)

// Clients bundles the three service clients + their underlying connections.
type Clients struct {
	Edu       educationv1.EducationServiceClient
	Admin     adminv1.AdminServiceClient
	Community communityv1.CommunityServiceClient

	conns []*grpc.ClientConn
}

// Close closes all underlying gRPC connections.
func (c *Clients) Close() {
	for _, cc := range c.conns {
		_ = cc.Close()
	}
}

// Dial connects to all three services using the JSON codec.
func Dial() (*Clients, error) {
	pkggrpc.RegisterJSONCodec()

	eduConn, err := dial(os.Getenv("EDUCATION_GRPC_ADDR"))
	if err != nil {
		return nil, err
	}
	admConn, err := dial(os.Getenv("ADMIN_GRPC_ADDR"))
	if err != nil {
		return nil, err
	}
	comConn, err := dial(os.Getenv("COMMUNITY_GRPC_ADDR"))
	if err != nil {
		return nil, err
	}
	return &Clients{
		Edu:       educationv1.NewEducationServiceClient(eduConn),
		Admin:     adminv1.NewAdminServiceClient(admConn),
		Community: communityv1.NewCommunityServiceClient(comConn),
		conns:     []*grpc.ClientConn{eduConn, admConn, comConn},
	}, nil
}

func dial(addr string) (*grpc.ClientConn, error) {
	if addr == "" {
		addr = "localhost:50051"
	}
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype(pkggrpc.CodecName)),
		grpc.WithIdleTimeout(5*time.Minute),
	)
}
