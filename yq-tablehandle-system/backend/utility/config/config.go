// Package config loads the application configuration from GoFrame's config
// adapter (local file or Nacos) into typed structures.
//
// Priority for every field that supports environment overrides is:
//
//	command line > environment variable > config adapter > default
//
// which is what g.Cfg().MustGetEffective implements. Environment keys are the
// uppercase, dot-to-underscore form of the config pattern, e.g.
// "database.default.pass" becomes DATABASE_DEFAULT_PASS.
package config

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// Config is the root of the application configuration.
type Config struct {
	App      App      `json:"app"      gconv:"app"`
	Server   Server   `json:"server"   gconv:"server"`
	Logger   Logger   `json:"logger"   gconv:"logger"`
	Nacos    Nacos    `json:"nacos"    gconv:"nacos"`
	Database Database `json:"database" gconv:"database"`
	Redis    Redis    `json:"redis"    gconv:"redis"`
	Asynq    Asynq    `json:"asynq"    gconv:"asynq"`
	Kafka    Kafka    `json:"kafka"    gconv:"kafka"`
	Feishu   Feishu   `json:"feishu"   gconv:"feishu"`
	GRPC     GRPC     `json:"grpc"     gconv:"grpc"`
	HTTP     HTTP     `json:"http"     gconv:"http"`
	Infra    Infra    `json:"infra"    gconv:"infra"`
}
type Infra struct {
	AppCode     string `json:"appCode"`
	Gateway     string `json:"gateway"`
	AppKey      string `json:"appKey"`
	Secret      string `json:"secret"`
	ServiceCode string `json:"serviceCode"`
}
type App struct {
	Name string `json:"name" gconv:"name"`
	Env  string `json:"env"  gconv:"env"`
}

type Server struct {
	Address      string        `json:"address"      gconv:"address"`
	ReadTimeout  time.Duration `json:"readTimeout"  gconv:"readTimeout"`
	WriteTimeout time.Duration `json:"writeTimeout" gconv:"writeTimeout"`
}

type Logger struct {
	Level string `json:"level" gconv:"level"`
}

// Nacos is the bootstrap block. It is always read from the local file (or
// environment) before the Nacos adapter replaces the file adapter.
type Nacos struct {
	Enabled   bool     `json:"enabled"   gconv:"enabled"`
	Servers   []string `json:"servers"   gconv:"servers"`
	Namespace string   `json:"namespace" gconv:"namespace"`
	Group     string   `json:"group"     gconv:"group"`
	DataId    string   `json:"dataId"    gconv:"dataId"`
	Username  string   `json:"username"  gconv:"username"`
	Password  string   `json:"password"  gconv:"password"`
	TimeoutMs uint64   `json:"timeoutMs" gconv:"timeoutMs"`
	LogLevel  string   `json:"logLevel"  gconv:"logLevel"`
	Watch     bool     `json:"watch"     gconv:"watch"`
}

type Database struct {
	Default DBNode `json:"default" gconv:"default"`
}

// DBNode mirrors the fields GoFrame's gdb expects, plus SSLMode which is used
// when building the DSN for goose (gdb's pgsql driver defaults to sslmode=disable).
type DBNode struct {
	Type         string        `json:"type"        gconv:"type"`
	Host         string        `json:"host"        gconv:"host"`
	Port         int           `json:"port"        gconv:"port"`
	User         string        `json:"user"        gconv:"user"`
	Pass         string        `json:"pass"        gconv:"pass"`
	Name         string        `json:"name"        gconv:"name"`
	Charset      string        `json:"charset"     gconv:"charset"`
	Namespace    string        `json:"namespace"   gconv:"namespace"`
	SSLMode      string        `json:"sslMode"     gconv:"sslMode"`
	Extra        string        `json:"extra"       gconv:"extra"`
	MaxIdle      int           `json:"maxIdle"     gconv:"maxIdle"`
	MaxOpen      int           `json:"maxOpen"     gconv:"maxOpen"`
	MaxLifeTime  time.Duration `json:"maxLifeTime" gconv:"maxLifeTime"`
	MaxIdleTime  time.Duration `json:"maxIdleTime" gconv:"maxIdleTime"`
	QueryTimeout time.Duration `json:"queryTimeout" gconv:"queryTimeout"`
	ExecTimeout  time.Duration `json:"execTimeout"  gconv:"execTimeout"`
}

