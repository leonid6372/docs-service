package kafka

import (
	"encoding/json"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/log"
)

type handler struct {
	documentsRepo domains.DocumentsRepo
}

func NewHandler(documentsRepo domains.DocumentsRepo) sarama.ConsumerGroupHandler {
	return &handler{
		documentsRepo: documentsRepo,
	}
}

func (h *handler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *handler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *handler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case msg, ok := <-claim.Messages():
			if !ok {
				log.Info("kafka message channel was closed")
				return nil
			}

			log.Info("kafka consumed event", zap.String("value", string(msg.Value)))

			sess.MarkMessage(msg, "")

			cleanUpCache := new(cleanUpCache)

			err := json.Unmarshal(msg.Value, cleanUpCache)
			if err != nil {
				log.Error("failed to parse notification from kafka", zap.Error(err))
				continue
			}

			h.documentsRepo.CleanUpCacheByDocumentIDs(sess.Context(), cleanUpCache.DocumentIDs)

			sess.Commit()

		case <-sess.Context().Done():
			return nil
		}
	}
}
