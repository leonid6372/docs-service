package scheduler

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/log"
)

type CleanupLocker interface {
	WithCleanupLock(ctx context.Context, run func()) error
}

type CacheInvalidator interface {
	InvalidateDocument(uuid.UUID)
	InvalidateLists(int)
}

type Scheduler struct {
	uploadTimeout time.Duration
	locker        CleanupLocker
	documentsRepo domains.DocumentsRepo
	filesRepo     domains.FilesRepo
	cache         CacheInvalidator
}

func NewScheduler(
	uploadTimeout time.Duration,
	locker CleanupLocker,
	documentsRepo domains.DocumentsRepo,
	filesRepo domains.FilesRepo,
	cache CacheInvalidator,
) *Scheduler {
	return &Scheduler{
		uploadTimeout: uploadTimeout,
		locker:        locker,
		documentsRepo: documentsRepo,
		filesRepo:     filesRepo,
		cache:         cache,
	}
}

func (s *Scheduler) StartCleaning(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.clean(ctx)
		}
	}
}

func (s *Scheduler) clean(ctx context.Context) {
	err := s.locker.WithCleanupLock(ctx, func() {
		s.cleanDocuments(ctx)
	})
	if err != nil {
		log.Error("cleanup lock failed", zap.Error(err))
	}
}

func (s *Scheduler) cleanDocuments(ctx context.Context) {
	documents, err := s.documentsRepo.GetZombieDocuments(ctx, s.uploadTimeout)
	if err != nil {
		log.Error("failed to get zombie documents", zap.Error(err))
		return
	}

	var ids []uuid.UUID
	for _, doc := range documents {
		switch doc.Status {
		case domains.DocumentStatusUploading:
			etag, exists, err := s.filesRepo.FileETag(ctx, doc.ID.String())
			if err != nil {
				log.Error("failed to check file existence", zap.Error(err))
				continue
			}

			if exists {
				status := domains.DocumentStatusOK
				if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, doc.ID, &etag, &status); err != nil {
					log.Error("failed to recover upload", zap.Error(err))
					continue
				}
				s.cache.InvalidateLists(doc.UserID)
				continue
			}

		case domains.DocumentStatusDeleting:
			if doc.IsFile {
				if err := s.filesRepo.DeleteFile(ctx, doc.ID.String()); err != nil {
					log.Error("failed to delete file", zap.Error(err))
					continue
				}
			}
			// DELETING rows are already hidden. Invalidate before removing the retry record.
			s.cache.InvalidateDocument(doc.ID)
			s.cache.InvalidateLists(doc.UserID)

		default:
			continue
		}

		ids = append(ids, doc.ID)
	}

	if len(ids) > 0 {
		if err := s.documentsRepo.DeleteDocumentByIDs(ctx, ids); err != nil {
			log.Error("failed to delete zombie documents", zap.Error(err))
		}
	}
}