// DSN returns a lib/pq key/value connection string. It is used by goose and by
// any code that needs a plain database/sql handle.
func (d DBNode) DSN() string {
	sslMode := d.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	parts := []string{
		"host=" + quoteDSNValue(d.Host),
		fmt.Sprintf("port=%d", d.Port),
		"user=" + quoteDSNValue(d.User),
		"password=" + quoteDSNValue(d.Pass),
		"dbname=" + quoteDSNValue(d.Name),
		"sslmode=" + sslMode,
	}
	return strings.Join(parts, " ")
}

// quoteDSNValue quotes a lib/pq key/value parameter. lib/pq accepts a value
// wrapped in single quotes with backslashes and single quotes escaped.
func quoteDSNValue(v string) string {
	if v == "" {
		return "''"
	}
	replacer := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	return "'" + replacer.Replace(v) + "'"
}

type Redis struct {
	Default RedisNode `json:"default" gconv:"default"`
}

type RedisNode struct {
	Address  string `json:"address"  gconv:"address"`
	Password string `json:"password" gconv:"password"`
	DB       int    `json:"db"       gconv:"db"`
}

// Asynq keeps its own Redis block so queues can point at a different instance
// than the cache used by GoFrame's redis component.
type Asynq struct {
	Default Worker            `json:"default"   gconv:"default"`
	Workers map[string]Worker `json:"workers"   gconv:"workers"`
}
type Worker struct {
	AsynqProducer
	Monitor Monitor        `json:"monitor"     gconv:"monitor"`
	Servers []ServerConfig `json:"servers"     gconv:"servers"` // 每个元素是一个独立的server，一个server可以包含一个或多个不同权重与消费并发设置的queue
	Cron    []CronConfig   `json:"cron"        gconv:"cron"`    // 定时任务
}
type CronConfig struct {
	Spec    string                 `yaml:"spec"    json:"spec"`    // cron 表达式
	Type    string                 `yaml:"type"    json:"type"`    // 任务类型
	Payload map[string]interface{} `yaml:"payload" json:"payload"` // 任务数据
}

type ServerConfig struct {
	Queues      map[string]int `json:"queues"`      // 队列名称与权重
	Concurrency int            `json:"concurrency"` // 消费者并发协程数，0=根据CPU核数自动配置并发数
}

// AsynqProducer overrides the connection and retry policy for one named
// producer. Omitted fields inherit the top-level asynq block, so the usual
// configuration only needs `producers: {default: {}}` (or nothing at all).
type AsynqProducer struct {
	Redis       RedisNode     `json:"redis"       gconv:"redis"`
	MaxRetry    int           `json:"maxRetry"    gconv:"maxRetry"`
	TaskTimeout time.Duration `json:"taskTimeout" gconv:"taskTimeout"`
	Retention   time.Duration `json:"retention"   gconv:"retention"`
}

type Monitor struct {
	Path        string `json:"path"  gconv:"path"`
	AuthEnabled bool   `json:"authEnabled" gconv:"authEnabled"` // 是否开启鉴权
}

// Kafka configures the demo producers and consumer. Producers are looked up by
// name (like g.Redis("order")) and share the broker list.
type Kafka struct {
	Brokers   []string                 `json:"brokers"   gconv:"brokers"`
	ClientId  string                   `json:"clientId"  gconv:"clientId"`
	Producers map[string]KafkaProducer `json:"producers" gconv:"producers"`
	Consumer  KafkaConsumer            `json:"consumer"  gconv:"consumer"`
}

// KafkaProducer uses a synchronous writer: Publish returns only after the
// broker acknowledged the batch, so callers can map failures to HTTP errors.
type KafkaProducer struct {
	Topic        string        `json:"topic"        gconv:"topic"`
	BatchTimeout time.Duration `json:"batchTimeout" gconv:"batchTimeout"`
}

// KafkaConsumer uses a consumer group. StartOffset is "first" or "last" and
// only applies when the group has no committed offset for a partition.
type KafkaConsumer struct {
	Enabled      bool          `json:"enabled"     gconv:"enabled"`
	Topic        string        `json:"topic"       gconv:"topic"`
	GroupId      string        `json:"groupId"     gconv:"groupId"`
	StartOffset  string        `json:"startOffset" gconv:"startOffset"`
	MinBytes     int           `json:"minBytes"    gconv:"minBytes"`
	MaxBytes     int           `json:"maxBytes"    gconv:"maxBytes"`
	MaxWait      time.Duration `json:"maxWait"     gconv:"maxWait"`
	MaxRetries   int           `json:"maxRetries"  gconv:"maxRetries"`
	RetryBackoff time.Duration `json:"retryBackoff" gconv:"retryBackoff"`
}

