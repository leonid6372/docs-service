package scheduler

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/log"
)

type Scheduler struct {
	uploadTimeout time.Duration
	documentsRepo domains.DocumentsRepo
	filesRepo     domains.FilesRepo
}

func NewScheduler(
	uploadTimeout time.Duration,
	documentsRepo domains.DocumentsRepo,
	filesRepo domains.FilesRepo,
) *Scheduler {
	return &Scheduler{
		uploadTimeout: uploadTimeout,
		documentsRepo: documentsRepo,
		filesRepo:     filesRepo,
	}
}

func (s *Scheduler) StartCleaning(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			log.Info("scheduler cleaning shutting down...")
			return

		default:
			documents, err := s.documentsRepo.GetZombieDocuments(ctx, s.uploadTimeout)
			if err != nil {
				log.Error("failed to get zombie documents", zap.Error(err))
				continue
			}

			idsToDelete := make([]uuid.UUID, 0, len(documents))

			for _, document := range documents {
				exists, err := s.filesRepo.FileExists(ctx, document.ID.String())
				if err != nil {
					log.Error("failed to check file exists", zap.Error(err))
					continue
				}

				switch {
				case document.Status == domains.DocumentStatusUploading && !exists:
					idsToDelete = append(idsToDelete, document.ID)

				case document.Status == domains.DocumentStatusUploading && exists:
					statusOK := domains.DocumentStatusOK
					if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, document.ID, nil, &statusOK); err != nil {
						log.Error("failed to update document status to OK", zap.Error(err))
						continue
					}

				case document.Status == domains.DocumentStatusDeleting && !exists:
					idsToDelete = append(idsToDelete, document.ID)

				case document.Status == domains.DocumentStatusDeleting && exists:
					if err := s.filesRepo.DeleteFile(ctx, document.ID.String()); err != nil {
						log.Error("failed to delete file", zap.Error(err))
						continue
					}
					idsToDelete = append(idsToDelete, document.ID)
				}
			}

			if err := s.documentsRepo.DeleteDocumentByIDs(ctx, idsToDelete); err != nil {
				log.Error("failed to delete zombie documents", zap.Error(err))
				continue
			}

			log.Debug("scheduler zombie cleaning iteration complete")

			time.Sleep(5 * time.Minute)
		}
	}
}
