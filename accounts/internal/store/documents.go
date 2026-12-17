package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// A Document is a document of a user's profile: the record of a file, not the file. The file itself lives under the
// directory of the run, under the stored name.
type Document struct {
	ID           string    `bson:"_id"`
	UserID       string    `bson:"userId"`
	StoredName   string    `bson:"storedName"`
	OriginalName string    `bson:"originalName"`
	MimeType     string    `bson:"mimeType"`
	Size         int64     `bson:"size"`
	CreatedAt    time.Time `bson:"createdAt"`
}

// SaveDocument writes the record of a document and answers it.
func (s *Store) SaveDocument(ctx context.Context, userID, storedName, originalName, mimeType string, size int64) (*Document, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	record := Document{
		ID: id, UserID: userID, StoredName: storedName, OriginalName: originalName,
		MimeType: mimeType, Size: size, CreatedAt: now,
	}
	if _, err := s.documents.InsertOne(ctx, record); err != nil {
		if isDuplicate(err) {
			return nil, fmt.Errorf("store: another document holds the stored name %s: %w", storedName, err)
		}
		return nil, fmt.Errorf("store: writing the document: %w", err)
	}
	for _, keys := range []bson.D{{bson.E{Key: "userId", Value: 1}}, {bson.E{Key: "storedName", Value: 1}}} {
		if _, err := s.documents.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: keys}); err != nil {
			return nil, fmt.Errorf("store: an index on the documents: %w", err)
		}
	}
	return &record, nil
}

// DocumentsOf answers a user's documents, newest first.
func (s *Store) DocumentsOf(ctx context.Context, userID string) ([]Document, error) {
	cursor, err := s.documents.Find(ctx, bson.D{{Key: "userId", Value: userID}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, fmt.Errorf("store: reading the documents: %w", err)
	}
	var records []Document
	if err := cursor.All(ctx, &records); err != nil {
		return nil, fmt.Errorf("store: reading the documents: %w", err)
	}
	return records, nil
}

// DocumentByID is one of a user's documents by its identifier, or ErrNoDocument when the store holds none.
func (s *Store) DocumentByID(ctx context.Context, userID, id string) (*Document, error) {
	var record Document
	err := s.documents.FindOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "userId", Value: userID}}).Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoDocument
	case err != nil:
		return nil, fmt.Errorf("store: reading the document: %w", err)
	}
	return &record, nil
}

// DocumentByStoredName is one of a user's documents by its stored name, or ErrNoDocument when the store holds none.
func (s *Store) DocumentByStoredName(ctx context.Context, userID, storedName string) (*Document, error) {
	var record Document
	err := s.documents.FindOne(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "storedName", Value: storedName}}).Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoDocument
	case err != nil:
		return nil, fmt.Errorf("store: reading the document by its stored name: %w", err)
	}
	return &record, nil
}

// LoadDocuments empties the documents collection and writes the records given, with the collection's two indexes: what
// every start and every reset does.
func (s *Store) LoadDocuments(ctx context.Context, documents []Document) (int, error) {
	if _, err := s.documents.DeleteMany(ctx, bson.D{}); err != nil {
		return 0, fmt.Errorf("store: emptying the documents: %w", err)
	}
	for _, keys := range []bson.D{{bson.E{Key: "userId", Value: 1}}, {bson.E{Key: "storedName", Value: 1}}} {
		if _, err := s.documents.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: keys}); err != nil {
			return 0, fmt.Errorf("store: an index on the documents: %w", err)
		}
	}
	if len(documents) == 0 {
		return 0, nil
	}
	if _, err := s.documents.InsertMany(ctx, documents); err != nil {
		return 0, fmt.Errorf("store: writing the documents: %w", err)
	}
	return len(documents), nil
}