type Feishu struct {
	Bots map[string]Bot `json:"bots" gconv:"bots"`
}

type Bot struct {
	Webhook string        `json:"webhook" gconv:"webhook"`
	Secret  string        `json:"secret"  gconv:"secret"`
	Timeout time.Duration `json:"timeout" gconv:"timeout"`
}

// GRPC contains the server started by the grpc sub-command and the external
// clients used by business code.
type GRPC struct {
	Server  GRPCServer            `json:"server"  gconv:"server"`
	Clients map[string]GRPCClient `json:"clients" gconv:"clients"`
}

// GRPCServer configures the gRPC listener. Address ":9090" listens on all
// interfaces.
type GRPCServer struct {
	Address        string    `json:"address"        gconv:"address"`
	MaxRecvMsgSize int       `json:"maxRecvMsgSize" gconv:"maxRecvMsgSize"`
	MaxSendMsgSize int       `json:"maxSendMsgSize" gconv:"maxSendMsgSize"`
	Reflection     bool      `json:"reflection"     gconv:"reflection"`
	TLS            ServerTLS `json:"tls"            gconv:"tls"`
}

// ServerTLS enables transport security for the gRPC server. Both files are
// required when enabled.
type ServerTLS struct {
	Enabled  bool   `json:"enabled"  gconv:"enabled"`
	CertFile string `json:"certFile" gconv:"certFile"`
	KeyFile  string `json:"keyFile"  gconv:"keyFile"`
}

type GRPCClient struct {
	Target         string        `json:"target"         gconv:"target"`
	Timeout        time.Duration `json:"timeout"        gconv:"timeout"`
	TLS            TLS           `json:"tls"            gconv:"tls"`
	Keepalive      Keepalive     `json:"keepalive"      gconv:"keepalive"`
	MaxRecvMsgSize int           `json:"maxRecvMsgSize" gconv:"maxRecvMsgSize"`
}

type TLS struct {
	Enabled    bool   `json:"enabled"    gconv:"enabled"`
	CAFile     string `json:"caFile"     gconv:"caFile"`
	ServerName string `json:"serverName" gconv:"serverName"`
}

type Keepalive struct {
	Time                time.Duration `json:"time"                gconv:"time"`
	Interval            time.Duration `json:"interval"            gconv:"interval"`
	PermitWithoutStream bool          `json:"permitWithoutStream" gconv:"permitWithoutStream"`
}

type HTTP struct {
	Services map[string]HTTPService `json:"services" gconv:"services"`
}

type HTTPService struct {
	BaseURL string            `json:"baseURL" gconv:"baseURL"`
	Timeout time.Duration     `json:"timeout" gconv:"timeout"`
	Headers map[string]string `json:"headers" gconv:"headers"`
	Auth    HTTPAuth          `json:"auth"    gconv:"auth"`
	Retry   HTTPRetry         `json:"retry"   gconv:"retry"`
}

type HTTPAuth struct {
	Type     string `json:"type"     gconv:"type"` // "", "bearer" or "basic"
	Token    string `json:"token"    gconv:"token"`
	Username string `json:"username" gconv:"username"`
	Password string `json:"password" gconv:"password"`
}

type HTTPRetry struct {
	Max     int           `json:"max"     gconv:"max"`
	Backoff time.Duration `json:"backoff" gconv:"backoff"`
}

