package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/log"
)

type AsyncProducer struct {
	producer sarama.AsyncProducer
	done     chan struct{}
}

func NewKafkaAsyncProducer(ctx context.Context, brokers []string) (*AsyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForLocal
	config.Producer.Return.Errors = true

	producer, err := sarama.NewAsyncProducer(brokers, config)
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return &AsyncProducer{producer: producer, done: make(chan struct{})}, nil
}

func (p *AsyncProducer) Start() {
	// In-flight requests may still enqueue messages during HTTP shutdown.
	defer close(p.done)
	for err := range p.producer.Errors() {
		log.Error("message sending error", zap.Error(err))
	}
}

func (p *AsyncProducer) Stop() error {
	p.producer.AsyncClose()
	<-p.done
	return nil
}

func (p *AsyncProducer) SendMessage(topic string, msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return errs.NewStack(err)
	}

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	select {
	case p.producer.Input() <- &sarama.ProducerMessage{Topic: topic, Value: sarama.ByteEncoder(data)}:
		return nil
	case <-timer.C:
		return context.DeadlineExceeded
	}
}
