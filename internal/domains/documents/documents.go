package documents

import (
	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/integrations/kafka"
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
