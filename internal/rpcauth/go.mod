module github.com/zazzcode/VCX-go/internal/rpcauth

go 1.27

require (
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/zazzcode/VCX-go/internal/labtls v0.0.0
	github.com/zazzcode/VCX-go/proto v0.0.0
	google.golang.org/grpc v1.85.0
)

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/zazzcode/VCX-go/internal/labtls => ../labtls

replace github.com/zazzcode/VCX-go/proto => ../../proto
