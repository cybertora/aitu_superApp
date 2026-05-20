# Generated gRPC code

Files in this tree are **hand-written stubs** that mirror what
`buf generate` (using `protoc-gen-go` + `protoc-gen-go-grpc`) would produce
from the `.proto` files in `../`.

We keep them in-tree so the project compiles out-of-the-box without requiring
contributors to install `protoc` / `buf` locally. To regenerate from the real
`.proto` files run:

```bash
make proto-gen
```

The wire format is **JSON over gRPC** (custom `Codec` registered in
`pkg/grpcinterceptor`). This keeps zero-dependency on protobuf reflection
while keeping the gRPC plumbing (HTTP/2, streams, interceptors, deadlines).
For a production deployment regenerate to the binary protobuf format.
