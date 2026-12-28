package minio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/leonid6372/docs-service/internal/config"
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

func (s *S3) GetFile(ctx context.Context, bucket, fileName string) (io.ReadCloser, error) {
	return s.minio.GetObject(ctx, bucket, fileName, minio.GetObjectOptions{})
}

func (s *S3) GetFileWithParams(ctx context.Context, bucket, fileName string, opts minio.GetObjectOptions) (io.ReadCloser, error) {
	return s.minio.GetObject(ctx, bucket, fileName, opts)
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
	createdAt := time.Now().Unix()

	info, err := s.minio.PutObject(
		ctx, fileDesc.Bucket, fileDesc.TargetFilePath,
		fileDesc.Reader, fileDesc.Size, minio.PutObjectOptions{})
	if err != nil {
		var s3Err minio.ErrorResponse
		if errors.As(err, &s3Err) {
			if s3Err.Code == s3.ErrCodeNoSuchBucket {
				createErr := s.CreateBucketIfNotExists(ctx, fileDesc.Bucket)
				if createErr != nil {
					return nil, fmt.Errorf("failed to create bucket if not exists: %w", err)
				}
				info, err = s.minio.PutObject(
					ctx, fileDesc.Bucket, fileDesc.TargetFilePath,
					fileDesc.Reader, fileDesc.Size, minio.PutObjectOptions{})
				if err != nil {
					return nil, fmt.Errorf("failed to put object: %w", err)
				}
			} else {
				return nil, fmt.Errorf("failed to put object: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to put object: %w", err)
		}
	}

	fullPath := strings.Split(fileDesc.TargetFilePath, "/")
	return &StoredFileDef{
		Name:      fullPath[len(fullPath)-1],
		Path:      fmt.Sprintf("/%s/%s", info.Bucket, info.Location),
		Etag:      info.ETag,
		CreatedAt: createdAt,
	}, nil
}

func (s *S3) GetFileInfo(ctx context.Context, bucket, file string) (*minio.ObjectInfo, error) {
	return s.minio.GetObjectACL(ctx, bucket, file)
}

func (s *S3) RemoveFile(ctx context.Context, bucket, file string) error {
	return s.minio.RemoveObject(ctx, bucket, file, minio.RemoveObjectOptions{})
}
