package scheduler

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
)

type cleanupStore struct {
	domains.DocumentsRepo
	domains.FilesRepo
	docs        []domains.Document
	deleted     []uuid.UUID
	recovered   uuid.UUID
	removedFile string
}

func (s *cleanupStore) GetZombieDocuments(context.Context, time.Duration) ([]domains.Document, error) {
	return s.docs, nil
}

func (s *cleanupStore) FileETag(_ context.Context, key string) (string, bool, error) {
	switch key {
	case s.docs[0].ID.String():
		return "etag", true, nil
	case s.docs[1].ID.String():
		return "", false, nil
	default:
		return "", false, errors.New("storage unavailable")
	}
}

func (s *cleanupStore) UpdateDocumentEtagAndStatus(_ context.Context, id uuid.UUID, etag, status *string) error {
	if etag == nil || *etag != "etag" || status == nil || *status != domains.DocumentStatusOK {
		return errors.New("invalid recovery")
	}
	s.recovered = id
	return nil
}

func (s *cleanupStore) DeleteFile(_ context.Context, key string) error {
	s.removedFile = key
	return nil
}

func (s *cleanupStore) DeleteDocumentByIDs(_ context.Context, ids []uuid.UUID) error {
	s.deleted = ids
	return nil
}

func TestRecoverInterruptedChanges(t *testing.T) {
	docs := []domains.Document{
		{ID: uuid.New(), UserID: 7, IsFile: true, Status: domains.DocumentStatusUploading},
		{ID: uuid.New(), IsFile: true, Status: domains.DocumentStatusUploading},
		{ID: uuid.New(), IsFile: true, Status: domains.DocumentStatusUploading},
		{ID: uuid.New(), IsFile: true, Status: domains.DocumentStatusDeleting},
		{ID: uuid.New(), Status: domains.DocumentStatusDeleting},
	}
	store := &cleanupStore{docs: docs}
	var invalidated int
	job := NewScheduler(time.Hour, store, store, func(id int) { invalidated = id })
	job.clean(t.Context())
	if store.recovered != docs[0].ID || invalidated != 7 {
		t.Fatal("upload was not restored")
	}
	if store.removedFile != docs[3].ID.String() {
		t.Fatal("wrong object removed")
	}
	if !slices.Equal(store.deleted, []uuid.UUID{docs[1].ID, docs[3].ID, docs[4].ID}) {
		t.Fatalf("unexpected deletions %v", store.deleted)
	}
}
