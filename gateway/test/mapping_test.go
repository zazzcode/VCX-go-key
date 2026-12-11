package test

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labtest"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// TestAnsweringGraphQLOperations proves every answering GraphQL query and join calls its specification's RPC with the
// expected request and maps the reply into VCX-nestjs's schema shapes (the join of me across the three services among them).
func TestAnsweringGraphQLOperations(t *testing.T) {
	r := startGateway(t)
	memo := "limit note"
	label := "btc alert"
	r.trading.orders = []*tradingv1.Order{{
		Id: "ord-1", UserId: "u-alice", Symbol: "BTC-USD",
		Side: tradingv1.Side_SIDE_BUY, Type: tradingv1.OrderType_ORDER_TYPE_LIMIT, Status: tradingv1.OrderStatus_ORDER_STATUS_OPEN,
		LimitPrice: &commonv1.Decimal{Value: "60000.00"}, Quantity: &commonv1.Decimal{Value: "0.10"},
		Memo: &memo, CreatedAt: timestamppb.New(labdata.Start),
	}}
	r.notifications.alerts = []*notificationsv1.Alert{{
		Id: "al-1", UserId: "u-alice", Symbol: "BTC-USD",
		Direction: notificationsv1.AlertDirection_ALERT_DIRECTION_ABOVE,
		Threshold: &commonv1.Decimal{Value: "70000.00"}, Label: &label, Enabled: true,
		CreatedAt: timestamppb.New(labdata.Start),
	}}
	r.accounts.ResetCalls()
	r.trading.ResetCalls()
	r.notifications.ResetCalls()

	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := r.Token("u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}

	// me { id email orders { id } alerts { id } } is answered from all three services.
	status, resp := r.doGraphQL(t, aliceToken, `{ me { id email displayName role preferences createdAt orders { id symbol side type status limitPrice quantity memo } alerts { id symbol direction threshold label enabled } } }`, nil)
	if status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("me join: HTTP %d, errors=%+v", status, resp.Errors)
	}
	var meData struct {
		Me struct {
			ID     string         `json:"id"`
			Email  string         `json:"email"`
			Role   string         `json:"role"`
			Prefs  map[string]any `json:"preferences"`
			Orders []struct {
				ID     string `json:"id"`
				Symbol string `json:"symbol"`
				Memo   string `json:"memo"`
			} `json:"orders"`
			Alerts []struct {
				ID        string `json:"id"`
				Direction string `json:"direction"`
				Threshold string `json:"threshold"`
			} `json:"alerts"`
		} `json:"me"`
	}
	if err := json.Unmarshal(resp.Data, &meData); err != nil {
		t.Fatal(err)
	}
	if meData.Me.ID != "u-alice" || meData.Me.Email != "alice@vcx.exchange" || meData.Me.Role != "USER" {
		t.Errorf("unexpected me: %+v", meData.Me)
	}
	if len(meData.Me.Orders) != 1 || meData.Me.Orders[0].ID != "ord-1" || meData.Me.Orders[0].Memo != "limit note" {
		t.Errorf("unexpected orders: %+v", meData.Me.Orders)
	}
	if len(meData.Me.Alerts) != 1 || meData.Me.Alerts[0].ID != "al-1" || meData.Me.Alerts[0].Direction != "ABOVE" || meData.Me.Alerts[0].Threshold != "70000.00" {
		t.Errorf("unexpected alerts: %+v", meData.Me.Alerts)
	}
	if calls := r.trading.Calls(); len(calls) != 1 || calls[0].Method != tradingv1.Trading_UserOrders_FullMethodName || calls[0].Req.(*tradingv1.UserOrdersRequest).GetUserId() != "u-alice" {
		t.Errorf("trading calls = %+v", calls)
	}
	if calls := r.notifications.Calls(); len(calls) != 1 || calls[0].Method != notificationsv1.Notifications_UserAlerts_FullMethodName || calls[0].Req.(*notificationsv1.UserAlertsRequest).GetUserId() != "u-alice" {
		t.Errorf("notifications calls = %+v", calls)
	}

	// user(id) as admin
	status, resp = r.doGraphQL(t, adminToken, `query($id: ID!) { user(id: $id) { id email } }`, map[string]any{"id": "u-bob"})
	if status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("user(id): HTTP %d, errors=%+v", status, resp.Errors)
	}
	var userData struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(resp.Data, &userData); err != nil || userData.User.ID != "u-bob" {
		t.Errorf("unexpected user(id) data: %s, err=%v", resp.Data, err)
	}
	accCalls := r.accounts.Calls()
	if len(accCalls) < 2 || accCalls[len(accCalls)-1].Method != accountsv1.Accounts_GetUser_FullMethodName || accCalls[len(accCalls)-1].Req.(*accountsv1.GetUserRequest).GetId() != "u-bob" {
		t.Errorf("expected GetUser(u-bob) call, got %+v", accCalls)
	}

	// markets(q)
	status, resp = r.doGraphQL(t, "", `query($q: String) { markets(q: $q) { symbol baseAsset quoteAsset referencePrice tickedAt } }`, map[string]any{"q": "BTC"})
	if status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("markets: HTTP %d, errors=%+v", status, resp.Errors)
	}
	var mktData struct {
		Markets []struct {
			Symbol         string `json:"symbol"`
			ReferencePrice string `json:"referencePrice"`
		} `json:"markets"`
	}
	if err := json.Unmarshal(resp.Data, &mktData); err != nil || len(mktData.Markets) != 1 || mktData.Markets[0].ReferencePrice != "65000.00" {
		t.Errorf("unexpected markets data: %s", resp.Data)
	}
	trdCalls := r.trading.Calls()
	if trdCalls[len(trdCalls)-1].Method != tradingv1.Trading_ListMarkets_FullMethodName || trdCalls[len(trdCalls)-1].Req.(*tradingv1.ListMarketsRequest).GetSymbol() != "BTC" {
		t.Errorf("expected ListMarkets(BTC), got %+v", trdCalls[len(trdCalls)-1])
	}

	// announcements
	status, resp = r.doGraphQL(t, "", `{ announcements { id title body authorId createdAt sentAt } }`, nil)
	if status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("announcements: HTTP %d, errors=%+v", status, resp.Errors)
	}
	var annData struct {
		Announcements []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"announcements"`
	}
	if err := json.Unmarshal(resp.Data, &annData); err != nil || len(annData.Announcements) != 1 || annData.Announcements[0].Title != "Welcome to VCX" {
		t.Errorf("unexpected announcements data: %s", resp.Data)
	}

	r.closed(t)
}

// TestAnsweringRESTOperations proves the pattern REST routes call their RPCs and answer VCX-nestjs's JSON shapes.
func TestAnsweringRESTOperations(t *testing.T) {
	r := startGateway(t)
	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}

	code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/profile/me", map[string]string{"Authorization": "Bearer " + aliceToken}, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/v1/profile/me: HTTP %d, body=%s", code, body)
	}
	var prof struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := json.Unmarshal(body, &prof); err != nil || prof.ID != "u-alice" || prof.Email != "alice@vcx.exchange" || prof.Role != "USER" {
		t.Errorf("unexpected profile/me body: %s", body)
	}

	for _, path := range []string{"/api/v1/markets/ticker", "/api/v1/partner/ticker"} {
		code, _, body = r.doRequest(t, t.Context(), http.MethodGet, path, nil, nil)
		if code != http.StatusOK {
			t.Fatalf("GET %s: HTTP %d, body=%s", path, code, body)
		}
		var tick struct {
			Markets []struct {
				Symbol         string `json:"symbol"`
				ReferencePrice string `json:"referencePrice"`
			} `json:"markets"`
		}
		if err := json.Unmarshal(body, &tick); err != nil || len(tick.Markets) != 1 || tick.Markets[0].Symbol != "BTC-USD" || tick.Markets[0].ReferencePrice != "65000.00" {
			t.Errorf("GET %s unexpected body: %s", path, body)
		}
	}

	code, _, body = r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/announcements", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/v1/announcements: HTTP %d, body=%s", code, body)
	}
	var anns []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(body, &anns); err != nil || len(anns) != 1 || anns[0].ID != "1" || anns[0].Title != "Welcome to VCX" {
		t.Errorf("unexpected announcements body: %s", body)
	}

	r.closed(t)
}

// TestStubOperationsAnswerNotImplemented proves unimplemented GraphQL fields and REST routes return NOT_IMPLEMENTED / 501
// in VCX-nestjs's error shape and make zero calls to backend services.
func TestStubOperationsAnswerNotImplemented(t *testing.T) {
	r := startGateway(t)
	r.accounts.ResetCalls()
	r.trading.ResetCalls()
	r.notifications.ResetCalls()

	for _, q := range []string{
		`{ wallet { id } }`,
		`{ whoAmI { id } }`,
		`mutation { withdrawFast(amount: "10.00") { id } }`,
		`mutation { fetchAlertFeed(url: "http://127.0.0.1:4010/feed") { id } }`,
	} {
		code, resp := r.doGraphQL(t, "", q, nil)
		if code != http.StatusOK || len(resp.Errors) == 0 || resp.Errors[0].Message != "Not implemented" || resp.Errors[0].Extensions["code"] != "NOT_IMPLEMENTED" {
			t.Errorf("stub query %s: HTTP %d, errors=%+v", q, code, resp.Errors)
		}
	}

	stubRoutes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/auth/sign-in"},
		{http.MethodGet, "/api/v1/me/summary"},
		{http.MethodDelete, "/api/v1/admin/sessions/u-alice"},
		{http.MethodGet, "/api/v1/announcements/1"},
		{http.MethodGet, "/api/v1/announcements/1.html"},
		{http.MethodGet, "/api/v1/announcements/1/page"},
		{http.MethodGet, "/api/v1/profile/documents/by-name/a.png"},
		{http.MethodGet, "/api/v1/profile/documents/file/a.png"},
		{http.MethodGet, "/api/v1/profile/documents/1/image"},
		{http.MethodGet, "/api/v1/profile/documents/1/view"},
		{http.MethodPost, "/api/v1/reports/bundle"},
		{http.MethodPost, "/api/v1/alerts/import.gz"},
		{http.MethodGet, "/docs"},
		{http.MethodGet, "/docs/json"},
		{http.MethodGet, "/debug/pprof/"},
		{http.MethodGet, "/debug/pprof/cmdline"},
	}
	for _, sr := range stubRoutes {
		code, _, body := r.doRequest(t, t.Context(), sr.method, sr.path, nil, nil)
		if code != http.StatusNotImplemented {
			t.Errorf("%s %s: HTTP %d, want 501; body=%s", sr.method, sr.path, code, body)
			continue
		}
		var eb struct {
			StatusCode int    `json:"statusCode"`
			Message    string `json:"message"`
			Error      string `json:"error"`
		}
		if err := json.Unmarshal(body, &eb); err != nil || eb.StatusCode != 501 || eb.Message != "Not implemented" || eb.Error != "Not Implemented" {
			t.Errorf("%s %s: unexpected 501 body: %s", sr.method, sr.path, body)
		}
	}

	if len(r.accounts.Calls()) != 0 || len(r.trading.Calls()) != 0 || len(r.notifications.Calls()) != 0 {
		t.Errorf("stubs made backend calls: accounts=%d trading=%d notifications=%d",
			len(r.accounts.Calls()), len(r.trading.Calls()), len(r.notifications.Calls()))
	}

	r.closed(t)
}

// TestListenerIsOnLoopback proves the gateway binds 127.0.0.1 alone and stops cleanly.
func TestListenerIsOnLoopback(t *testing.T) {
	r := startGateway(t)
	host, port, err := net.SplitHostPort(r.Addr())
	if err != nil || host != labconfig.Loopback {
		t.Errorf("gateway listens on %q, expected %s", r.Addr(), labconfig.Loopback)
	}
	if elsewhere := labtest.ReachedElsewhere(t, port); len(elsewhere) > 0 {
		t.Errorf("gateway reachable off loopback on %v", elsewhere)
	}
	r.closed(t)
}
