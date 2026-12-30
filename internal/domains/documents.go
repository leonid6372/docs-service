package domains

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	DocumentStatusUploading = "UPLOADING"
	DocumentStatusDeleting  = "DELETING"
	DocumentStatusOK        = "OK"
	DocumentStatusFailed    = "FAILED"
)

type Document struct {
	ID          uuid.UUID       `json:"id"`
	UserID      int             `json:"userId"`
	Name        string          `json:"name"`
	IsPublic    bool            `json:"isPublic"`
	IsFile      bool            `json:"isFile"`
	Size        int64           `json:"size"`
	Mime        string          `json:"mime"` // content-type
	Etag        string          `json:"etag"`
	File        []byte          `json:"-"`
	JSONBody    json.RawMessage `json:"jsonBody"`
	Status      string          `json:"status"`
	Grant       []int           `json:"grant"`
	LoginsGrant []string        `json:"-"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

type Doc struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Mime        string    `json:"mime"` // content-type
	IsPublic    bool      `json:"isPublic"`
	IsFile      bool      `json:"isFile"`
	CreatedAt   time.Time `json:"createdAt"`
	LoginsGrant []string  `json:"grant"`
}

type DocumentsList struct {
	Docs []Doc `json:"docs"`
}

type ListParams struct {
	Login      string `json:"login"`
	WithFilter bool   `json:"with_filter"`
	Key        string `json:"key"`
	Value      string `json:"value"`
	Limit      int    `json:"limit"`
}

type DocumentsRepo interface {
	// CreateJSONDocument write data about document in postgres with OK status.
	CreateJSONDocument(ctx context.Context, document *Document) error
	// CreateFileDocument write data about document in postgres with UPLOADING status.
	CreateFileDocument(ctx context.Context, document *Document) error
	// UpdateDocumentEtagAndStatus updates only not nil values.
	UpdateDocumentEtagAndStatus(ctx context.Context, id uuid.UUID, etag, status *string) error
	GetDocumentByID(ctx context.Context, id uuid.UUID) (*Document, error)
	GetDocsList(ctx context.Context, viewerID, ownerID, limit int, key, value string, withFilter bool) ([]Doc, error)
	DeleteDocumentByIDs(ctx context.Context, ids []uuid.UUID) error
	GetZombieDocuments(ctx context.Context, timeout time.Duration) ([]Document, error)
}

type FilesRepo interface {
	// UploadFile uploads file and return etag value.
	UploadFile(ctx context.Context, document *Document) (string, error)
	DownloadFile(ctx context.Context, id uuid.UUID) ([]byte, error)
	FileETag(ctx context.Context, filename string) (etag string, exists bool, err error)
	DeleteFile(ctx context.Context, filename string) error
}
