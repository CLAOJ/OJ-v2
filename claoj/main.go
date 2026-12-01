package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/api"
	v2 "github.com/CLAOJ/claoj/api/v2"
	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/bridge"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/events"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()
	gin.SetMode(config.C.Server.Mode)

	db.Connect()
	if db.DB != nil {
		if err := models.MigrateV2Owned(db.DB); err != nil {
			log.Fatalf("db: migrate v2 tables: %v", err)
		}
		if err := achievement.Seed(db.DB); err != nil {
			log.Fatalf("db: seed achievements: %v", err)
		}
	}
	cache.Connect() // exits if Redis is unreachable

	// Session, one-time-token and audit-log state live in Redis so every
	// replica shares them and the MySQL schema stays Django-owned.
	authHandlers.RefreshStore = tokenstore.NewRedisStore(cache.Client)
	authHandlers.OneTimeTokens = tokenstore.NewRedisOneTime(cache.Client)
	// NewRedisStore falls back to the in-memory store (with a warning) when
	// cache.Client is nil, so a missing Redis client cannot panic on write.
	auditlog.Default = auditlog.NewRedisStore(cache.Client)

	// Background jobs. Submissions go to asynq queue "judge", consumed only
	// by claoj-judge agents, which POST results to /internal/judge/event.
	jobs.InitClient()
	go jobs.StartWorker()
	if config.C.Judge.Name != "" {
		// Comma-separated: one judge_judge row per v2 agent.
		names := strings.Split(config.C.Judge.Name, ",")
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
		}
		go jobs.RunJudgeStatusLoop(context.Background(), names, 30*time.Second)
	} else {
		log.Printf("warning: JUDGE_NAME unset; judge online status is not synced")
	}
	// Daily streaks: hourly replay of the rows that can change without a solve,
	// the first-run backfill, and the 20:00 local reminder.
	go jobs.RunStreakSweepLoop(context.Background(), time.Hour)
	// Start reminders for registered users, within a minute of the start.
	go jobs.RunContestStartLoop(context.Background(), time.Minute)

	events.InitHub()
	go bridge.WatchSubmissions(2 * time.Second) // v1-graded submissions, while v1 shares the DB
	if err := v2.InitWebAuthn(); err != nil {
		log.Printf("warning: passkeys disabled: %v", err)
	}
	v2.SetBridgeServer(jobs.JudgeAborter{})

	r := api.NewRouter()
	addr := ":" + config.C.Server.Port
	log.Printf("claoj-go HTTP API starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
