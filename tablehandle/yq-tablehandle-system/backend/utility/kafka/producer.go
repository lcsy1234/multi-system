// Package kafka provides the template's Kafka producer and consumer.
//
// Producers are global, named instances resolved from configuration on first
// use, following the same pattern as g.Redis("order"):
//
//	producer, err := kafka.Producer("order")
//
// The instance is cached for the process lifetime, so handlers do not receive
// producers through their constructors.
package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/segmentio/kafka-go"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

const defaultProducerName = "default"

// ProducerClient publishes events to one Kafka topic.
type ProducerClient struct {
	name   string
	topic  string
	writer *kafka.Writer
}

var producers = struct {
	sync.Mutex
	items map[string]*ProducerClient
}{items: make(map[string]*ProducerClient)}

// Producer returns the named producer from kafka.producers.<name>, creating it
// on first use and caching it afterwards. With no name it returns the
// "default" producer. No broker connection is opened until the first Publish,
// so an API process can start while Kafka is unavailable.
func Producer(name ...string) (*ProducerClient, error) {
	key := defaultProducerName
	if len(name) > 0 && name[0] != "" {
		key = name[0]
	}

	producers.Lock()
	defer producers.Unlock()
	if producer, ok := producers.items[key]; ok {
		return producer, nil
	}

	cfg := config.Current()
	if cfg == nil {
		return nil, gerror.New("configuration is not initialized")
	}
	producerCfg, ok := cfg.Kafka.Producers[key]
	if !ok {
		return nil, gerror.Newf("kafka producer %q is not configured", key)
	}
	producer := newProducer(key, cfg.Kafka, producerCfg)
	producers.items[key] = producer
	return producer, nil
}

// CloseProducers closes every cached producer. It is called on process
// shutdown; producers created afterwards start from a clean cache.
func CloseProducers() error {
	producers.Lock()
	defer producers.Unlock()
	var errs []error
	for name, producer := range producers.items {
		if err := producer.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close kafka producer %q: %w", name, err))
		}
		delete(producers.items, name)
	}
	return errors.Join(errs...)
}

func newProducer(name string, cfg config.Kafka, producerCfg config.KafkaProducer) *ProducerClient {
	topic := producerCfg.Topic
	if topic == "" {
		topic = "demo.events"
	}
	batchTimeout := producerCfg.BatchTimeout
	if batchTimeout <= 0 {
		batchTimeout = 100 * time.Millisecond
	}
	return &ProducerClient{
		name:  name,
		topic: topic,
		writer: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Topic:        topic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
			BatchTimeout: batchTimeout,
			Transport:    &kafka.Transport{ClientID: cfg.ClientId},
		},
	}
}

// Name returns the configured producer name.
func (p *ProducerClient) Name() string {
	return p.name
}

// Topic returns the configured destination topic.
func (p *ProducerClient) Topic() string {
	return p.topic
}

// Publish sends one event. The key selects the partition, so events sharing a
// key are delivered in order. headers become Kafka record headers.
func (p *ProducerClient) Publish(
	ctx context.Context,
	key string,
	value []byte,
	headers map[string]string,
) error {
	msg := kafka.Message{
		Key:   []byte(key),
		Value: value,
		Time:  time.Now(),
	}
	for name, headerValue := range headers {
		msg.Headers = append(msg.Headers, kafka.Header{Key: name, Value: []byte(headerValue)})
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("publish to kafka topic %s: %w", p.topic, err)
	}
	return nil
}

// PublishJSON marshals value and publishes it.
func (p *ProducerClient) PublishJSON(
	ctx context.Context,
	key string,
	value any,
	headers map[string]string,
) error {
	body, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode kafka event: %w", err)
	}
	return p.Publish(ctx, key, body, headers)
}

// Close flushes pending batches and closes the underlying writer.
func (p *ProducerClient) Close() error {
	return p.writer.Close()
}
