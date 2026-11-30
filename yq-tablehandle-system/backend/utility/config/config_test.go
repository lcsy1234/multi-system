package config

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gcfg"
)

const testConfig = `
app:
  name: test-app
  env: test
server:
  address: ":9090"
  readTimeout: 2s
  writeTimeout: 3s
database:
  default:
    type: pgsql
    host: db.internal
    port: 5433
    user: app
    pass: "p@ss'word"
    name: app_db
    sslMode: require
    maxIdle: 2
    maxOpen: 8
    maxLifeTime: 5m
asynq:
  redis:
    address: queue.internal:6379
feishu:
  bots:
    default:
      webhook: "https://example.invalid/hook"
grpc:
  clients:
    demo:
      target: "grpc.internal:9090"
http:
  services:
    demo:
      baseURL: "https://api.internal"
`

func loadTestConfig(t *testing.T) *Config {
	t.Helper()
	adapter, err := gcfg.NewAdapterContent(testConfig)
	if err != nil {
		t.Fatalf("NewAdapterContent() error = %v", err)
	}
	gcfgInstance := gcfg.Instance()
	gcfgInstance.SetAdapter(adapter)

	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return cfg
}

func TestLoadMapsNestedConfiguration(t *testing.T) {
	cfg := loadTestConfig(t)

	if cfg.App.Name != "test-app" || cfg.Server.Address != ":9090" {
		t.Fatalf("app/server = %+v %+v", cfg.App, cfg.Server)
	}
	if cfg.Server.ReadTimeout != 2*time.Second {
		t.Fatalf("readTimeout = %s", cfg.Server.ReadTimeout)
	}
	if cfg.Database.Default.Port != 5433 || cfg.Database.Default.SSLMode != "require" {
		t.Fatalf("database = %+v", cfg.Database.Default)
	}
	if cfg.Feishu.Bots["default"].Timeout != 5*time.Second {
		t.Fatalf("feishu timeout = %+v", cfg.Feishu.Bots["default"])
	}
	if cfg.GRPC.Clients["demo"].MaxRecvMsgSize != 4<<20 {
		t.Fatalf("grpc defaults = %+v", cfg.GRPC.Clients["demo"])
	}
	if cfg.GRPC.Server.Address != ":9090" ||
		cfg.GRPC.Server.MaxRecvMsgSize != 4<<20 {
		t.Fatalf("grpc server defaults = %+v", cfg.GRPC.Server)
	}
	if cfg.HTTP.Services["demo"].Retry.Backoff != 200*time.Millisecond {
		t.Fatalf("http defaults = %+v", cfg.HTTP.Services["demo"])
	}
	if len(cfg.Kafka.Brokers) != 1 || cfg.Kafka.Brokers[0] != "127.0.0.1:9092" {
		t.Fatalf("kafka brokers = %v", cfg.Kafka.Brokers)
	}
	kafkaProducer := cfg.Kafka.Producers["default"]
	if kafkaProducer.Topic != "demo.events" || kafkaProducer.BatchTimeout != 100*time.Millisecond {
		t.Fatalf("kafka producer defaults = %+v", kafkaProducer)
	}
	if cfg.Kafka.Consumer.Topic != "demo.events" ||
		cfg.Kafka.Consumer.GroupId != "test-app-worker" {
		t.Fatalf("kafka defaults = %+v", cfg.Kafka)
	}

	if cfg.Kafka.Consumer.MaxRetries != 3 || cfg.Kafka.Consumer.RetryBackoff != time.Second {
		t.Fatalf("kafka consumer retry defaults = %+v", cfg.Kafka.Consumer)
	}
}

func TestEnvironmentOverridesConfiguration(t *testing.T) {
	t.Setenv("DATABASE_DEFAULT_PASS", "from-env")
	t.Setenv("FEISHU_BOTS_DEFAULT_WEBHOOK", "https://env.invalid/hook")
	t.Setenv("GRPC_CLIENTS_DEMO_TARGET", "env.internal:9091")
	t.Setenv("GRPC_SERVER_ADDRESS", "grpc-server.internal:9443")
	t.Setenv("GRPC_SERVER_REFLECTION", "true")
	t.Setenv("KAFKA_BROKERS", "kafka-1:9092, kafka-2:9092")
	t.Setenv("KAFKA_CONSUMER_ENABLED", "true")
	t.Setenv("KAFKA_CONSUMER_GROUPID", "from-env-worker")
	t.Setenv("KAFKA_PRODUCERS_DEFAULT_TOPIC", "env.events")
	t.Setenv("ASYNQ_PRODUCERS_DEFAULT_REDIS_ADDRESS", "asynq-env:6379")

	cfg := loadTestConfig(t)

	if cfg.Database.Default.Pass != "from-env" {
		t.Fatalf("database pass = %q", cfg.Database.Default.Pass)
	}
	if cfg.Feishu.Bots["default"].Webhook != "https://env.invalid/hook" {
		t.Fatalf("webhook = %q", cfg.Feishu.Bots["default"].Webhook)
	}
	if cfg.GRPC.Clients["demo"].Target != "env.internal:9091" {
		t.Fatalf("grpc target = %q", cfg.GRPC.Clients["demo"].Target)
	}
	if cfg.GRPC.Server.Address != "grpc-server.internal:9443" || !cfg.GRPC.Server.Reflection {
		t.Fatalf("grpc server = %+v", cfg.GRPC.Server)
	}
	if len(cfg.Kafka.Brokers) != 2 || cfg.Kafka.Brokers[1] != "kafka-2:9092" {
		t.Fatalf("kafka brokers = %v", cfg.Kafka.Brokers)
	}
	if !cfg.Kafka.Consumer.Enabled || cfg.Kafka.Consumer.GroupId != "from-env-worker" {
		t.Fatalf("kafka consumer = %+v", cfg.Kafka.Consumer)
	}
	if cfg.Kafka.Producers["default"].Topic != "env.events" ||
		cfg.Kafka.Consumer.Topic != "env.events" {
		t.Fatalf("kafka producer env override = %+v", cfg.Kafka)
	}

}

func TestValidationRejectsIncompleteServerTLS(t *testing.T) {
	adapter, _ := gcfg.NewAdapterContent(`
database:
  default:
    name: app_db
grpc:
  server:
    tls:
      enabled: true
`)
	gcfg.Instance().SetAdapter(adapter)

	if _, err := Load(context.Background()); err == nil {
		t.Fatal("expected validation to reject grpc.server.tls without certFile/keyFile")
	}
}

func TestValidationRejectsMissingDatabaseName(t *testing.T) {
	adapter, _ := gcfg.NewAdapterContent("database:\n  default:\n    host: 127.0.0.1\n")
	gcfg.Instance().SetAdapter(adapter)

	if _, err := Load(context.Background()); err == nil {
		t.Fatal("expected validation to reject a missing database name")
	}
}

func TestDSNQuotesSpecialCharacters(t *testing.T) {
	dsn := DBNode{
		Host:    "127.0.0.1",
		Port:    5432,
		User:    "app",
		Pass:    `p@ss'word\with`,
		Name:    "app_db",
		SSLMode: "require",
	}.DSN()

	for _, want := range []string{
		`password='p@ss\'word\\with'`,
		"host='127.0.0.1'",
		"port=5432",
		"dbname='app_db'",
		"sslmode=require",
	} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("DSN %q does not contain %q", dsn, want)
		}
	}
}
