package s3

import (
	"bytes"
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/minio"
)

type filesRepo struct {
	s3     *minio.S3
	bucket string
}

func NewFilesRepo(s3 *minio.S3, bucket string) domains.FilesRepo {
	return &filesRepo{
		s3:     s3,
		bucket: bucket,
	}
}

// UploadFile uploads file and return etag value.
func (r *filesRepo) UploadFile(ctx context.Context, document *domains.Document) (string, error) {
	def, err := r.s3.UploadFile(ctx, &minio.UploadFileData{
		Reader:         bytes.NewReader(document.File),
		Bucket:         r.bucket,
		Size:           document.Size,
		TargetFilePath: document.ID.String(),
	})
	if err != nil {
		return "", errs.NewStack(err)
	}

	return def.Etag, nil
}

func (r *filesRepo) DownloadFile(ctx context.Context, id uuid.UUID) ([]byte, error) {
	rawFile, err := r.s3.GetFile(ctx, r.bucket, id.String())
	if err != nil {
		return nil, errs.NewStack(err)
	}

	file, err := io.ReadAll(rawFile)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return file, nil
}

func (r *filesRepo) FileExists(ctx context.Context, filename string) (bool, error) {
	exists, err := r.s3.CheckFileExists(ctx, r.bucket, filename)
	if err != nil {
		return false, errs.NewStack(err)
	}

	return exists, nil
}

func (r *filesRepo) DeleteFile(ctx context.Context, filename string) error {
	return r.s3.RemoveFile(ctx, r.bucket, filename)
}
