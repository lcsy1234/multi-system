package kafka

import (
	"context"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

func TestToMessageCopiesFieldsAndHeaders(t *testing.T) {
	now := time.Now()
	raw := kafka.Message{
		Topic:     "demo.events",
		Partition: 2,
		Offset:    42,
		Key:       []byte("order-1"),
		Value:     []byte(`{"message":"hello"}`),
		Time:      now,
		Headers: []kafka.Header{
			{Key: "x-request-id", Value: []byte("req-1")},
		},
	}

	msg := toMessage(raw)
	if msg.Topic != raw.Topic || msg.Partition != raw.Partition || msg.Offset != raw.Offset {
		t.Fatalf("message metadata = %+v", msg)
	}
	if msg.Key != "order-1" || string(msg.Value) != `{"message":"hello"}` {
		t.Fatalf("message payload = %+v", msg)
	}
	if msg.Headers["x-request-id"] != "req-1" {
		t.Fatalf("headers = %v", msg.Headers)
	}
	if !msg.Time.Equal(now) {
		t.Fatalf("time = %s", msg.Time)
	}
}

func TestDisabledConsumerIsANoOp(t *testing.T) {
	consumer := NewConsumer(config.Kafka{
		Brokers: []string{"127.0.0.1:9092"},
		Consumer: config.KafkaConsumer{
			Enabled: false,
			Topic:   "demo.events",
		},
	}, func(context.Context, Message) error { return nil })

	if consumer.Enabled() {
		t.Fatal("disabled consumer should not have a reader")
	}
	consumer.Start(context.Background())
	if err := consumer.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
}
