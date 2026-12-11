module github.com/zazzcode/VCX-go/internal/launcher

go 1.27

require (
	github.com/ulikunitz/xz v0.5.18
	github.com/zazzcode/VCX-go/internal/labconfig v0.0.0
	github.com/zazzcode/VCX-go/internal/labnet v0.0.0
	github.com/zazzcode/VCX-go/internal/labtls v0.0.0
)

replace github.com/zazzcode/VCX-go/internal/labconfig => ../labconfig

replace github.com/zazzcode/VCX-go/internal/labtls => ../labtls

replace github.com/zazzcode/VCX-go/internal/labnet => ../labnet
