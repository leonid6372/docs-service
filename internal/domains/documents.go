package domains

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
)

type Document struct {
	ID        uuid.UUID       `json:"id"`
	UserID    int             `json:"userId"`
	Name      string          `json:"name"`
	IsPublic  bool            `json:"isPublic"`
	IsFile    bool            `json:"isFile"`
	Size      int64           `json:"size"`
	Mime      string          `json:"mime"` // content-type
	Etag      string          `json:"etag"`
	JSONBody  json.RawMessage `json:"jsonBody"`
	Grant     []string        `json:"grant"`
	CreatedAt time.Time       `json:"createdAt"`
}

type DocumentsRepo interface {
	CreateDocument(ctx context.Context, document *Document) error
	GetDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) (*Document, error)
	//GetDocumentMetaByID(ctx context.Context, id uuid.UUID) (*Document, error)
	GetDocumentsList(ctx context.Context, login, filterKey, filterValue string, limit int) ([]*Document, error)
	//GetDocumentsListMeta(ctx context.Context, login, filterKey, filterValue string, limit int) ([]*Document, error)
	DeleteDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) error
	CleanUpCacheByDocumentIDs(ctx context.Context, ids []uuid.UUID)
}

type DocumentsStore interface {
	UploadDocument(ctx context.Context, name string, size int64, file io.ReadCloser) (string, error)
	DownloadDocument(ctx context.Context) (io.ReadCloser, error)
	GetDocumentMeta(ctx context.Context, filename string) error
}
