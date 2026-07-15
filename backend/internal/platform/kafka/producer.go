package kafka

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Message struct {
	Key           []byte
	Value         any
	CorrelationID string
}

type Producer struct {
	client *kgo.Client
	topic  string
}

func NewProducer(brokers []string, topic string) (*Producer, error) {
	if len(brokers) == 0 {
		return nil, errors.New("kafka brokers are not configured")
	}
	if topic == "" {
		return nil, errors.New("kafka topic is not configured")
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.DefaultProduceTopic(topic),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		return nil, err
	}

	return &Producer{client: client, topic: topic}, nil
}

func (producer *Producer) Publish(ctx context.Context, messages []Message) error {
	for _, message := range messages {
		value, err := json.Marshal(message.Value)
		if err != nil {
			return err
		}

		record := &kgo.Record{
			Topic: producer.topic,
			Key:   message.Key,
			Value: value,
			Headers: []kgo.RecordHeader{
				{Key: "X-Correlation-ID", Value: []byte(message.CorrelationID)},
			},
		}

		if err := producer.client.ProduceSync(ctx, record).FirstErr(); err != nil {
			return err
		}
	}

	return nil
}

func (producer *Producer) Ping(ctx context.Context) error {
	return producer.client.Ping(ctx)
}

func (producer *Producer) Close() {
	producer.client.Close()
}