// Load reads all configuration from the active g.Cfg() adapter and validates it.
func Load(ctx context.Context) (*Config, error) {
	var cfg Config
	if err := gconv.Struct(g.Cfg().MustData(ctx), &cfg); err != nil {
		return nil, gerror.Wrap(err, "decode configuration failed")
	}
	applyEnvOverrides(ctx, &cfg)
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// applyEnvOverrides re-reads the fields that are commonly injected by the
// deployment environment. MustGetEffective already returns the config value
// when no environment or command-line override exists.
func applyEnvOverrides(ctx context.Context, cfg *Config) {
	overrideString(ctx, "app.name", &cfg.App.Name)
	overrideString(ctx, "app.env", &cfg.App.Env)
	overrideString(ctx, "server.address", &cfg.Server.Address)

	for _, item := range []struct {
		pattern string
		target  *string
	}{
		{"database.default.host", &cfg.Database.Default.Host},
		{"database.default.user", &cfg.Database.Default.User},
		{"database.default.pass", &cfg.Database.Default.Pass},
		{"database.default.name", &cfg.Database.Default.Name},
		{"database.default.sslMode", &cfg.Database.Default.SSLMode},
		{"redis.default.address", &cfg.Redis.Default.Address},
		{"redis.default.password", &cfg.Redis.Default.Password},
		{"asynq.default.redis.address", &cfg.Asynq.Default.Redis.Address},
		{"asynq.default.redis.password", &cfg.Asynq.Default.Redis.Password},
	} {
		overrideString(ctx, item.pattern, item.target)
	}
	cfg.Database.Default.Port = overrideInt(ctx, "database.default.port", cfg.Database.Default.Port)

	overrideStringList(ctx, "kafka.brokers", &cfg.Kafka.Brokers)
	overrideString(ctx, "kafka.clientId", &cfg.Kafka.ClientId)
	if len(cfg.Kafka.Producers) == 0 {
		cfg.Kafka.Producers = map[string]KafkaProducer{"default": {}}
	}
	for name, producer := range cfg.Kafka.Producers {
		overrideString(ctx, "kafka.producers."+name+".topic", &producer.Topic)
		cfg.Kafka.Producers[name] = producer
	}
	overrideString(ctx, "kafka.consumer.topic", &cfg.Kafka.Consumer.Topic)
	overrideString(ctx, "kafka.consumer.groupId", &cfg.Kafka.Consumer.GroupId)
	overrideString(ctx, "kafka.consumer.startOffset", &cfg.Kafka.Consumer.StartOffset)
	cfg.Kafka.Consumer.Enabled = overrideBool(ctx, "kafka.consumer.enabled", cfg.Kafka.Consumer.Enabled)

	for name, producer := range cfg.Asynq.Workers {
		overrideString(ctx, "asynq."+name+".redis.address", &producer.Redis.Address)
		overrideString(ctx, "asynq."+name+".redis.password", &producer.Redis.Password)
		producer.Redis.DB = overrideInt(ctx, "asynq."+name+".redis.db", producer.Redis.DB)
		cfg.Asynq.Workers[name] = producer
	}

	// Nacos bootstrap values are overridable too, so containers can enable
	// the config center without a custom config file.
	cfg.Nacos.Enabled = overrideBool(ctx, "nacos.enabled", cfg.Nacos.Enabled)
	cfg.Nacos.Watch = overrideBool(ctx, "nacos.watch", cfg.Nacos.Watch)
	overrideStringList(ctx, "nacos.servers", &cfg.Nacos.Servers)
	for _, item := range []struct {
		pattern string
		target  *string
	}{
		{"nacos.namespace", &cfg.Nacos.Namespace},
		{"nacos.group", &cfg.Nacos.Group},
		{"nacos.dataId", &cfg.Nacos.DataId},
		{"nacos.username", &cfg.Nacos.Username},
		{"nacos.password", &cfg.Nacos.Password},
		{"nacos.logLevel", &cfg.Nacos.LogLevel},
	} {
		overrideString(ctx, item.pattern, item.target)
	}

	// A bot can be enabled purely through environment variables.
	if len(cfg.Feishu.Bots) == 0 {
		cfg.Feishu.Bots = map[string]Bot{"default": {}}
	}
	for name, bot := range cfg.Feishu.Bots {
		overrideString(ctx, "feishu.bots."+name+".webhook", &bot.Webhook)
		overrideString(ctx, "feishu.bots."+name+".secret", &bot.Secret)
		cfg.Feishu.Bots[name] = bot
	}
	overrideString(ctx, "grpc.server.address", &cfg.GRPC.Server.Address)
	cfg.GRPC.Server.Reflection = overrideBool(ctx, "grpc.server.reflection", cfg.GRPC.Server.Reflection)
	cfg.GRPC.Server.TLS.Enabled = overrideBool(ctx, "grpc.server.tls.enabled", cfg.GRPC.Server.TLS.Enabled)
	overrideString(ctx, "grpc.server.tls.certFile", &cfg.GRPC.Server.TLS.CertFile)
	overrideString(ctx, "grpc.server.tls.keyFile", &cfg.GRPC.Server.TLS.KeyFile)
	for name, client := range cfg.GRPC.Clients {
		overrideString(ctx, "grpc.clients."+name+".target", &client.Target)
		cfg.GRPC.Clients[name] = client
	}
	for name, service := range cfg.HTTP.Services {
		overrideString(ctx, "http.services."+name+".baseURL", &service.BaseURL)
		cfg.HTTP.Services[name] = service
	}
}

func overrideString(ctx context.Context, pattern string, target *string) {
	if v := g.Cfg().MustGetEffective(ctx, pattern); v != nil && v.String() != "" {
		*target = v.String()
	}
}

func overrideInt(ctx context.Context, pattern string, def int) int {
	if v := g.Cfg().MustGetEffective(ctx, pattern); v != nil && v.String() != "" {
		return v.Int()
	}
	return def
}

// overrideStringList accepts both a YAML/JSON array and a comma-separated
// environment value. gvar.String() renders an array as JSON, so using Strings()
// avoids turning ["a:9092"] into a single malformed element.
func overrideStringList(ctx context.Context, pattern string, target *[]string) {
	v := g.Cfg().MustGetEffective(ctx, pattern)
	if v == nil {
		return
	}
	values := v.Strings()
	switch len(values) {
	case 0:
		return
	case 1:
		if parts := splitList(values[0]); len(parts) > 0 {
			*target = parts
		}
	default:
		*target = values
	}
}

func overrideBool(ctx context.Context, pattern string, def bool) bool {
	if v := g.Cfg().MustGetEffective(ctx, pattern); v != nil && v.String() != "" {
		return v.Bool()
	}
	return def
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (c *Config) validate() error {
	if c.App.Name == "" {
		c.App.Name = "gf-template"
	}
	if c.App.Env == "" {
		c.App.Env = "local"
	}
	if c.Server.Address == "" {
		c.Server.Address = ":8080"
	}
	if c.Server.ReadTimeout <= 0 {
		c.Server.ReadTimeout = 10 * time.Second
	}
	if c.Server.WriteTimeout <= 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Logger.Level == "" {
		c.Logger.Level = "info"
	}

	if c.Nacos.Enabled {
		if len(c.Nacos.Servers) == 0 {
			return gerror.New("nacos.enabled is true but nacos.servers is empty")
		}
		if c.Nacos.DataId == "" {
			return gerror.New("nacos.enabled is true but nacos.dataId is empty")
		}
		if c.Nacos.Group == "" {
			c.Nacos.Group = "DEFAULT_GROUP"
		}
		if c.Nacos.TimeoutMs == 0 {
			c.Nacos.TimeoutMs = 5000
		}
		if c.Nacos.LogLevel == "" {
			c.Nacos.LogLevel = "warn"
		}
	}

	db := &c.Database.Default
	if db.Type == "" {
		db.Type = "pgsql"
	}
	if db.Host == "" {
		db.Host = "127.0.0.1"
	}
	if db.Port == 0 {
		db.Port = 5432
	}
	if db.Name == "" {
		return gerror.New("database.default.name is required")
	}
	if db.SSLMode == "" {
		db.SSLMode = "disable"
	}
	if db.MaxIdle == 0 {
		db.MaxIdle = 5
	}
	if db.MaxOpen == 0 {
		db.MaxOpen = 20
	}
	if db.MaxLifeTime == 0 {
		db.MaxLifeTime = 30 * time.Minute
	}

	if c.Redis.Default.Address == "" {
		c.Redis.Default.Address = "127.0.0.1:6379"
	}
	if c.Asynq.Default.Redis.Address == "" {
		c.Asynq.Default.Redis.Address = c.Redis.Default.Address
	}

	if c.Asynq.Default.MaxRetry < 0 {
		c.Asynq.Default.MaxRetry = 0
	}
	if c.Asynq.Default.TaskTimeout <= 0 {
		c.Asynq.Default.TaskTimeout = 30 * time.Second
	}
	if c.Asynq.Default.Retention <= 0 {
		c.Asynq.Default.Retention = 24 * time.Hour
	}

	kafka := &c.Kafka
	if len(kafka.Brokers) == 0 {
		kafka.Brokers = []string{"127.0.0.1:9092"}
	}
	if kafka.ClientId == "" {
		kafka.ClientId = c.App.Name
	}
	if len(kafka.Producers) == 0 {
		kafka.Producers = map[string]KafkaProducer{"default": {}}
	}
	for name, producer := range kafka.Producers {
		if producer.Topic == "" {
			producer.Topic = "demo.events"
		}
		if producer.BatchTimeout <= 0 {
			producer.BatchTimeout = 100 * time.Millisecond
		}
		kafka.Producers[name] = producer
	}
	if kafka.Consumer.Topic == "" {
		kafka.Consumer.Topic = kafka.Producers["default"].Topic
		if kafka.Consumer.Topic == "" {
			kafka.Consumer.Topic = "demo.events"
		}
	}
	if kafka.Consumer.GroupId == "" {
		kafka.Consumer.GroupId = c.App.Name + "-worker"
	}
	if kafka.Consumer.StartOffset == "" {
		kafka.Consumer.StartOffset = "last"
	}
	switch kafka.Consumer.StartOffset {
	case "first", "last":
	default:
		return gerror.Newf("kafka.consumer.startOffset must be first or last, got %q", kafka.Consumer.StartOffset)
	}
	if kafka.Consumer.MinBytes <= 0 {
		kafka.Consumer.MinBytes = 1
	}
	if kafka.Consumer.MaxBytes < kafka.Consumer.MinBytes {
		kafka.Consumer.MaxBytes = 10 << 20
	}
	if kafka.Consumer.MaxWait <= 0 {
		kafka.Consumer.MaxWait = time.Second
	}
	if kafka.Consumer.MaxRetries < 0 {
		return gerror.New("kafka.consumer.maxRetries must not be negative")
	}
	if kafka.Consumer.MaxRetries == 0 {
		kafka.Consumer.MaxRetries = 3
	}
	if kafka.Consumer.RetryBackoff <= 0 {
		kafka.Consumer.RetryBackoff = time.Second
	}

	if len(c.Feishu.Bots) == 0 {
		c.Feishu.Bots = map[string]Bot{"default": {}}
	}
	for name, bot := range c.Feishu.Bots {
		if bot.Timeout <= 0 {
			bot.Timeout = 5 * time.Second
		}
		c.Feishu.Bots[name] = bot
	}

	grpcServer := &c.GRPC.Server
	if grpcServer.Address == "" {
		grpcServer.Address = ":9090"
	}
	if grpcServer.MaxRecvMsgSize <= 0 {
		grpcServer.MaxRecvMsgSize = 4 << 20
	}
	if grpcServer.MaxSendMsgSize <= 0 {
		grpcServer.MaxSendMsgSize = 4 << 20
	}
	if grpcServer.TLS.Enabled && (grpcServer.TLS.CertFile == "" || grpcServer.TLS.KeyFile == "") {
		return gerror.New("grpc.server.tls.enabled is true but certFile or keyFile is empty")
	}

	for name, client := range c.GRPC.Clients {
		if client.Target == "" {
			return gerror.Newf("grpc.clients.%s.target is required", name)
		}
		if client.Timeout <= 0 {
			client.Timeout = 3 * time.Second
		}
		if client.MaxRecvMsgSize <= 0 {
			client.MaxRecvMsgSize = 4 << 20
		}
		if client.Keepalive.Time <= 0 {
			client.Keepalive.Time = 30 * time.Second
		}
		if client.Keepalive.Interval <= 0 {
			client.Keepalive.Interval = 10 * time.Second
		}
		c.GRPC.Clients[name] = client
	}

	for name, service := range c.HTTP.Services {
		if service.BaseURL == "" {
			return gerror.Newf("http.services.%s.baseURL is required", name)
		}
		if service.Timeout <= 0 {
			service.Timeout = 5 * time.Second
		}
		if service.Retry.Backoff <= 0 {
			service.Retry.Backoff = 200 * time.Millisecond
		}
		c.HTTP.Services[name] = service
	}

	return nil
}

// current holds the validated snapshot used by global component accessors
// such as task.Producer() and kafka.Producer(), mirroring g.Redis("order").
var current atomic.Pointer[Config]

// SetCurrent publishes a snapshot for global component accessors. infra.Init
// and Manager.Reload call it; application code normally does not.
func SetCurrent(cfg *Config) {
	current.Store(cfg)
}

// Current returns the latest published snapshot, or nil before initialization.
func Current() *Config {
	return current.Load()
}

// Manager holds the current configuration snapshot and supports atomic
// replacement when Nacos reports a change.
type Manager struct {
	mu  sync.RWMutex
	cfg *Config
}

func NewManager(cfg *Config) *Manager {
	return &Manager{cfg: cfg}
}

// Reload re-reads the active adapter and swaps the snapshot. On failure the
// previous snapshot is kept, so a bad remote edit cannot break a running process.
func (m *Manager) Reload(ctx context.Context) error {
	cfg, err := Load(ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.cfg = cfg
	m.mu.Unlock()
	SetCurrent(cfg)
	return nil
}

// Current returns the latest configuration snapshot.
func (m *Manager) Current() *Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}
