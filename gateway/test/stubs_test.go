package test

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// recordedCall captures one RPC arrival at a stub service: method, incoming metadata, and request.
type recordedCall struct {
	Method string
	MD     metadata.MD
	Req    any
}

// newStubBase is the base of a stub of the service named, on the engine named.
func newStubBase(name, engine string) stubBase {
	return stubBase{name: name, engine: engine, storeUp: true, arrivals: map[string]int{}, ended: make(chan error, 4)}
}

type stubBase struct {
	commonv1.UnimplementedLabServer
	name      string
	engine    string
	mu        sync.Mutex
	calls     []recordedCall
	arrivals  map[string]int // by method, each RPC that reached the stub: the chains' refusals among them
	storeUp   bool
	healthErr error
	resetErr  error
	server    *grpc.Server
	port      int
	ended     chan error // how the context of a call ended, from each handler that waited for it
}

func (b *stubBase) record(ctx context.Context, method string, req any) {
	md, _ := metadata.FromIncomingContext(ctx)
	b.mu.Lock()
	b.calls = append(b.calls, recordedCall{Method: method, MD: md.Copy(), Req: req})
	b.mu.Unlock()
}

func (b *stubBase) Calls() []recordedCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]recordedCall, len(b.calls))
	copy(out, b.calls)
	return out
}

// ResetCalls forgets the calls recorded and the arrivals counted.
func (b *stubBase) ResetCalls() {
	b.mu.Lock()
	b.calls = nil
	clear(b.arrivals)
	b.mu.Unlock()
}

// arriving is an interceptor of the stub's server, before its chains: it counts each RPC that reaches the stub, a call
// the chains refuse among them, which its handler then never records.
func (b *stubBase) arriving() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		b.mu.Lock()
		b.arrivals[info.FullMethod]++
		b.mu.Unlock()
		return next(ctx, req)
	}
}

// Arrivals is how many RPCs reached the stub for the method.
func (b *stubBase) Arrivals(method string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.arrivals[method]
}

// sawEnd is the report of a handler that waited for the context of its call and saw it end: how the context ended.
func (b *stubBase) sawEnd(err error) {
	select {
	case b.ended <- err:
	default:
	}
}

// awaitEnd waits up to three seconds for the report of a handler that waited for its context, and answers how the
// context ended; ok is false when no report came.
func (b *stubBase) awaitEnd() (err error, ok bool) {
	select {
	case err = <-b.ended:
		return err, true
	case <-time.After(3 * time.Second):
		return nil, false
	}
}

