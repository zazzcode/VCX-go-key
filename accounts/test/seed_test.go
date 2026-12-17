//go:build integration

package test

import (
	"testing"

	"github.com/zazzcode/VCX-go/accounts/internal/passwords"
	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"

	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// TestTheFakeDataIsTheSameEveryStart: two starts of the service hold the same password hashes, byte for byte, and
// alice's two documents; the key pair each start makes is its own, and nothing of it is written anywhere.
func TestTheFakeDataIsTheSameEveryStart(t *testing.T) {
	first := start(t)
	one := seeded(t, first)
	first.closed(t)

	second := start(t)
	two := seeded(t, second)
	if one.hash != two.hash {
		t.Errorf("the seeded hash of one start is %s and of the other %s, and they were to be the same bytes", one.hash, two.hash)
	}
	if one.pem == two.pem {
		t.Errorf("the public key of one start is the public key of the other, and each start makes its own pair")
	}
	if len(two.documents) != len(one.documents) {
		t.Fatalf("the documents of one start are %d and of the other %d", len(one.documents), len(two.documents))
	}
	for i := range two.documents {
		if two.documents[i].GetStoredName() != one.documents[i].GetStoredName() ||
			two.documents[i].GetMimeType() != one.documents[i].GetMimeType() ||
			two.documents[i].GetSizeBytes() != one.documents[i].GetSizeBytes() {
			t.Errorf("document %d of one start is %v and of the other %v", i, one.documents[i], two.documents[i])
		}
	}
	second.closed(t)
}

// seeded reads what one start seeded: alice's password hash from the store, the run's public key from the service, and
// the documents the store holds.
func seeded(t *testing.T, h *running) (got struct {
	hash      string
	pem       string
	documents []*accountsv1.DocumentType
}) {
	t.Helper()
	origins, err := labnet.OriginsOf(h.Engine())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Open(t.Context(), h.Engine(), labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("the test's own connection to the engine: %v", err)
	}
	defer other.Close(t.Context())
	alice, err := other.User(t.Context(), "u-alice")
	if err != nil {
		t.Fatalf("reading alice: %v", err)
	}
	got.hash = alice.PasswordHash
	want, _ := labdata.ByID("u-alice")
	if !passwordHolds(alice.PasswordHash, want.Password) {
		t.Errorf("the seeded hash does not hold the password the fake data gives")
	}
	client := accountsv1.NewAccountsClient(h.Gateway())
	key, err := client.PublicKey(t.Context(), &accountsv1.PublicKeyRequest{})
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}
	got.pem = key.GetPem()
	aliceCtx, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	documents, err := client.ListDocuments(aliceCtx, &accountsv1.ListDocumentsRequest{})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	got.documents = documents.GetDocuments()
	return got
}

// passwordHolds says whether a hash holds the password, by the same rule a sign-in reads it.
func passwordHolds(hash, password string) bool {
	return passwords.Verify(password, hash)
}
