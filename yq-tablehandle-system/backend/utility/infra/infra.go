// Package infra wires the process together: it selects the configuration
// adapter (file or Nacos), loads typed config, and configures the global
// database, Redis and logger components.
package infra

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/gogf/gf/contrib/config/nacos/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"

	// Register the GoFrame Redis adapter used by g.Redis().
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/database"
)

// Init loads configuration and configures all global components. The returned
// manager always holds the latest snapshot and is safe for concurrent use.
func Init(ctx context.Context) (*config.Manager, error) {
	if err := useConfigFile(); err != nil {
		return nil, err
	}

	manager := config.NewManager(nil)
	if err := manager.Reload(ctx); err != nil {
		return nil, gerror.Wrap(err, "load local configuration failed")
	}

	if manager.Current().Nacos.Enabled {
		if err := useNacos(ctx, manager); err != nil {
			return nil, gerror.Wrap(err, "initialize nacos configuration failed")
		}
		// The Nacos adapter replaces the file adapter, so reload from remote.
		if err := manager.Reload(ctx); err != nil {
			return nil, gerror.Wrap(err, "load configuration from nacos failed")
		}
	}

	cfg := manager.Current()
	if err := g.Log().SetConfigWithMap(map[string]any{"level": cfg.Logger.Level}); err != nil {
		return nil, gerror.Wrapf(err, "invalid logger.level %q", cfg.Logger.Level)
	}
	// Package-level glog.* writes through its own default logger, which is a
	// fresh New() that ignores the `logger` configuration. Point it at the
	// configured instance so `logger.level` (and future fields) still apply.
	glog.SetDefaultLogger(g.Log())
	if err := database.Configure(cfg.Database.Default); err != nil {
		return nil, gerror.Wrap(err, "configure database failed")
	}
	database.ConfigureRedis(cfg.Redis.Default)

	glog.Infof(ctx, "%s (%s) started, config adapter=%s", cfg.App.Name, cfg.App.Env, adapterName(cfg))
	return manager, nil
}

// useConfigFile allows deployments to point at a config outside the default
// manifest/config directory, e.g. CONFIG_FILE=/etc/gf-template/config.yaml.
func useConfigFile() error {
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		return nil
	}
	adapter, err := gcfg.NewAdapterFile(path)
	if err != nil {
		return gerror.Wrapf(err, "open config file %q failed", path)
	}
	g.Cfg().SetAdapter(adapter)
	return nil
}

// useNacos swaps the global config adapter for the Nacos one. The remote
// document must be a complete configuration, because the adapter replaces the
// file adapter rather than merging with it.
func useNacos(ctx context.Context, manager *config.Manager) error {
	cfg := manager.Current()
	servers := make([]constant.ServerConfig, 0, len(cfg.Nacos.Servers))
	for _, addr := range cfg.Nacos.Servers {
		host, port, err := splitHostPort(addr)
		if err != nil {
			return err
		}
		servers = append(servers, constant.ServerConfig{
			IpAddr:      host,
			Port:        uint64(port),
			Scheme:      "http",
			ContextPath: "/nacos",
		})
	}

	adapter, err := nacos.New(ctx, nacos.Config{
		ServerConfigs: servers,
		ClientConfig: constant.ClientConfig{
			NamespaceId:         cfg.Nacos.Namespace,
			Username:            cfg.Nacos.Username,
			Password:            cfg.Nacos.Password,
			TimeoutMs:           cfg.Nacos.TimeoutMs,
			LogLevel:            cfg.Nacos.LogLevel,
			CacheDir:            "data/nacos/cache",
			LogDir:              "data/nacos/log",
			NotLoadCacheAtStart: true,
		},
		ConfigParam: vo.ConfigParam{
			DataId: cfg.Nacos.DataId,
			Group:  cfg.Nacos.Group,
			Type:   "yaml",
		},
		Watch: cfg.Nacos.Watch,
		OnConfigChange: func(namespace, group, dataId, _ string) {
			reloadCtx := context.Background()
			if err := manager.Reload(reloadCtx); err != nil {
				glog.Errorf(reloadCtx, "reload configuration from nacos failed: %v", err)
				return
			}
			glog.Infof(reloadCtx, "configuration reloaded from nacos namespace=%s group=%s dataId=%s", namespace, group, dataId)
		},
	})
	if err != nil {
		return err
	}
	g.Cfg().SetAdapter(adapter)
	return nil
}

func splitHostPort(addr string) (host string, port int, err error) {
	addr = strings.TrimPrefix(strings.TrimPrefix(addr, "http://"), "https://")
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return "", 0, gerror.Wrapf(err, "invalid nacos server address %q, want host:port", addr)
	}
	port, err = strconv.Atoi(portText)
	if err != nil {
		return "", 0, gerror.Wrapf(err, "invalid nacos server port in %q", addr)
	}
	return host, port, nil
}

func adapterName(cfg *config.Config) string {
	if cfg.Nacos.Enabled {
		return "nacos(" + cfg.Nacos.DataId + ")"
	}
	return "file"
}
