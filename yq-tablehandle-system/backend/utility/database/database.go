// Package database configures the GoFrame ORM and exposes small helpers used
// by readiness probes and goose migrations.
package database

import (
	"context"
	"fmt"

	// Register the PostgreSQL driver with GoFrame's gdb component.
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

// Configure installs the typed configuration into gdb. Explicit installation
// (instead of letting gdb read g.Cfg()) guarantees that environment overrides
// applied by the config package are honored.
func Configure(node config.DBNode) error {
	return gdb.SetConfig(gdb.Config{
		gdb.DefaultGroupName: gdb.ConfigGroup{{
			Type:             node.Type,
			Host:             node.Host,
			Port:             fmt.Sprintf("%d", node.Port),
			User:             node.User,
			Pass:             node.Pass,
			Name:             node.Name,
			Charset:          node.Charset,
			Namespace:        node.Namespace,
			Extra:            node.Extra,
			MaxIdleConnCount: node.MaxIdle,
			MaxOpenConnCount: node.MaxOpen,
			MaxConnLifeTime:  node.MaxLifeTime,
			MaxIdleConnTime:  node.MaxIdleTime,
			QueryTimeout:     node.QueryTimeout,
			ExecTimeout:      node.ExecTimeout,
		}},
	})
}

// ConfigureRedis installs the typed Redis configuration into gredis.
func ConfigureRedis(node config.RedisNode) {
	gredis.SetConfig(&gredis.Config{
		Address: node.Address,
		Db:      node.DB,
		Pass:    node.Password,
	})
}

// Ping checks the PostgreSQL master node.
func Ping(ctx context.Context) error {
	return g.DB().PingMaster()
}

// PingRedis checks the Redis connection used by GoFrame components.
func PingRedis(ctx context.Context) error {
	_, err := g.Redis().Do(ctx, "PING")
	return err
}

// Close releases all database connections.
func Close(ctx context.Context) error {
	return g.DB().Close(ctx)
}
