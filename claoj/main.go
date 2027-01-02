package main

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/announce"
	"github.com/CLAOJ/claoj/api"
	v2 "github.com/CLAOJ/claoj/api/v2"
	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/bridge"
	"github.com/CLAOJ/claoj/burst"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/events"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/lesson"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notice"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/service/group"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/CLAOJ/claoj/suggestion"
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
		if err := models.WidenTestPoints(context.Background(), db.DB); err != nil {
			log.Fatalf("db: decimal points for tests: %v", err)
		}
		if err := achievement.Seed(db.DB); err != nil {
			log.Fatalf("db: seed achievements: %v", err)
		}
		if err := restriction.SeedPermission(db.DB); err != nil {
			log.Fatalf("db: seed restriction permission: %v", err)
		}
		if err := lesson.SeedPermissions(db.DB); err != nil {
			log.Fatalf("db: seed lesson permissions: %v", err)
		}
		if err := lesson.SeedCourses(db.DB); err != nil {
			log.Fatalf("db: seed courses: %v", err)
		}
		if err := exam.Seed(db.DB); err != nil {
			log.Fatalf("db: seed exam library: %v", err)
		}
		if err := auth.SeedSuggestionPermission(db.DB); err != nil {
			log.Fatalf("db: seed suggestion permission: %v", err)
		}
		// After the seeds, which create permissions of their own.
		if err := group.NotePermissions(db.DB); err != nil {
			log.Fatalf("db: note new permissions: %v", err)
		}
		if n, err := restriction.MigrateLegacy(db.DB, time.Now()); err != nil {
			log.Fatalf("db: migrate legacy bans: %v", err)
		} else if n > 0 {
			log.Printf("db: migrated %d legacy ban/mute rows to restrictions", n)
		}
		if n, err := organization.AdminsAreMembers(db.DB); err != nil {
			log.Fatalf("db: administrators as members: %v", err)
		} else if n > 0 {
			log.Printf("db: made %d organization administrators members", n)
		}
		// One-off, guarded by a misc key: drop badges earned from submissions
		// that were archived before the rules learned to ignore them.
		go func() {
			if err := achievement.RecomputeAllOnce(db.DB); err != nil {
				log.Printf("achievement: one-time recompute: %v", err)
			}
			// One-off, guarded by a misc key: grant bug_hunter to reporters
			// whose tickets were already confirmed before the badge existed.
			if err := achievement.BackfillBugHunterOnce(db.DB); err != nil {
				log.Printf("achievement: one-time bug_hunter backfill: %v", err)
			}
		}()
	}
	cache.Connect() // exits if Redis is unreachable

	// Session, one-time-token and audit-log state live in Redis so every
	// replica shares them and the MySQL schema stays Django-owned.
	authHandlers.RefreshStore = oidcprovider.EndingStore(tokenstore.NewRedisStore(cache.Client), db.DB)
	authHandlers.OneTimeTokens = tokenstore.NewRedisOneTime(cache.Client)
	// A permanent full (the ban) must end every live session; the restriction
	// package cannot import the session store, so main hands it the hook.
	restriction.OnPermanentFull = func(authUserID uint) {
		if authHandlers.RefreshStore == nil {
			return
		}
		if err := authHandlers.RefreshStore.RevokeAllForUser(authUserID); err != nil {
			log.Printf("restriction: revoke sessions of user %d: %v", authUserID, err)
		}
	}
	if err := oidcprovider.Init(db.DB, cache.Client); err != nil {
		log.Printf("warning: sign in with CLAOJ disabled: %v", err)
	}
	// NewRedisStore falls back to the in-memory store (with a warning) when
	// cache.Client is nil, so a missing Redis client cannot panic on write.
	auditlog.Default = auditlog.NewRedisStore(cache.Client)

	// Background jobs. Submissions go to asynq queue "judge", consumed only
	// by claoj-judge agents, which POST results to /internal/judge/event.
	jobs.InitClient()
	// The burst package cannot import jobs, so main hands it the enqueue hook.
	burst.Enqueue = jobs.EnqueueBurstScore
	go jobs.StartWorker()
	go jobs.RunJudgeStatusLoop(context.Background(), 30*time.Second)
	// Submissions whose judge task got lost (Redis down or restored) go back in the queue.
	go jobs.RunLostSubmissionLoop(context.Background(), time.Minute)
	// Results of mock exams in exam mode and of contests with delayed results, held back until the end.
	go bridge.RunExamReleaseLoop(context.Background(), 5*time.Second)
	// Daily streaks: hourly replay of the rows that can change without a solve,
	// the first-run backfill, and the 20:00 local reminder.
	go jobs.RunStreakSweepLoop(context.Background(), time.Hour)
	// Contribution points: corrects what the requests themselves do not recalculate.
	go jobs.RunContributionLoop(context.Background(), 12*time.Hour)
	// Start reminders for registered users, within a minute of the start.
	go jobs.RunContestStartLoop(context.Background(), time.Minute)
	// Notices to the administrators, and files of old suggestions.
	go notice.RunLoop(context.Background(), db.DB, 15*time.Second)
	// What people are told of contests, posts, updates of the site and invitations.
	go announce.RunLoop(context.Background(), db.DB, time.Minute)
	// Dissolved organizations, 30 days later.
	go organization.RunEraseLoop(context.Background(), db.DB, time.Hour)
	go suggestion.RunCleanLoop(context.Background(), db.DB, time.Hour)
	// Timed restrictions end on their own, within a minute of their end time.
	go jobs.RunRestrictionExpiryLoop(context.Background(), time.Minute)

	events.InitHub()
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
