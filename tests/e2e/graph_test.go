//go:build e2e

package e2e

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
)

// The queries of me: the caller with the lists the trading and the notifications services give, the caller with alerts
// alone, and the caller alone.
const (
	me           = `{ me { id email orders { id } alerts { id } } }`
	meWithAlerts = `{ me { id email alerts { id } } }`
	meAlone      = `{ me { id email } }`
)

// A meAnswer is the data of an answer to one of them.
type meAnswer struct {
	Me struct {
		ID     string `json:"id"`
		Email  string `json:"email"`
		Orders []any  `json:"orders"`
		Alerts []any  `json:"alerts"`
	} `json:"me"`
}

// An asking is a query of me and the lists it asks for, each on its path.
type asking struct {
	query string
	lists []string
}

// TestMeIsAnsweredFromAllThreeServicesAndTheirAbsenceIsNamed: with the token of alice, `me` answers her identifier and
// her email as the fake data gives them, and `orders` and `alerts` as empty lists. Nothing of orders or alerts is
// seeded, so an empty list alone shows nothing: that each list came from its service is proven by the service being
// away. The test stops trading and asks again: the answer carries SERVICE_UNAVAILABLE on `me.orders` and on no other
// path, and the caller with alerts is answered without an error. It stops notifications too: the answer carries it on
// `me.orders` and on `me.alerts`, and the caller alone is answered without an error. The three fields are non-null in
// the schema, so an answer that carries such an error holds no data: by the rule of GraphQL, the error nulls the field
// it is on and what holds it. Each answer is the honest one to a safe input of a caller entitled to it.
func TestMeIsAnsweredFromAllThreeServicesAndTheirAbsenceIsNamed(t *testing.T) {
	h := start(t)
	alice, ok := labdata.ByID("u-alice")
	if !ok {
		t.Fatal("the fake data has no alice")
	}
	token := h.token(t, alice)

	// answered asks for the caller and reads her, each list asked for empty, and no error.
	answered := func(ask asking) {
		t.Helper()
		got := h.query(t, token, ask.query)
		var data meAnswer
		if err := json.Unmarshal(got.Data, &data); err != nil {
			t.Fatalf("%s: the data does not read as the answer of me: %v; the errors are %+v", ask.query, err, got.Errors)
		}
		if data.Me.ID != alice.ID || data.Me.Email != alice.Email {
			t.Errorf("%s: me answers %q and %q, not the identifier and the email of alice", ask.query, data.Me.ID, data.Me.Email)
		}
		for _, path := range ask.lists {
			held := map[string][]any{"me.orders": data.Me.Orders, "me.alerts": data.Me.Alerts}[path]
			if len(held) != 0 {
				t.Errorf("%s: %s is answered %v, not an empty list", ask.query, path, held)
			}
		}
		if len(got.Errors) != 0 {
			t.Errorf("%s: the answer carries errors: %+v", ask.query, got.Errors)
		}
	}
	// away asks for the caller with both lists, and reads an error on each path of the services that are away, with the
	// code of a service that does not answer, and an error on no other path.
	away := func(what string, absent ...string) {
		t.Helper()
		got := h.query(t, token, me)
		var paths []string
		for _, one := range got.Errors {
			path := strings.Join(one.Path, ".")
			paths = append(paths, path)
			code, _ := one.Extensions["code"].(string)
			if !slices.Contains(absent, path) || code != "SERVICE_UNAVAILABLE" {
				t.Errorf("%s: the answer carries an error on %q with the code %q: %q", what, path, code, one.Message)
			}
		}
		slices.Sort(paths)
		if !slices.Equal(paths, absent) {
			t.Errorf("%s: the errors of the answer are on %q, not on %q alone", what, paths, absent)
		}
	}

	answered(asking{query: me, lists: []string{"me.orders", "me.alerts"}})
	h.stop(t, labconfig.Trading)
	away("with trading stopped", "me.orders")
	answered(asking{query: meWithAlerts, lists: []string{"me.alerts"}})
	h.stop(t, labconfig.Notifications)
	away("with notifications stopped too", "me.alerts", "me.orders")
	answered(asking{query: meAlone})
}
