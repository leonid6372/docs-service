package minio

import "io"

type StoredFileDef struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	CreatedAt int64  `json:"createdAt"`
}

type UploadFileData struct {
	Reader         io.Reader
	Bucket         string
	Size           int64
	TargetFilePath string
}
