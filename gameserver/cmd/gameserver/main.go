package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/keller-cc/ihope/gameserver/internal/config"
	"github.com/keller-cc/ihope/gameserver/internal/db"
	"github.com/keller-cc/ihope/gameserver/internal/houzhang"
	"github.com/keller-cc/ihope/gameserver/internal/httpserver"
	"github.com/keller-cc/ihope/gameserver/internal/identity"
	"github.com/keller-cc/ihope/gameserver/internal/manila"
	"github.com/keller-cc/ihope/gameserver/internal/scores"
	"github.com/keller-cc/ihope/gameserver/internal/users"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	if err := db.EnsureDatabase(ctx, cfg.DatabaseURL); err != nil {
		log.Printf("ensure games database: %v", err)
	}
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	idp := identity.New(cfg.UserServiceURL, cfg.SSOSecret)
	userSvc := users.New(pool)

	scoreSvc := scores.NewService(pool, userSvc)
	manilaStore := manila.NewStore(pool, userSvc)
	manilaMgr := manila.NewManager(manilaStore)
	hzStore := houzhang.NewStore(pool, userSvc)
	hzMgr := houzhang.NewManager(hzStore)

	ttl := time.Duration(cfg.JWTTTLMin) * time.Minute
	srv := httpserver.New(cfg.JWTSecret, ttl, cfg.AdminToken, cfg.CORSOrigin, cfg.WebDist, cfg.UploadDir, idp, userSvc, scoreSvc, manilaStore, manilaMgr, hzStore, hzMgr)
	srv.ConfigureTurnstile(cfg.TurnstileSiteKey, cfg.TurnstileSecretKey)
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("gameserver listening on %s", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
