package documents

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/integrations/kafka"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/log"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type publisher interface {
	SendMessage(topic string, msg any) error
}

type cachedList struct {
	params domains.ListParams
	list   *domains.DocumentsList
}

type Service struct {
	MaxFileSize int64

	usersRepo      domains.UsersRepo
	documentsRepo  domains.DocumentsRepo
	filesRepo      domains.FilesRepo
	documentsCache *lrucache.LRUCache[string]
	listsCache     *lrucache.LRUCache[int]
	kafkaProducer  publisher
}

func NewService(
	maxFileSize int64,
	usersRepo domains.UsersRepo,
	documentsRepo domains.DocumentsRepo,
	filesRepo domains.FilesRepo,
	documentsCache *lrucache.LRUCache[string],
	listsCache *lrucache.LRUCache[int],
	kafkaProducer publisher,
) *Service {
	return &Service{
		MaxFileSize:    maxFileSize,
		usersRepo:      usersRepo,
		documentsRepo:  documentsRepo,
		filesRepo:      filesRepo,
		documentsCache: documentsCache,
		listsCache:     listsCache,
		kafkaProducer:  kafkaProducer,
	}
}

func (s *Service) CreateDocument(ctx context.Context, document *domains.Document) error {
	if !document.IsFile {
		err := s.documentsRepo.CreateJSONDocument(ctx, document)
		if err != nil {
			return errs.NewStack(err)
		}
	} else {
		err := s.documentsRepo.CreateFileDocument(ctx, document)
		if err != nil {
			return errs.NewStack(err)
		}

		document.Etag, err = s.filesRepo.UploadFile(ctx, document)
		if err != nil {
			return errs.NewStack(err)
		}

		document.Status = domains.DocumentStatusOK
		if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, document.ID, &document.Etag, &document.Status); err != nil {
			return errs.NewStack(err)
		}
	}

	s.InvalidateLists(document.UserID)
	return nil
}

// Only the owner's own lists are cached. Other viewers always query their current grants.
func (s *Service) InvalidateLists(ownerID int) {
	s.listsCache.Delete(ownerID)
	s.publish(kafka.KafkaTopicCleanUpListsCache, &kafka.CleanUpListsCacheMsg{UserIDs: []int{ownerID}})
}

func (s *Service) InvalidateDocument(documentID uuid.UUID) {
	s.documentsCache.Delete(documentID.String())
	s.publish(kafka.KafkaTopicCleanUpDocumentsCache, &kafka.CleanUpDocumentsCacheMsg{DocumentIDs: []uuid.UUID{documentID}})
}

func (s *Service) publish(topic string, message any) {
	// The database change is already visible. A publish failure must not invite a duplicate write.
	if err := s.kafkaProducer.SendMessage(topic, message); err != nil {
		log.Error("cache invalidation failed", zap.String("topic", topic), zap.Error(err))
	}
}

func (s *Service) GetDocumentByID(ctx context.Context, userID int, documentID uuid.UUID, isHead bool) (*domains.Document, error) {
	key := documentID.String()
	cached, generation := s.documentsCache.GetWithGeneration(key)
	document, hit := cached.(*domains.Document)
	if !hit {
		var err error
		document, err = s.documentsRepo.GetDocumentByID(ctx, documentID)
		if err != nil {
			return nil, errs.NewStack(err)
		}
	}

	if !document.IsPublic && userID != document.UserID && !slices.Contains(document.Grant, userID) {
		return nil, apperrs.ErrForbidden
	}

	if !isHead && document.IsFile && document.File == nil {
		file, err := s.filesRepo.DownloadFile(ctx, documentID)
		if err != nil {
			return nil, errs.NewStack(err)
		}
		// A previous HEAD may have cached this metadata. Other requests can still be reading it.
		full := *document
		full.File = file
		document = &full
		hit = false
	}

	if !hit {
		s.documentsCache.PutIfCurrent(key, document, generation)
	}

	return document, nil
}

func (s *Service) DeleteDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) error {
	document, err := s.documentsRepo.GetDocumentByID(ctx, documentID)
	if err != nil {
		return errs.NewStack(err)
	}

	if userID != document.UserID {
		return apperrs.ErrForbidden
	}

	status := domains.DocumentStatusDeleting
	if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, document.ID, nil, &status); err != nil {
		return errs.NewStack(err)
	}

	s.InvalidateDocument(document.ID)
	s.InvalidateLists(document.UserID)

	if document.IsFile {
		if err := s.filesRepo.DeleteFile(ctx, document.ID.String()); err != nil {
			return errs.NewStack(err)
		}
	}

	if err := s.documentsRepo.DeleteDocumentByIDs(ctx, []uuid.UUID{document.ID}); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (s *Service) GetDocumentsList(ctx context.Context, userID int, params *domains.ListParams) (*domains.DocumentsList, error) {
	ownerID := userID
	if params.Login != "" {
		user, err := s.usersRepo.GetUserByLogin(ctx, params.Login)
		if err != nil {
			return nil, errs.NewStack(err)
		}
		ownerID = user.ID
	}

	var generation uint64
	if ownerID == userID {
		var cached any
		cached, generation = s.listsCache.GetWithGeneration(ownerID)
		if entry, ok := cached.(cachedList); ok && entry.params == *params {
			return entry.list, nil
		}
	}

	docs, err := s.documentsRepo.GetDocsList(ctx, userID, ownerID, params.Limit, params.Key, params.Value, params.WithFilter)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	list := &domains.DocumentsList{Docs: docs}
	if ownerID == userID {
		s.listsCache.PutIfCurrent(ownerID, cachedList{params: *params, list: list}, generation)
	}

	return list, nil
}
