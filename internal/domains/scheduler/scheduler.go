package scheduler

import (
	"context"
	"time"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/log"
	"go.uber.org/zap"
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
			if err := s.documentsRepo.GetZombieDocuments(ctx, s.uploadTimeout); err != nil {
				log.Error("failed to get zombie documents", zap.Error(err))
			}

			// check s.filesRepo

			// update or delete zombie

			log.Debug("scheduler zombie cleaning iteration complete")

			time.Sleep(5 * time.Minute)
		}
	}
}
