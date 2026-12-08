module github.com/zazzcode/VCX-go/notifications

go 1.27

replace github.com/zazzcode/VCX-go/internal/labconfig => ../internal/labconfig

require (
	buf.build/go/protovalidate v1.4.1
	github.com/zazzcode/VCX-go/internal/labconfig v0.0.0
	github.com/zazzcode/VCX-go/internal/labdata v0.0.0
	github.com/zazzcode/VCX-go/internal/labtest v0.0.0
	github.com/zazzcode/VCX-go/internal/labtls v0.0.0
	github.com/zazzcode/VCX-go/internal/rpcauth v0.0.0
	github.com/zazzcode/VCX-go/proto v0.0.0
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
	modernc.org/sqlite v1.64.0
)

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2 // indirect
	cel.dev/cel-go v0.33.2 // indirect
	cel.dev/expr v0.25.3 // indirect
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/ulikunitz/xz v0.5.18 // indirect
	github.com/zazzcode/VCX-go/internal/labnet v0.0.0 // indirect
	github.com/zazzcode/VCX-go/internal/launcher v0.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/exp v0.0.0-20260820142414-ca536658362e // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260819154853-08b0e4226688 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260819154853-08b0e4226688 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/zazzcode/VCX-go/internal/labdata => ../internal/labdata

replace github.com/zazzcode/VCX-go/internal/labtest => ../internal/labtest

replace github.com/zazzcode/VCX-go/internal/labtls => ../internal/labtls

replace github.com/zazzcode/VCX-go/internal/launcher => ../internal/launcher

replace github.com/zazzcode/VCX-go/internal/rpcauth => ../internal/rpcauth

replace github.com/zazzcode/VCX-go/proto => ../proto

replace github.com/zazzcode/VCX-go/internal/labnet => ../internal/labnet
