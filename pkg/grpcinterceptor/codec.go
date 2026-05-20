// Package grpcinterceptor exposes the JSON codec we register with gRPC and
// the unary interceptors used by both the gateway client and the service
// servers.
package grpcinterceptor

import (
	"encoding/json"

	"google.golang.org/grpc/encoding"
)

// CodecName is the gRPC content-subtype the project speaks.
const CodecName = "json"

type jsonCodec struct{}

func (jsonCodec) Marshal(v any) ([]byte, error)      { return json.Marshal(v) }
func (jsonCodec) Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }
func (jsonCodec) Name() string                       { return CodecName }

// RegisterJSONCodec installs the JSON codec in gRPC's global registry.
// Safe to call multiple times.
func RegisterJSONCodec() { encoding.RegisterCodec(jsonCodec{}) }