func (b *stubBase) Health(ctx context.Context, req *commonv1.HealthRequest) (*commonv1.HealthResponse, error) {
	b.record(ctx, commonv1.Lab_Health_FullMethodName, req)
	b.mu.Lock()
	err, up := b.healthErr, b.storeUp
	b.mu.Unlock()
	if err != nil {
		return nil, err
	}
	storeStatus := commonv1.ServingStatus_SERVING_STATUS_SERVING
	if !up {
		storeStatus = commonv1.ServingStatus_SERVING_STATUS_NOT_SERVING
	}
	return &commonv1.HealthResponse{
		Entries: []*commonv1.HealthEntry{
			{Name: b.name, Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
			{Name: b.engine, Status: storeStatus},
		},
	}, nil
}

func (b *stubBase) Reset(ctx context.Context, req *commonv1.ResetRequest) (*commonv1.ResetResponse, error) {
	b.record(ctx, commonv1.Lab_Reset_FullMethodName, req)
	b.mu.Lock()
	err := b.resetErr
	b.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &commonv1.ResetResponse{Records: 1}, nil
}

type accountsStub struct {
	stubBase
	accountsv1.UnimplementedAccountsServer
	currentUserErr error
	getUserErr     error
}

func (s *accountsStub) CurrentUser(ctx context.Context, req *accountsv1.CurrentUserRequest) (*accountsv1.User, error) {
	s.record(ctx, accountsv1.Accounts_CurrentUser_FullMethodName, req)
	s.mu.Lock()
	err := s.currentUserErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return stubUser(claims.Subject, claims.Role), nil
}

func (s *accountsStub) GetUser(ctx context.Context, req *accountsv1.GetUserRequest) (*accountsv1.User, error) {
	s.record(ctx, accountsv1.Accounts_GetUser_FullMethodName, req)
	s.mu.Lock()
	err := s.getUserErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	if claims.Role != string(labdata.RoleAdmin) {
		return nil, rpcauth.PermissionDenied()
	}
	return stubUser(req.GetId(), string(labdata.RoleUser)), nil
}

func stubUser(id, role string) *accountsv1.User {
	prefs, _ := structpb.NewStruct(map[string]any{"theme": "dark", "currency": "USD"})
	r := accountsv1.Role_ROLE_USER
	email := "alice@vcx.exchange"
	name := "Alice"
	if role == string(labdata.RoleAdmin) || id == "u-admin" {
		r = accountsv1.Role_ROLE_ADMIN
		email = "admin@vcx.exchange"
		name = "Admin"
	}
	return &accountsv1.User{
		Id:          id,
		Email:       email,
		DisplayName: name,
		Role:        r,
		Preferences: &commonv1.Json{Value: structpb.NewStructValue(prefs)},
		CreatedAt:   timestamppb.New(labdata.Start),
	}
}

type tradingStub struct {
	stubBase
	tradingv1.UnimplementedTradingServer
	listMarketsErr error
	userOrdersErr  error
	hangMarkets    bool
	orders         []*tradingv1.Order
}

func (s *tradingStub) ListMarkets(ctx context.Context, req *tradingv1.ListMarketsRequest) (*tradingv1.ListMarketsResponse, error) {
	s.record(ctx, tradingv1.Trading_ListMarkets_FullMethodName, req)
	s.mu.Lock()
	hang, err := s.hangMarkets, s.listMarketsErr
	s.mu.Unlock()
	if hang {
		<-ctx.Done()
		s.sawEnd(ctx.Err())
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	return &tradingv1.ListMarketsResponse{
		Markets: []*tradingv1.Market{
			{
				Symbol:         "BTC-USD",
				BaseAsset:      "BTC",
				QuoteAsset:     "USD",
				ReferencePrice: &commonv1.Decimal{Value: "65000.00"},
				TickedAt:       timestamppb.New(labdata.Start),
			},
		},
	}, nil
}

func (s *tradingStub) UserOrders(ctx context.Context, req *tradingv1.UserOrdersRequest) (*tradingv1.UserOrdersResponse, error) {
	s.record(ctx, tradingv1.Trading_UserOrders_FullMethodName, req)
	s.mu.Lock()
	err, orders := s.userOrdersErr, s.orders
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &tradingv1.UserOrdersResponse{Orders: orders}, nil
}

type notificationsStub struct {
	stubBase
	notificationsv1.UnimplementedNotificationsServer
	listAnnErr    error
	userAlertsErr error
	alerts        []*notificationsv1.Alert
}

func (s *notificationsStub) ListAnnouncements(ctx context.Context, req *notificationsv1.ListAnnouncementsRequest) (*notificationsv1.ListAnnouncementsResponse, error) {
	s.record(ctx, notificationsv1.Notifications_ListAnnouncements_FullMethodName, req)
	s.mu.Lock()
	err := s.listAnnErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &notificationsv1.ListAnnouncementsResponse{
		Announcements: []*notificationsv1.Announcement{
			{
				Id:        "1",
				Title:     "Welcome to VCX",
				Body:      "This is a sample exchange.",
				AuthorId:  "u-admin",
				CreatedAt: timestamppb.New(labdata.Start),
			},
		},
	}, nil
}

func (s *notificationsStub) UserAlerts(ctx context.Context, req *notificationsv1.UserAlertsRequest) (*notificationsv1.UserAlertsResponse, error) {
	s.record(ctx, notificationsv1.Notifications_UserAlerts_FullMethodName, req)
	s.mu.Lock()
	err, alerts := s.userAlertsErr, s.alerts
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &notificationsv1.UserAlertsResponse{Alerts: alerts}, nil
}
