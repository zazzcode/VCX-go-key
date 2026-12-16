module github.com/zazzcode/VCX-go/gateway

go 1.27

replace github.com/zazzcode/VCX-go/internal/labconfig => ../internal/labconfig

replace github.com/zazzcode/VCX-go/internal/labdata => ../internal/labdata

replace github.com/zazzcode/VCX-go/internal/labnet => ../internal/labnet

replace github.com/zazzcode/VCX-go/internal/labtest => ../internal/labtest

replace github.com/zazzcode/VCX-go/internal/labtls => ../internal/labtls

replace github.com/zazzcode/VCX-go/internal/launcher => ../internal/launcher

replace github.com/zazzcode/VCX-go/internal/rpcauth => ../internal/rpcauth

replace github.com/zazzcode/VCX-go/proto => ../proto

tool github.com/99designs/gqlgen

require (
	github.com/99designs/gqlgen v0.17.98
	github.com/vektah/gqlparser/v2 v2.5.64
	github.com/zazzcode/VCX-go/internal/labconfig v0.0.0
	github.com/zazzcode/VCX-go/internal/labdata v0.0.0
	github.com/zazzcode/VCX-go/internal/labnet v0.0.0
	github.com/zazzcode/VCX-go/internal/labtest v0.0.0
	github.com/zazzcode/VCX-go/internal/labtls v0.0.0
	github.com/zazzcode/VCX-go/internal/launcher v0.0.0
	github.com/zazzcode/VCX-go/internal/rpcauth v0.0.0
	github.com/zazzcode/VCX-go/proto v0.0.0
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2 // indirect
	github.com/agnivade/levenshtein v1.2.2 // indirect
	github.com/coder/websocket v1.8.15 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/sosodev/duration v1.4.0 // indirect
	github.com/ulikunitz/xz v0.5.18 // indirect
	github.com/urfave/cli/v3 v3.14.0 // indirect
	golang.org/x/mod v0.42.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
)
