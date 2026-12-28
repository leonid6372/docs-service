package kafka

import "github.com/google/uuid"

const (
	KafkaTopicCleanUpDocumentsCache = "docs-cleanup-documents-cache"
	KafkaTopicCleanUpListsCache     = "docs-cleanup-lists-cache"
)

type CleanUpDocumentsCacheMsg struct {
	DocumentIDs []uuid.UUID `json:"documentIds"`
}

type CleanUpListsCacheMsg struct {
	UserIDs []int `json:"userIds"`
	ForAll  bool  `json:"for_all"`
}
