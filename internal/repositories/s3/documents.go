package s3

import (
	"context"
	"io"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/minio"
)

type documentsStore struct {
	s3 *minio.S3
}

func NewDocumentsStore(s3 *minio.S3) domains.DocumentsStore {
	return &documentsStore{
		s3: s3,
	}
}

func (s *documentsStore) UploadDocument(ctx context.Context) error {
	return nil
}

func (s *documentsStore) DownloadDocument(ctx context.Context) (io.ReadCloser, error) {
	return nil, nil
}

func (s *documentsStore) GetDocumentMeta(ctx context.Context, filename string) error {
	return nil
}
