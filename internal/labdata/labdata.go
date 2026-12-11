// Package labdata holds the fake data every service's seed refers to: the fixed identifiers of the fake users and the
// markets' starting prices. A wallet in trading belongs to u-alice, and so does the user in accounts, without either
// asking the other. All of it is invented; none of it is a real person's.
//
// The values are the first lab's (VCX-nestjs, libs/lab-data), so that a request written for one lab finds the same data
// in the other. A test compares this package with the list taken from there, tests/vcx-nestjs-lab-data.json.
package labdata

import (
	"slices"
	"time"
)

// A Role is what a user may do in the lab.
type Role string

// The two roles: the administrator's and every other user's.
const (
	RoleAdmin Role = "ADMIN"
	RoleUser  Role = "USER"
)

// A User is one of the fake users.
type User struct {
	ID               string
	Email            string
	DisplayName      string
	Password         string
	Role             Role
	Wallet           bool  // whether the user has a wallet: the administrator has none
	StartingUSDCents int64 // the starting dollars, in cents; zero for a user with no wallet
}

// A Market is one coin against the dollar, and where its price starts.
type Market struct {
	Symbol         string
	BaseAsset      string
	QuoteAsset     string
	ReferencePrice string // a decimal string: the reference price of one base asset in the quote asset
}

// Start is the one moment every record of the fake data is stamped with, so that every run is identical.
var Start = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// The balances differ on purpose, so that reading or changing another user's wallet then shows.
var users = []User{
	{ID: "u-admin", Email: "admin@vcx.exchange", DisplayName: "Admin", Password: "admin-lab-only", Role: RoleAdmin},
	{ID: "u-alice", Email: "alice@vcx.exchange", DisplayName: "Alice", Password: "alice-lab-only", Role: RoleUser, Wallet: true, StartingUSDCents: 1_000_000},
	{ID: "u-bob", Email: "bob@vcx.exchange", DisplayName: "Bob", Password: "bob-lab-only", Role: RoleUser, Wallet: true, StartingUSDCents: 500_000},
	{ID: "u-carol", Email: "carol@vcx.exchange", DisplayName: "Carol", Password: "carol-lab-only", Role: RoleUser, Wallet: true, StartingUSDCents: 250_000},
	{ID: "u-dave", Email: "dave@vcx.exchange", DisplayName: "Dave", Password: "dave-lab-only", Role: RoleUser, Wallet: true, StartingUSDCents: 100_000},
	{ID: "u-erin", Email: "erin@vcx.exchange", DisplayName: "Erin", Password: "erin-lab-only", Role: RoleUser, Wallet: true, StartingUSDCents: 50_000},
}

// Five coins against the dollar, and where the price of each one starts.
var markets = []Market{
	{Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", ReferencePrice: "65000.00"},
	{Symbol: "ETH-USD", BaseAsset: "ETH", QuoteAsset: "USD", ReferencePrice: "3200.00"},
	{Symbol: "SOL-USD", BaseAsset: "SOL", QuoteAsset: "USD", ReferencePrice: "150.00"},
	{Symbol: "XRP-USD", BaseAsset: "XRP", QuoteAsset: "USD", ReferencePrice: "0.50"},
	{Symbol: "DOGE-USD", BaseAsset: "DOGE", QuoteAsset: "USD", ReferencePrice: "0.12"},
}

// Users are the fake users: the administrator, then alice, bob, carol, dave and erin. Each caller has its own copy.
func Users() []User {
	return slices.Clone(users)
}

// Markets are the five markets. Each caller has its own copy.
func Markets() []Market {
	return slices.Clone(markets)
}

// ByID is the fake user of an identifier, and whether there is one.
func ByID(id string) (User, bool) {
	if i := slices.IndexFunc(users, func(u User) bool { return u.ID == id }); i >= 0 {
		return users[i], true
	}
	return User{}, false
}
