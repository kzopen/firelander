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
	configPath := flag.String("c", "config/config.yaml", "configuration file")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		logrus.WithError(err).Fatal("load config")
	}
	logrus.SetLevel(parseLogLevel(cfg.Server.LogLevel))

	ctx := context.Background()
	mysqlDB, err := db.OpenMySQL(ctx, cfg.MySQL.DSN, cfg.MySQL.MaxOpenConns, cfg.MySQL.MaxIdleConns)
	if err != nil {
		logrus.WithError(err).Warn("mysql unavailable; using in-memory users")
	}
	if mysqlDB != nil {
		defer mysqlDB.Close()
	}
	redisClient, err := db.OpenRedis(ctx, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		logrus.WithError(err).Warn("redis unavailable; sessions will be in-memory")
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	pitayaCfg := pitayaconfig.NewDefaultPitayaConfig()
	// Keep the browser protocol payload uncompressed. The frontend still accepts
	// compressed packets, but plain JSON avoids browser-specific zlib handling.
	pitayaCfg.Handler.Messages.Compression = false
	builder := pitaya.NewDefaultBuilder(true, "fireland", pitaya.Standalone, map[string]string{}, *pitayaCfg)
	builder.AddAcceptor(acceptor.NewWSAcceptor(fmt.Sprintf(":%d", cfg.Server.Port)))
	builder.Groups = groups.NewMemoryGroupService(builder.Config.Groups.Memory)
	app := builder.Build()
	defer app.Shutdown()

	var users auth.UserStore = auth.NewMemoryUserStore()
	if mysqlDB != nil {
		users = &auth.SQLUserStore{DB: mysqlDB}
	}
	var sessions auth.SessionStore = auth.NewMemorySessionStore()
	if redisClient != nil {
		sessions = &auth.RedisSessionStore{Client: redisClient}
	}
	app.Register(authapp.New(app, auth.NewService(users, sessions)), component.WithName("auth"), component.WithNameFunc(strings.ToLower))
	var settlementSink gameroom.SettlementSink
	if mysqlDB != nil {
		settlementSink = &gameroom.SQLSettlementSink{DB: mysqlDB}
	}
	app.Register(roomapp.New(app, gameroom.NewManager(cfg.Game.BaseScore, settlementSink)), component.WithName("room"), component.WithNameFunc(lowerFirst))
	logrus.WithField("port", cfg.Server.Port).Info("starting fireland server")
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
