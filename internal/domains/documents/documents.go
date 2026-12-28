package documents

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/integrations/kafka"
	"github.com/leonid6372/docs-service/pkg/errs"
)

type Service struct {
	documentsRepo  domains.DocumentsRepo
	documentsStore domains.DocumentsStore
	kafkaProducer  *kafka.AsyncProducer
}

func NewService(
	documentsRepo domains.DocumentsRepo,
	documentsStore domains.DocumentsStore,
	kafkaPeoducer *kafka.AsyncProducer,
) *Service {
	return &Service{
		documentsRepo:  documentsRepo,
		documentsStore: documentsStore,
	}
}

func (s *Service) CreateDocument(ctx context.Context, document *domains.Document, file io.ReadCloser) error {
	uuid, err := uuid.NewUUID()
	if err != nil {
		return errs.NewStack(err)
	}
	document.ID = uuid

	if document.IsFile {
		document.Etag, err = s.documentsStore.UploadDocument(ctx, document.ID.String(), document.Size, file)
		if err != nil {
			return errs.NewStack(err)
		}
	}

	if err := s.documentsRepo.CreateDocument(ctx, document); err != nil {
		return errs.NewStack(err)
	}

	return nil
}
