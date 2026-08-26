package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	authapp "github.com/fireland/game/internal/app/auth"
	roomapp "github.com/fireland/game/internal/app/room"
	"github.com/fireland/game/internal/auth"
	"github.com/fireland/game/internal/config"
	"github.com/fireland/game/internal/db"
	gameroom "github.com/fireland/game/internal/room"
	"github.com/sirupsen/logrus"
	"github.com/topfreegames/pitaya/v2"
	"github.com/topfreegames/pitaya/v2/acceptor"
	"github.com/topfreegames/pitaya/v2/component"
	pitayaconfig "github.com/topfreegames/pitaya/v2/config"
	"github.com/topfreegames/pitaya/v2/groups"
)

func main() {
	// 解析命令行参数：-c 指定配置文件路径，默认 config/config.yaml
	configPath := flag.String("c", "config/config.yaml", "configuration file")
	flag.Parse()
	// 加载配置（服务器端口、MySQL/Redis 连接信息、游戏基础分、日志级别等）
	cfg, err := config.Load(*configPath)
	if err != nil {
		logrus.WithError(err).Fatal("load config")
	}
	// 按配置设置日志级别（无法解析时回退到 InfoLevel）
	logrus.SetLevel(parseLogLevel(cfg.Server.LogLevel))

	ctx := context.Background()
	// 打开 MySQL 连接池；失败时降级：仅记录警告，后续改用内存存储
	mysqlDB, err := db.OpenMySQL(ctx, cfg.MySQL.DSN, cfg.MySQL.MaxOpenConns, cfg.MySQL.MaxIdleConns)
	if err != nil {
		logrus.WithError(err).Warn("mysql unavailable; using in-memory users")
	}
	if mysqlDB != nil {
		defer mysqlDB.Close()
	}
	// 打开 Redis 客户端；失败时降级：会话改为存内存
	redisClient, err := db.OpenRedis(ctx, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		logrus.WithError(err).Warn("redis unavailable; sessions will be in-memory")
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	// 构建 Pitaya 应用（游戏服务器框架）
	pitayaCfg := pitayaconfig.NewDefaultPitayaConfig()
	// 关闭消息压缩：浏览器协议载荷保持未压缩，前端仍能接收压缩包，
	// 但纯 JSON 可避免浏览器端 zlib 处理差异
	pitayaCfg.Handler.Messages.Compression = false
	// 创建独立模式（Standalone）的 Pitaya builder，并注册 WebSocket acceptor 监听配置端口
	builder := pitaya.NewDefaultBuilder(true, "fireland", pitaya.Standalone, map[string]string{}, *pitayaCfg)
	builder.AddAcceptor(acceptor.NewWSAcceptor(fmt.Sprintf(":%d", cfg.Server.Port)))
	// 使用内存版群组服务（管理房间/群组广播）
	builder.Groups = groups.NewMemoryGroupService(builder.Config.Groups.Memory)
	app := builder.Build()
	defer app.Shutdown()

	// 选择用户存储：MySQL 可用则用 SQL 存储，否则用内存存储
	var users auth.UserStore = auth.NewMemoryUserStore()
	if mysqlDB != nil {
		users = &auth.SQLUserStore{DB: mysqlDB}
	}
	// 选择会话存储：Redis 可用则用 Redis 存储（跨实例共享），否则用内存存储
	var sessions auth.SessionStore = auth.NewMemorySessionStore()
	if redisClient != nil {
		sessions = &auth.RedisSessionStore{Client: redisClient}
	}
	// 注册 auth 组件（登录/鉴权），组件名统一转小写
	app.Register(authapp.New(app, auth.NewService(users, sessions)), component.WithName("auth"), component.WithNameFunc(strings.ToLower))
	// 结算落库：MySQL 可用时把游戏结算写入 SQL，否则丢弃（无持久化）
	var settlementSink gameroom.SettlementSink
	if mysqlDB != nil {
		settlementSink = &gameroom.SQLSettlementSink{DB: mysqlDB}
	}
	// 注册 room 组件（游戏房间/对局），使用配置的基础分和结算落库
	app.Register(roomapp.New(app, gameroom.NewManager(cfg.Game.BaseScore, settlementSink)), component.WithName("room"), component.WithNameFunc(lowerFirst))
	logrus.WithField("port", cfg.Server.Port).Info("starting fireland server")
	// 启动服务器（阻塞运行，直到 Shutdown）
	app.Start()
}

func parseLogLevel(value string) logrus.Level {
	level, err := logrus.ParseLevel(strings.ToLower(value))
	if err != nil {
		return logrus.InfoLevel
	}
	return level
}

func lowerFirst(value string) string {
	if value == "" {
		return value
	}
	return strings.ToLower(value[:1]) + value[1:]
}
