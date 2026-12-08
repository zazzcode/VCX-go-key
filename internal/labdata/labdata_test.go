package labdata_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
)

// The committed list, as its file holds it: VCX-nestjs's libs/lab-data at the commit it names.
type listUser struct {
	ID               string `json:"id"`
	Email            string `json:"email"`
	DisplayName      string `json:"displayName"`
	Password         string `json:"password"`
	Role             string `json:"role"`
	StartingUsdCents *int64 `json:"startingUsdCents"`
}

type listMarket struct {
	Symbol         string `json:"symbol"`
	BaseAsset      string `json:"baseAsset"`
	QuoteAsset     string `json:"quoteAsset"`
	ReferencePrice string `json:"referencePrice"`
}

type list struct {
	Source struct {
		Repository string `json:"repository"`
		Commit     string `json:"commit"`
		Path       string `json:"path"`
	} `json:"source"`
	LabStart      time.Time    `json:"labStart"`
	Administrator listUser     `json:"administrator"`
	LabUsers      []listUser   `json:"labUsers"`
	LabMarkets    []listMarket `json:"labMarkets"`
}

var (
	userID = regexp.MustCompile(`^u-[a-z]+$`)
	email  = regexp.MustCompile(`^[a-z]+@vcx\.exchange$`)
	price  = regexp.MustCompile(`^\d+\.\d{2}$`)
)

// listed is a user of the package as the list holds one.
func listed(u labdata.User) listUser {
	l := listUser{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Password: u.Password, Role: string(u.Role)}
	if u.Wallet {
		cents := u.StartingUSDCents
		l.StartingUsdCents = &cents
	}
	return l
}

// sameListUser compares two users of the list, a starting balance by its value: absent, or equal.
func sameListUser(a, b listUser) bool {
	switch {
	case a.StartingUsdCents == nil || b.StartingUsdCents == nil:
		if a.StartingUsdCents != b.StartingUsdCents {
			return false
		}
	case *a.StartingUsdCents != *b.StartingUsdCents:
		return false
	}
	a.StartingUsdCents, b.StartingUsdCents = nil, nil
	return a == b
}

func TestEqualsTheListTakenFromVCXNestjs(t *testing.T) {
	// tests/vcx-nestjs-lab-data.json was made from VCX-nestjs's libs/lab-data at the commit it names; the package
	// holds the same users, the same markets and the same moment, field for field.
	raw, err := os.ReadFile(filepath.Join("..", "..", "tests", "vcx-nestjs-lab-data.json"))
	if err != nil {
		t.Fatalf("the committed list: %v", err)
	}
	var want list
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("the committed list does not decode: %v", err)
	}
	if want.Source.Repository != "zazzcode/VCX-nestjs-key" || len(want.Source.Commit) != 40 || want.Source.Path != "libs/lab-data/src/index.ts" {
		t.Errorf("the committed list does not say where it comes from: %+v", want.Source)
	}

	users, markets := labdata.Users(), labdata.Markets()
	if len(users) != len(want.LabUsers) {
		t.Errorf("the package holds %d users; the list holds %d", len(users), len(want.LabUsers))
	}
	for i, u := range want.LabUsers {
		if i >= len(users) {
			break
		}
		if got := listed(users[i]); !sameListUser(got, u) {
			t.Errorf("user %d: the package holds %+v; the list holds %+v", i, got, u)
		}
		if _, ok := labdata.ByID(u.ID); !ok {
			t.Errorf("ByID does not find %s", u.ID)
		}
	}
	if len(want.LabUsers) > 0 && !sameListUser(want.Administrator, want.LabUsers[0]) {
		t.Errorf("the list's administrator is not the first of its users")
	}
	if len(markets) != len(want.LabMarkets) {
		t.Errorf("the package holds %d markets; the list holds %d", len(markets), len(want.LabMarkets))
	}
	for i, m := range want.LabMarkets {
		if i >= len(markets) {
			break
		}
		if got := (listMarket{Symbol: markets[i].Symbol, BaseAsset: markets[i].BaseAsset, QuoteAsset: markets[i].QuoteAsset,
			ReferencePrice: markets[i].ReferencePrice}); got != m {
			t.Errorf("market %d: the package holds %+v; the list holds %+v", i, got, m)
		}
	}
	if !want.LabStart.Equal(labdata.Start) {
		t.Errorf("the package starts at %s; the list at %s", labdata.Start, want.LabStart)
	}
}

func TestTheFakeDataIsFake(t *testing.T) {
	// The rails on the data, whoever fills it: six users with fixed identifiers and distinct emails that name no real
	// person, one administrator without a wallet, five users with a starting balance in whole cents; five markets against
	// the dollar. And a caller's copy is its own.
	users := labdata.Users()
	ids, emails := map[string]bool{}, map[string]bool{}
	admins := 0
	for _, u := range users {
		if !userID.MatchString(u.ID) {
			t.Errorf("%q is not a fixed identifier of a fake user", u.ID)
		}
		if !email.MatchString(u.Email) {
			t.Errorf("%q is not the address of a fake user", u.Email)
		}
		if ids[u.ID] {
			t.Errorf("%s is the identifier of two users", u.ID)
		}
		if emails[u.Email] {
			t.Errorf("%s is the address of two users", u.Email)
		}
		ids[u.ID], emails[u.Email] = true, true
		switch {
		case u.Role == labdata.RoleAdmin:
			admins++
		case u.Role != labdata.RoleUser:
			t.Errorf("%s has the role %q", u.ID, u.Role)
		}
		if u.Wallet && u.StartingUSDCents <= 0 {
			t.Errorf("%s has a wallet that starts at %d cents", u.ID, u.StartingUSDCents)
		}
		if !u.Wallet && u.StartingUSDCents != 0 {
			t.Errorf("%s has no wallet and starts at %d cents", u.ID, u.StartingUSDCents)
		}
	}
	if len(users) != 6 || admins != 1 {
		t.Errorf("%d users, %d of them an administrator; 6 and 1 were expected", len(users), admins)
	}

	symbols := []string{"BTC-USD", "ETH-USD", "SOL-USD", "XRP-USD", "DOGE-USD"}
	markets := labdata.Markets()
	for i, m := range markets {
		symbol := ""
		if i < len(symbols) {
			symbol = symbols[i]
		}
		if m.Symbol != symbol {
			t.Errorf("market %d is %q; %q was expected", i, m.Symbol, symbol)
		}
		if m.QuoteAsset != "USD" || m.BaseAsset != strings.TrimSuffix(m.Symbol, "-USD") || !price.MatchString(m.ReferencePrice) {
			t.Errorf("%s is not a coin against the dollar at a decimal price: %+v", m.Symbol, m)
		}
	}
	if len(markets) != len(symbols) {
		t.Errorf("%d markets; %d were expected", len(markets), len(symbols))
	}

	if _, ok := labdata.ByID("u-nobody"); ok {
		t.Errorf("ByID finds a user who is not one of the fake users")
	}
	users[0].ID, markets[0].ReferencePrice = "u-nobody", "0.01"
	if labdata.Users()[0].ID == "u-nobody" || labdata.Markets()[0].ReferencePrice == "0.01" {
		t.Errorf("a caller's copy changed the package's data")
	}
}
