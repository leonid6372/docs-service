package kafka

import (
	"encoding/json"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/pkg/log"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type handler struct {
	documentsCache *lrucache.LRUCache[string]
	listsCache     *lrucache.LRUCache[int]
}

func NewHandler(documentsCache *lrucache.LRUCache[string], listsCache *lrucache.LRUCache[int]) sarama.ConsumerGroupHandler {
	return &handler{
		documentsCache: documentsCache,
		listsCache:     listsCache,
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

			topic := msg.Topic

			log.Info("kafka consumed event", zap.String("topic", topic), zap.String("value", string(msg.Value)))

			sess.MarkMessage(msg, "")

			switch topic {
			case KafkaTopicCleanUpDocumentsCache:
				cleanUpCache := new(cleanUpDocumentsCache)

				err := json.Unmarshal(msg.Value, cleanUpCache)
				if err != nil {
					log.Error("failed to parse notification from kafka", zap.Error(err))
					continue
				}

				for _, id := range cleanUpCache.DocumentIDs {
					h.documentsCache.Delete(id.String())
				}

			case KafkaTopicCleanUpListsCache:
				cleanUpCache := new(cleanUpListsCache)

				err := json.Unmarshal(msg.Value, cleanUpCache)
				if err != nil {
					log.Error("failed to parse notification from kafka", zap.Error(err))
					continue
				}

				for _, id := range cleanUpCache.UserIDs {
					h.listsCache.Delete(id)
				}
			}

			sess.Commit()

		case <-sess.Context().Done():
			return nil
		}
	}
}
