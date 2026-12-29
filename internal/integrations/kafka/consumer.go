package kafka

import (
	"context"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/log"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type Consumer struct {
	DocumentsCache *lrucache.LRUCache[string]
	ListsCache     *lrucache.LRUCache[int]

	group sarama.ConsumerGroup
}

func NewKafkaConsumer(
	ctx context.Context, brokers []string, documentsCache *lrucache.LRUCache[string], listsCache *lrucache.LRUCache[int],
) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Consumer.Offsets.AutoCommit.Enable = false

	// unique group_id for each replica start
	groupID := "group-" + uuid.NewString()

	group, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return &Consumer{group: group, DocumentsCache: documentsCache, ListsCache: listsCache}, nil
}

func (c *Consumer) Start(ctx context.Context, topics []string, handler sarama.ConsumerGroupHandler) {
	go func() {
		for err := range c.group.Errors() {
			log.Error("kafka consumer error", zap.Error(err))
		}
	}()
	for ctx.Err() == nil {
		if err := c.group.Consume(ctx, topics, handler); err != nil {
			log.Error("kafka consume failed", zap.Error(err))
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

func (c *Consumer) Stop() error {
	if err := c.group.Close(); err != nil {
		return errs.NewStack(err)
	}

	return nil
}
