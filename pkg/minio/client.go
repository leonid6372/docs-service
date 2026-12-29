package minio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/leonid6372/docs-service/internal/config"
	"github.com/leonid6372/docs-service/pkg/errs"
)

type S3 struct {
	minio *minio.Client
}

func NewS3(cfg *config.MinIO) (*S3, error) {
	minioClient, err := minio.New(
		fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		&minio.Options{Creds: credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""), Secure: false})
	if err != nil {
		return nil, fmt.Errorf("failed to connect minio client: %w", err)
	}

	return &S3{minio: minioClient}, nil
}

func (s *S3) GetFile(ctx context.Context, bucket, filename string) (io.ReadCloser, error) {
	return s.minio.GetObject(ctx, bucket, filename, minio.GetObjectOptions{})
}

func (s *S3) CreateBucketIfNotExists(ctx context.Context, destinationBucket string) error {
	exists, err := s.minio.BucketExists(ctx, destinationBucket)
	if err != nil {
		return fmt.Errorf("failed to check bucket exists: %w", err)
	}

	if !exists {
		err = s.minio.MakeBucket(ctx, destinationBucket, minio.MakeBucketOptions{})
		if err != nil {
			return fmt.Errorf("failed to make bucket: %w", err)
		}
	}

	return nil
}

func (s *S3) UploadFile(ctx context.Context, fileDesc *UploadFileData) (*StoredFileDef, error) {
	put := func() (minio.UploadInfo, error) {
		return s.minio.PutObject(ctx, fileDesc.Bucket, fileDesc.TargetFilePath,
			fileDesc.Reader, fileDesc.Size, minio.PutObjectOptions{})
	}
	info, err := put()
	var s3Err minio.ErrorResponse
	if errors.As(err, &s3Err) && s3Err.Code == s3.ErrCodeNoSuchBucket {
		if err := s.CreateBucketIfNotExists(ctx, fileDesc.Bucket); err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		if _, err := fileDesc.Reader.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to rewind upload: %w", err)
		}
		info, err = put()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to put object: %w", err)
	}

	fullPath := strings.Split(fileDesc.TargetFilePath, "/")
	return &StoredFileDef{
		Name: fullPath[len(fullPath)-1],
		Path: fmt.Sprintf("/%s/%s", info.Bucket, info.Location),
		Etag: info.ETag,
	}, nil
}

func (s *S3) FileETag(ctx context.Context, bucket, file string) (string, bool, error) {
	info, err := s.minio.StatObject(ctx, bucket, file, minio.StatObjectOptions{})
	errResp := minio.ToErrorResponse(err)
	if errResp.Code == s3.ErrCodeNoSuchKey {
		return "", false, nil
	}
	if err != nil {
		return "", false, errs.NewStack(err)
	}

	return info.ETag, true, nil
}

func (s *S3) RemoveFile(ctx context.Context, bucket, file string) error {
	return s.minio.RemoveObject(ctx, bucket, file, minio.RemoveObjectOptions{})
}
