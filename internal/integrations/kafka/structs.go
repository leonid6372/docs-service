package kafka

import "github.com/google/uuid"

type cleanUpCache struct {
	DocumentIDs []uuid.UUID `json:"documentIds"`
}
