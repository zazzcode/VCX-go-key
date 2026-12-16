package labtest

import (
	"testing"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// TestTheHarnessProbesAsTheLauncherDoes: Launcher is a client connection holding the launcher's certificate, as the
// probe that waited for the service is. Health is answered over it; and nothing else is, the stand-in's table keeping
// every other method from the launcher, the run's token in its hand notwithstanding. The connection is the test's to
// close.
func TestTheHarnessProbesAsTheLauncherDoes(t *testing.T) {
	h := started(t)
	probe, err := h.Launcher()
	if err != nil {
		t.Fatalf("Launcher: %v", err)
	}
	defer probe.Close()
	answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
	if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("the probe is not answered SERVING: %v, %v", answer, err)
	}
	_, err = commonv1.NewLabClient(probe).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
	if code := status.Code(err); code != codes.PermissionDenied {
		t.Errorf("the launcher's call to Lab/Health is answered %s, not PermissionDenied", code)
	}
}
