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
	// Discard data cached while this replica was disconnected.
	h.documentsCache.Reset()
	h.listsCache.Reset()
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

			h.handleMessage(msg)

			sess.MarkMessage(msg, "")

			sess.Commit()

		case <-sess.Context().Done():
			return nil
		}
	}
}

func (h *handler) handleMessage(msg *sarama.ConsumerMessage) {
	log.Info("kafka consumed event",
		zap.String("topic", msg.Topic),
		zap.String("value", string(msg.Value)),
	)

	switch msg.Topic {
	case KafkaTopicCleanUpDocumentsCache:
		var payload CleanUpDocumentsCacheMsg
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			log.Error("failed to parse documents cache cleanup event", zap.Error(err))
			return // poison message: skip, but still marked below
		}
		for _, id := range payload.DocumentIDs {
			h.documentsCache.Delete(id.String())
		}

	case KafkaTopicCleanUpListsCache:
		var payload CleanUpListsCacheMsg
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			log.Error("failed to parse lists cache cleanup event", zap.Error(err))
			return
		}
		if payload.ForAll {
			h.listsCache.Reset()
		} else {
			for _, id := range payload.UserIDs {
				h.listsCache.Delete(id)
			}
		}

	default:
		log.Warn("unknown kafka topic", zap.String("topic", msg.Topic))
	}
}
