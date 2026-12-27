package kafka

import (
	"context"
	"os"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/log"
)

type Consumer struct {
	DocumentsRepo domains.DocumentsRepo

	group sarama.ConsumerGroup
}

func NewKafkaConsumer(ctx context.Context, brokers []string, documentsRepo domains.DocumentsRepo) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	config.Consumer.Offsets.AutoCommit.Enable = false

	// unique group_id for each replica
	groupID := os.Getenv("HOSTNAME")

	group, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return &Consumer{group: group, DocumentsRepo: documentsRepo}, nil
}

func (c *Consumer) Start(ctx context.Context, topics []string, handler sarama.ConsumerGroupHandler) {
	for {
		select {
		case <-ctx.Done():
			return

		default:
			if err := c.group.Consume(ctx, topics, handler); err != nil {
				log.Error("kafka consume failed", zap.Error(err))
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
