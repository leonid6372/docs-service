package s3

import (
	"context"
	"io"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/minio"
)

type documentsStore struct {
	s3     *minio.S3
	bucket string
}

func NewDocumentsStore(s3 *minio.S3, bucket string) domains.DocumentsStore {
	return &documentsStore{
		s3:     s3,
		bucket: bucket,
	}
}

func (s *documentsStore) UploadDocument(ctx context.Context, name string, size int64, file io.ReadCloser) (string, error) {
	def, err := s.s3.UploadFile(ctx, &minio.UploadFileData{
		Reader:         file,
		Bucket:         s.bucket,
		Size:           size,
		TargetFilePath: name,
	})
	if err != nil {
		return "", errs.NewStack(err)
	}

	return def.Etag, nil
}

func (s *documentsStore) DownloadDocument(ctx context.Context) (io.ReadCloser, error) {
	return nil, nil
}

func (s *documentsStore) GetDocumentMeta(ctx context.Context, filename string) error {
	return nil
}
