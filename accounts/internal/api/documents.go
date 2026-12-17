package api

import (
	"context"
	"errors"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// ListDocuments is the caller's documents: the records of the files, not the files.
func (s *Server) ListDocuments(ctx context.Context, req *accountsv1.ListDocumentsRequest) (*accountsv1.DocumentsReply, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	records, err := s.store.DocumentsOf(ctx, claims.Subject)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	documents := make([]*accountsv1.DocumentType, 0, len(records))
	for _, record := range records {
		documents = append(documents, documentMessage(&record))
	}
	return &accountsv1.DocumentsReply{Documents: documents}, nil
}

// GetDocument is one of the caller's documents by its identifier.
func (s *Server) GetDocument(ctx context.Context, req *accountsv1.GetDocumentRequest) (*accountsv1.DocumentType, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	record, err := s.store.DocumentByID(ctx, claims.Subject, req.GetId())
	switch {
	case errors.Is(err, store.ErrNoDocument):
		return nil, rpcauth.NotFound("There is no document " + req.GetId())
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	return documentMessage(record), nil
}

// documentMessage is a record of the store as the API carries a document.
func documentMessage(record *store.Document) *accountsv1.DocumentType {
	return &accountsv1.DocumentType{
		Id: record.ID, UserId: record.UserID, StoredName: record.StoredName, OriginalName: record.OriginalName,
		MimeType: record.MimeType, SizeBytes: record.Size, CreatedAt: stampOf(record.CreatedAt),
	}
}
