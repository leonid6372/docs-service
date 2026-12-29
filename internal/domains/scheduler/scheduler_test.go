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

type cleanupDocuments struct {
	domains.DocumentsRepo
	pending []domains.Document
	deleted []uuid.UUID
}

func (r *cleanupDocuments) GetZombieDocuments(context.Context, time.Duration) ([]domains.Document, error) {
	return r.pending, nil
}

func (r *cleanupDocuments) DeleteDocumentByIDs(_ context.Context, ids []uuid.UUID) error {
	r.deleted = ids
	return nil
}

type cleanupFiles struct {
	domains.FilesRepo
	failedID uuid.UUID
}

func (r cleanupFiles) DeleteFile(_ context.Context, id string) error {
	if id == r.failedID.String() {
		return errors.New("file deletion failed")
	}
	return nil
}

type invalidations struct {
	documents []uuid.UUID
	owners    []int
}

func (c *invalidations) InvalidateDocument(id uuid.UUID) {
	c.documents = append(c.documents, id)
}

func (c *invalidations) InvalidateLists(owner int) {
	c.owners = append(c.owners, owner)
}

func TestRecoveredDeletionsInvalidateDocumentsAndOwnerLists(t *testing.T) {
	fileID, failedID, jsonID := uuid.New(), uuid.New(), uuid.New()
	repo := &cleanupDocuments{pending: []domains.Document{
		{ID: fileID, UserID: 1, Status: domains.DocumentStatusDeleting, IsFile: true},
		{ID: failedID, UserID: 2, Status: domains.DocumentStatusDeleting, IsFile: true},
		{ID: jsonID, UserID: 3, Status: domains.DocumentStatusDeleting},
	}}
	cache := &invalidations{}
	s := NewScheduler(time.Hour, nil, repo, cleanupFiles{failedID: failedID}, cache)
	s.cleanDocuments(t.Context())

	want := []uuid.UUID{fileID, jsonID}
	if !slices.Equal(repo.deleted, want) {
		t.Errorf("deleted %v, want %v", repo.deleted, want)
	}
	if !slices.Equal(cache.documents, want) {
		t.Errorf("invalidated documents %v, want %v", cache.documents, want)
	}
	if !slices.Equal(cache.owners, []int{1, 3}) {
		t.Errorf("invalidated owner lists %v, want [1 3]", cache.owners)
	}
}
