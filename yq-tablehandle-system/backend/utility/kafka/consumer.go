package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/segmentio/kafka-go"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

// Message is the part of a Kafka record passed to handlers. Application code
// depends on this type instead of the client's kafka.Message, which keeps
// handlers easy to test.
type Message struct {
	Topic     string
	Partition int
	Offset    int64
	Key       string
	Value     []byte
	Headers   map[string]string
	Time      time.Time
}

// Handler processes one message. A returned error triggers a bounded retry;
// after maxRetries the offset is still committed so one bad record cannot block
// the partition forever. Return nil to acknowledge the message.
type Handler func(ctx context.Context, msg Message) error

// Consumer reads one topic as part of a consumer group.
type Consumer struct {
	reader       *kafka.Reader
	handler      Handler
	maxRetries   int
	retryBackoff time.Duration

	mu      sync.Mutex
	cancel  context.CancelFunc
	started bool
	done    chan struct{}
}

// NewConsumer builds a consumer from configuration. When the consumer is
// disabled the returned value has no reader and Start/Shutdown are no-ops.
func NewConsumer(cfg config.Kafka, handler Handler) *Consumer {
	consumer := &Consumer{
		handler:      handler,
		maxRetries:   cfg.Consumer.MaxRetries,
		retryBackoff: cfg.Consumer.RetryBackoff,
		done:         make(chan struct{}),
	}
	if cfg.Consumer.MaxRetries == 0 {
		consumer.maxRetries = 3
	}
	if cfg.Consumer.RetryBackoff <= 0 {
		consumer.retryBackoff = time.Second
	}
	if !cfg.Consumer.Enabled {
		return consumer
	}

	startOffset := kafka.LastOffset
	if cfg.Consumer.StartOffset == "first" {
		startOffset = kafka.FirstOffset
	}
	minBytes := cfg.Consumer.MinBytes
	if minBytes <= 0 {
		minBytes = 1
	}
	maxBytes := cfg.Consumer.MaxBytes
	if maxBytes < minBytes {
		maxBytes = 10 << 20
	}
	maxWait := cfg.Consumer.MaxWait
	if maxWait <= 0 {
		maxWait = time.Second
	}

	consumer.reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.Consumer.GroupId,
		Topic:          cfg.Consumer.Topic,
		MinBytes:       minBytes,
		MaxBytes:       maxBytes,
		MaxWait:        maxWait,
		StartOffset:    startOffset,
		CommitInterval: 0, // commit explicitly, after the handler succeeds
		Dialer:         &kafka.Dialer{ClientID: cfg.ClientId},
	})
	return consumer
}

// Enabled reports whether a broker reader was configured.
func (c *Consumer) Enabled() bool {
	return c.reader != nil
}

// Start consumes in a background goroutine. It returns immediately; errors are
// logged and retried with exponential backoff until Shutdown is called.
func (c *Consumer) Start(ctx context.Context) {
	if c.reader == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		return
	}
	c.started = true
	// A command context may be cancelled by the caller; the consumer keeps its
	// own lifetime and is stopped explicitly through Shutdown.
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	c.cancel = cancel

	go func() {
		defer close(c.done)
		backoff := time.Second
		for {
			err := c.run(runCtx)
			if runCtx.Err() != nil {
				return
			}
			glog.Errorf(runCtx, "kafka consumer stopped: %v (retrying in %s)", err, backoff)
			select {
			case <-runCtx.Done():
				return
			case <-time.After(backoff):
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
		}
	}()
}

// Shutdown stops fetching, waits for the in-flight message, and closes the
// reader. It is safe to call when the consumer was never started.
func (c *Consumer) Shutdown(ctx context.Context) error {
	if c.reader == nil {
		return nil
	}
	c.mu.Lock()
	cancel := c.cancel
	started := c.started
	c.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if started {
		select {
		case <-c.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return c.reader.Close()
}

// run fetches and handles messages until ctx is cancelled.
func (c *Consumer) run(ctx context.Context) error {
	for {
		raw, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch kafka message: %w", err)
		}

		c.handle(ctx, toMessage(raw))

		// Commit even when the handler exhausted its retries: the failure is in
		// the log, and a poison record must not stall the partition.
		if err := c.reader.CommitMessages(ctx, raw); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit kafka offset %d: %w", raw.Offset, err)
		}
	}
}

func (c *Consumer) handle(ctx context.Context, msg Message) {
	for attempt := 0; ; attempt++ {
		err := c.handler(ctx, msg)
		if err == nil {
			return
		}
		if attempt >= c.maxRetries {
			glog.Errorf(
				ctx,
				"kafka message dropped after %d retries topic=%s partition=%d offset=%d: %v",
				c.maxRetries, msg.Topic, msg.Partition, msg.Offset, err,
			)
			return
		}
		glog.Warningf(
			ctx,
			"kafka handler failed topic=%s offset=%d attempt=%d/%d: %v",
			msg.Topic, msg.Offset, attempt+1, c.maxRetries, err,
		)
		select {
		case <-ctx.Done():
			return
		case <-time.After(c.retryBackoff):
		}
	}
}

func toMessage(raw kafka.Message) Message {
	msg := Message{
		Topic:     raw.Topic,
		Partition: raw.Partition,
		Offset:    raw.Offset,
		Key:       string(raw.Key),
		Value:     raw.Value,
		Time:      raw.Time,
	}
	if len(raw.Headers) > 0 {
		msg.Headers = make(map[string]string, len(raw.Headers))
		for _, header := range raw.Headers {
			msg.Headers[header.Key] = string(header.Value)
		}
	}
	return msg
}
