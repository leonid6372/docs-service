package minio

import (
	"io"
)

type StoredFileDef struct {
	Name string
	Path string
	Etag string
}

type UploadFileData struct {
	Reader         io.ReadSeeker
	Bucket         string
	Size           int64
	TargetFilePath string
}
