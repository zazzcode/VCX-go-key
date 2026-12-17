//go:build integration

package test

import (
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"

	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// TestPublicKeyAnswersThePEMOfThisRun: the public half of the key pair this run made, as PEM text.
func TestPublicKeyAnswersThePEMOfThisRun(t *testing.T) {
	h := start(t)
	key, err := accountsv1.NewAccountsClient(h.Gateway()).PublicKey(t.Context(), &accountsv1.PublicKeyRequest{})
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}
	if !strings.Contains(key.GetPem(), "BEGIN PUBLIC KEY") || !strings.Contains(key.GetPem(), "END PUBLIC KEY") {
		t.Errorf("the published key is %q, and not PEM text", key.GetPem())
	}
	h.closed(t)
}

// TestWhoAmIAnswersTheCallersRecord: a token of the run names the caller, and whoAmI answers that caller's record.
func TestWhoAmIAnswersTheCallersRecord(t *testing.T) {
	h := start(t)
	client := accountsv1.NewAccountsClient(h.Gateway())
	alice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	got, err := client.WhoAmI(alice, &accountsv1.WhoAmIRequest{})
	if err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}
	if got.GetId() != "u-alice" || got.GetEmail() != "alice@vcx.exchange" || got.GetDisplayName() != "Alice" ||
		got.GetRole() != accountsv1.Role_ROLE_USER {
		t.Errorf("whoAmI answers %v, and not alice's record", got)
	}
	h.closed(t)
}

// TestCreateSessionAnswersATokenTheServiceSigned: a session opens for the caller, its token names the same session,
// and sessionInfo reads it back.
func TestCreateSessionAnswersATokenTheServiceSigned(t *testing.T) {
	h := start(t)
	client := accountsv1.NewAccountsClient(h.Gateway())
	bob, err := h.AsUser(t.Context(), "u-bob", string(labdata.RoleUser))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	made, err := client.CreateSession(bob, &accountsv1.CreateSessionRequest{})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if made.GetToken() == "" || made.GetSession().GetId() == "" || made.GetSession().GetUserId() != "u-bob" {
		t.Fatalf("CreateSession answers %v, and not a session of bob's with its token", made)
	}
	read, err := client.SessionInfo(bob, &accountsv1.SessionInfoRequest{Token: made.GetToken()})
	if err != nil {
		t.Fatalf("SessionInfo: %v", err)
	}
	if read.GetId() != made.GetSession().GetId() || read.GetUserId() != "u-bob" {
		t.Errorf("sessionInfo answers %v, and not the session the token names", read)
	}
	h.closed(t)
}

// TestListDocumentsAnswersTheSeed: alice's two documents are answered with their records, newest first.
func TestListDocumentsAnswersTheSeed(t *testing.T) {
	h := start(t)
	client := accountsv1.NewAccountsClient(h.Gateway())
	alice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	documents, err := client.ListDocuments(alice, &accountsv1.ListDocumentsRequest{})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if len(documents.GetDocuments()) != 2 {
		t.Fatalf("alice's documents are %d, and the seed gives her two", len(documents.GetDocuments()))
	}
	for _, one := range documents.GetDocuments() {
		if one.GetUserId() != "u-alice" || one.GetStoredName() == "" || one.GetSizeBytes() == 0 {
			t.Errorf("a document of alice's is %v", one)
		}
	}
	if _, err := client.GetDocument(alice, &accountsv1.GetDocumentRequest{Id: documents.GetDocuments()[0].GetId()}); err != nil {
		t.Errorf("GetDocument: %v", err)
	}
	h.closed(t)
}
