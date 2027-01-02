package jobs

import (
	"log"

	"github.com/CLAOJ/claoj/config"
	"github.com/hibiken/asynq"
)

var Client *asynq.Client

// Inspector queries and manages queued tasks (judge abort / rejudge).
var Inspector *asynq.Inspector

// InitClient creates the Asynq client for enqueueing tasks.
// Must be called after config.Load().
func InitClient() {
	redisOpt := asynq.RedisClientOpt{
		Addr:     config.C.Redis.Addr,
		Password: config.C.Redis.Password,
		DB:       config.C.Redis.DB,
	}
	Client = asynq.NewClient(redisOpt)
	Inspector = asynq.NewInspector(redisOpt)
	log.Println("jobs: Asynq client initialized")
}

// StartWorker spins up the background worker that processes all Asynq queues.
func StartWorker() {
	redisOpt := asynq.RedisClientOpt{
		Addr:     config.C.Redis.Addr,
		Password: config.C.Redis.Password,
		DB:       config.C.Redis.DB,
	}

	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			// Concurrency settings could be pulled from config.
			Concurrency: 10,
			Queues: map[string]int{
				"default": 3,
				"low":     1,
			},
		},
	)

	mux := asynq.NewServeMux()

	// Register all task handlers. Judge work (queue "judge") is consumed
	// by claoj-judge agents, not here.
	mux.HandleFunc(TypeRateContest, HandleRateContestTask)
	mux.HandleFunc(TypeUserExport, HandleUserExportTask)
	mux.HandleFunc(TypeContestMoss, HandleContestMossTask)
	mux.HandleFunc(TypeBurstScore, HandleBurstScoreTask)
	mux.HandleFunc(TypeBurstReference, HandleBurstReferenceTask)
	mux.HandleFunc(TypeOldPDF, HandleOldPDFTask)

	log.Println("jobs: Starting Asynq background worker")
	if err := srv.Run(mux); err != nil {
		log.Fatalf("jobs: could not start worker server: %v", err)
	}
}
