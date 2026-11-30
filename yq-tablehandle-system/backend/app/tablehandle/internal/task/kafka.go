package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/kafka"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// HeaderRequestID carries the request id from the HTTP producer to the worker.
const HeaderRequestID = "x-request-id"

// KafkaEvent is the demo event published by the HTTP API and consumed by the
// worker. Replace it with real business payloads as the project grows.
type KafkaEvent struct {
	Message     string    `json:"message"`
	RequestId   string    `json:"requestId"`
	PublishedAt time.Time `json:"publishedAt"`
}

// NewKafkaConsumer builds the demo consumer. Business projects usually swap the
// handler for their own dispatcher while keeping the config-driven reader.
func NewKafkaConsumer(cfg config.Kafka) *kafka.Consumer {
	return kafka.NewConsumer(cfg, HandleKafkaEvent)
}

// HandleKafkaEvent logs a demo event. Errors trigger the consumer's bounded
// retry; a malformed record is retried and then dropped with an error log.
func HandleKafkaEvent(ctx context.Context, msg kafka.Message) error {
	var event KafkaEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("decode kafka event: %w", err)
	}

	// Kafka has no request context of its own; reuse the id written by the
	// producer so API and worker logs can be correlated.
	ctx = requestid.With(ctx, firstNonEmpty(msg.Headers[HeaderRequestID], event.RequestId))

	glog.Infof(
		ctx,
		"kafka event received topic=%s partition=%d offset=%d key=%q message=%q",
		msg.Topic, msg.Partition, msg.Offset, msg.Key, event.Message,
	)
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
