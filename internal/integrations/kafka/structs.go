package kafka

import "github.com/google/uuid"

const (
	KafkaTopicCleanUpDocumentsCache = "docs-cleanup-documents-cache"
	KafkaTopicCleanUpListsCache     = "docs-cleanup-lists-cache"
)

type cleanUpDocumentsCache struct {
	DocumentIDs []uuid.UUID `json:"documentIds"`
}

type cleanUpListsCache struct {
	UserIDs []int `json:"userIds"`
}
