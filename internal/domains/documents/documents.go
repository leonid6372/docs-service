package documents

import "github.com/leonid6372/docs-service/internal/domains"

type Service struct {
	documentsRepo  domains.DocumentsRepo
	documentsStore domains.DocumentsStore
}

func NewService(documentsRepo domains.DocumentsRepo, documentsStore domains.DocumentsStore) *Service {
	return &Service{
		documentsRepo:  documentsRepo,
		documentsStore: documentsStore,
	}
}
