package documents

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/integrations/kafka"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type Service struct {
	MaxFileSize int64

	documentsRepo  domains.DocumentsRepo
	filesRepo      domains.FilesRepo
	documentsCache *lrucache.LRUCache[string]
	listsCache     *lrucache.LRUCache[int]
	kafkaProducer  *kafka.AsyncProducer
}

func NewService(
	maxFileSize int64,
	documentsRepo domains.DocumentsRepo,
	filesRepo domains.FilesRepo,
	documentsCache *lrucache.LRUCache[string],
	listsCache *lrucache.LRUCache[int],
	kafkaPeoducer *kafka.AsyncProducer,
) *Service {
	return &Service{
		MaxFileSize:    maxFileSize,
		documentsRepo:  documentsRepo,
		filesRepo:      filesRepo,
		documentsCache: documentsCache,
		listsCache:     listsCache,
		kafkaProducer:  kafkaPeoducer,
	}
}

func (s *Service) CreateDocument(ctx context.Context, document *domains.Document) error {
	cleanUpCacheMsg := &kafka.CleanUpListsCacheMsg{}
	if document.IsPublic {
		cleanUpCacheMsg.ForAll = true
	} else {
		cleanUpCacheMsg.UserIDs = append(cleanUpCacheMsg.UserIDs, document.UserID)
		cleanUpCacheMsg.UserIDs = append(cleanUpCacheMsg.UserIDs, document.Grant...)
	}

	if err := s.kafkaProducer.SendMessage(kafka.KafkaTopicCleanUpListsCache, cleanUpCacheMsg); err != nil {
		return errs.NewStack(err)
	}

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

		status := domains.DocumentStatusOK
		if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, document.ID, &document.Etag, &status); err != nil {
			return errs.NewStack(err)
		}
	}

	return nil
}

func (s *Service) GetDocumentByID(ctx context.Context, userID int, documentID uuid.UUID, isHead bool) (*domains.Document, error) {
	cacheData := s.documentsCache.Get(documentID.String())

	document, ok := cacheData.(*domains.Document)
	if ok {
		if !document.IsPublic && !slices.Contains(document.Grant, userID) && userID != document.UserID {
			return nil, apperrs.ErrForbidden
		}

		if isHead || !document.IsFile {
			return document, nil
		}

		if document.IsFile && len(document.File) == 0 {
			file, err := s.filesRepo.DownloadFile(ctx, documentID)
			if err != nil {
				return nil, errs.NewStack(err)
			}
			document.File = file
		}

		s.documentsCache.Put(document.ID.String(), document)
		return document, nil
	}

	document, err := s.documentsRepo.GetDocumentByID(ctx, documentID)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	if !document.IsPublic && !slices.Contains(document.Grant, userID) && userID != document.UserID {
		return nil, apperrs.ErrForbidden
	}

	if isHead || !document.IsFile {
		s.documentsCache.Put(document.ID.String(), document)
		return document, nil
	}

	document.File, err = s.filesRepo.DownloadFile(ctx, documentID)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	s.documentsCache.Put(document.ID.String(), document)
	return document, nil
}

func (s *Service) DeleteDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) error {
	document, err := s.documentsRepo.GetDocumentByID(ctx, documentID)
	if err != nil {
		return errs.NewStack(err)
	}

	if !slices.Contains(document.Grant, userID) && userID != document.UserID {
		return apperrs.ErrForbidden
	}

	cleanUpListsCacheMsg := &kafka.CleanUpListsCacheMsg{}
	if document.IsPublic {
		cleanUpListsCacheMsg.ForAll = true
	} else {
		cleanUpListsCacheMsg.UserIDs = append(cleanUpListsCacheMsg.UserIDs, document.UserID)
		cleanUpListsCacheMsg.UserIDs = append(cleanUpListsCacheMsg.UserIDs, document.Grant...)
	}
	if err := s.kafkaProducer.SendMessage(kafka.KafkaTopicCleanUpListsCache, cleanUpListsCacheMsg); err != nil {
		return errs.NewStack(err)
	}

	cleanUpDocsCacheMsg := &kafka.CleanUpDocumentsCacheMsg{DocumentIDs: []uuid.UUID{document.ID}}
	if err := s.kafkaProducer.SendMessage(kafka.KafkaTopicCleanUpDocumentsCache, cleanUpDocsCacheMsg); err != nil {
		return errs.NewStack(err)
	}

	status := domains.DocumentStatusDeleting
	if err := s.documentsRepo.UpdateDocumentEtagAndStatus(ctx, document.ID, nil, &status); err != nil {
		return errs.NewStack(err)
	}

	if err := s.filesRepo.DeleteFile(ctx, document.ID.String()); err != nil {
		return errs.NewStack(err)
	}

	if err := s.documentsRepo.DeleteDocumentByIDs(ctx, []uuid.UUID{document.ID}); err != nil {
		return errs.NewStack(err)
	}

	return nil
}
