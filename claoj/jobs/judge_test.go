package jobs

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupJudgeDB points db.DB at an in-memory sqlite with one C++17 submission (id 7) on problem "aplusb".
func setupJudgeDB(t *testing.T) {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.Language{}, &models.Problem{}, &models.Submission{},
		&models.SubmissionSource{}, &models.LanguageLimit{}, &models.Judge{},
		&models.Contest{}, &models.ContestParticipation{}, &models.ContestSubmission{},
		&models.ContestJudge{}, &models.JudgeRole{},
		&models.ContestProblem{}, &models.ProblemTestCase{}, &models.SubmissionTestCase{},
	))
	db.DB = database
	require.NoError(t, db.DB.Create(&models.Judge{Name: "shared", AuthKey: "judge-key", Created: time.Now()}).Error)
	require.NoError(t, db.DB.Create(&models.Language{ID: 1, Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp", Pygments: "cpp", Extension: "cpp"}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{ID: 1, Code: "aplusb", Name: "A+B", GroupID: 1, TimeLimit: 1, MemoryLimit: 65536, Points: 100}).Error)
	require.NoError(t, db.DB.Create(&models.Submission{ID: 7, UserID: 1, ProblemID: 1, LanguageID: 1, Date: time.Now(), Status: "QU"}).Error)
	require.NoError(t, db.DB.Create(&models.SubmissionSource{SubmissionID: 7, Source: "int main(){}"}).Error)
}

// stubQueue replaces the asynq seams for one test and records calls.
type stubQueue struct {
	enqueues  [][]asynq.Option
	payloads  [][]byte
	enqErrs   []error // returned by successive enqueue calls; nil when exhausted
	state     asynq.TaskState
	infoErr   error
	delErr    error // returned by deleteTask
	deleted   []string
	cancelled []string
}

func useStubQueue(t *testing.T) *stubQueue {
	t.Helper()
	s := &stubQueue{}
	oldEnq, oldInfo, oldDel, oldCancel := enqueueFunc, getTaskInfo, deleteTask, cancelProcessing
	t.Cleanup(func() { enqueueFunc, getTaskInfo, deleteTask, cancelProcessing = oldEnq, oldInfo, oldDel, oldCancel })
	enqueueFunc = func(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
		s.enqueues = append(s.enqueues, opts)
		s.payloads = append(s.payloads, task.Payload())
		var err error
		if len(s.enqErrs) > 0 {
			err, s.enqErrs = s.enqErrs[0], s.enqErrs[1:]
		}
		return &asynq.TaskInfo{ID: "sub-7"}, err
	}
	getTaskInfo = func(queue, id string) (*asynq.TaskInfo, error) {
		if s.infoErr != nil {
			return nil, s.infoErr
		}
		return &asynq.TaskInfo{ID: id, Queue: queue, State: s.state}, nil
	}
	deleteTask = func(queue, id string) error { s.deleted = append(s.deleted, queue+"/"+id); return s.delErr }
	cancelProcessing = func(id string) error { s.cancelled = append(s.cancelled, id); return nil }
	return s
}

func optValue(opts []asynq.Option, typ asynq.OptionType) interface{} {
	for _, o := range opts {
		if o.Type() == typ {
			return o.Value()
		}
	}
	return nil
}

func TestBuildSubmissionRequest_UsesLanguageLimitOverride(t *testing.T) {
	setupJudgeDB(t)
	require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: 1, LanguageID: 1, TimeLimit: 2.5, MemoryLimit: 131072}).Error)

	pkt, err := BuildSubmissionRequest(7)
	require.NoError(t, err)
	assert.Equal(t, "submission-request", pkt["name"])
	assert.Equal(t, uint(7), pkt["submission-id"])
	assert.Equal(t, "aplusb", pkt["problem-id"])
	assert.Equal(t, "CPP17", pkt["language"])
	assert.Equal(t, "int main(){}", pkt["source"])
	assert.Equal(t, 2.5, pkt["time-limit"])
	assert.Equal(t, uint(131072), pkt["memory-limit"])
}

func TestBuildSubmissionRequest_MissingSubmission(t *testing.T) {
	setupJudgeDB(t)
	_, err := BuildSubmissionRequest(999)
	assert.Error(t, err)
}

// The file-only source is a site-relative path; the packet joins it to
// SITE_URL. A trailing slash in SITE_URL used to produce "//api/...", which
// the public nginx prefix rule for /api/ does not match.
func TestBuildSubmissionRequest_FileOnlyJoinsSiteURL(t *testing.T) {
	oldSite := config.C.App.SiteFullURL
	t.Cleanup(func() { config.C.App.SiteFullURL = oldSite })

	for _, site := range []string{"https://oj.example", "https://oj.example/"} {
		t.Run(site, func(t *testing.T) {
			database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
			require.NoError(t, err)
			require.NoError(t, database.AutoMigrate(
				&models.Language{}, &models.Problem{}, &models.Submission{},
				&models.SubmissionSource{}, &models.LanguageLimit{},
			))
			oldDB := db.DB
			t.Cleanup(func() { db.DB = oldDB })
			db.DB = database

			require.NoError(t, db.DB.Create(&models.Language{ID: 1, Key: "ZIP", Name: "ZIP", Extension: "zip", FileOnly: true, FileSizeLimit: 8}).Error)
			require.NoError(t, db.DB.Create(&models.Problem{ID: 1, Code: "fileprob", Name: "File", GroupID: 1, TimeLimit: 1, MemoryLimit: 65536}).Error)
			require.NoError(t, db.DB.Create(&models.Submission{ID: 7, UserID: 1, ProblemID: 1, LanguageID: 1, Date: time.Now(), Status: "QU"}).Error)
			const src = "/api/submission-file/0123456789abcdef.zip"
			require.NoError(t, db.DB.Create(&models.SubmissionSource{SubmissionID: 7, Source: src}).Error)

			config.C.App.SiteFullURL = site
			pkt, err := BuildSubmissionRequest(7)
			require.NoError(t, err)
			assert.Equal(t, "https://oj.example"+src, pkt["source"])
		})
	}
}

func TestEnqueueJudgeSubmission_QueueTaskIDAndPayload(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)

	require.NoError(t, EnqueueJudgeSubmission(7))
	require.Len(t, s.enqueues, 1)
	assert.Equal(t, "judge", optValue(s.enqueues[0], asynq.QueueOpt))
	assert.Equal(t, "sub-7", optValue(s.enqueues[0], asynq.TaskIDOpt))
	assert.Equal(t, 5, optValue(s.enqueues[0], asynq.MaxRetryOpt))
	assert.Equal(t, 30*time.Minute, optValue(s.enqueues[0], asynq.TimeoutOpt))

	// The payload is a signed envelope: judges grade only what the backend
	// signed with the shared judge key (audit finding grade.go:task-payload-selects-submission-id).
	var env struct {
		Packet json.RawMessage `json:"packet"`
		Sigs   []string        `json:"sigs"`
	}
	require.NoError(t, json.Unmarshal(s.payloads[0], &env))
	m := hmac.New(sha256.New, []byte("judge-key"))
	m.Write(env.Packet)
	assert.Equal(t, []string{hex.EncodeToString(m.Sum(nil))}, env.Sigs)
	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(env.Packet, &payload))
	assert.Equal(t, "aplusb", payload["problem-id"])
}

func TestEnqueueJudgeSubmission_ConflictWhilePendingIsNoop(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)
	s.enqErrs = []error{asynq.ErrTaskIDConflict}
	s.state = asynq.TaskStatePending

	require.NoError(t, EnqueueJudgeSubmission(7))
	assert.Len(t, s.enqueues, 1)
	assert.Empty(t, s.deleted)
}

func TestEnqueueJudgeSubmission_ConflictWhileActiveIsNoop(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)
	s.enqErrs = []error{asynq.ErrTaskIDConflict}
	s.state = asynq.TaskStateActive

	require.NoError(t, EnqueueJudgeSubmission(7))
	assert.Len(t, s.enqueues, 1)
	assert.Empty(t, s.deleted)
}

func TestEnqueueJudgeSubmission_ConflictWithArchivedRequeues(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)
	s.enqErrs = []error{asynq.ErrTaskIDConflict}
	s.state = asynq.TaskStateArchived

	require.NoError(t, EnqueueJudgeSubmission(7))
	assert.Equal(t, []string{"judge/sub-7"}, s.deleted)
	assert.Len(t, s.enqueues, 2)
}

func TestEnqueueJudgeSubmission_ConflictButTaskGoneRequeues(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)
	s.enqErrs = []error{asynq.ErrTaskIDConflict}
	s.infoErr = asynq.ErrTaskNotFound

	require.NoError(t, EnqueueJudgeSubmission(7))
	assert.Empty(t, s.deleted)
	assert.Len(t, s.enqueues, 2)
}

func TestEnqueueJudgeSubmission_LookupFailureIsPropagated(t *testing.T) {
	setupJudgeDB(t)
	s := useStubQueue(t)
	s.enqErrs = []error{asynq.ErrTaskIDConflict}
	s.infoErr = errors.New("redis down")

	err := EnqueueJudgeSubmission(7)
	require.Error(t, err)
	assert.ErrorIs(t, err, s.infoErr)
	assert.Len(t, s.enqueues, 1) // no second enqueue after the failed lookup
	assert.Empty(t, s.deleted)
}

func TestAbortJudgeSubmission(t *testing.T) {
	t.Run("pending is deleted", func(t *testing.T) {
		s := useStubQueue(t)
		s.state = asynq.TaskStatePending
		require.NoError(t, AbortJudgeSubmission(7))
		assert.Equal(t, []string{"judge/sub-7"}, s.deleted)
		assert.Empty(t, s.cancelled)
	})
	t.Run("active is cancelled", func(t *testing.T) {
		s := useStubQueue(t)
		s.state = asynq.TaskStateActive
		require.NoError(t, AbortJudgeSubmission(7))
		assert.Equal(t, []string{"sub-7"}, s.cancelled)
		assert.Empty(t, s.deleted)
	})
	t.Run("unknown task is a no-op", func(t *testing.T) {
		s := useStubQueue(t)
		s.infoErr = asynq.ErrTaskNotFound
		require.NoError(t, AbortJudgeSubmission(7))
		assert.Empty(t, s.deleted)
		assert.Empty(t, s.cancelled)
	})
	t.Run("missing queue is a no-op", func(t *testing.T) {
		s := useStubQueue(t)
		s.infoErr = asynq.ErrQueueNotFound
		require.NoError(t, AbortJudgeSubmission(7))
		assert.Empty(t, s.deleted)
		assert.Empty(t, s.cancelled)
	})
	t.Run("pending that turned active is cancelled", func(t *testing.T) {
		s := useStubQueue(t)
		s.state = asynq.TaskStatePending
		s.delErr = errors.New("task is in active state") // a judge picked it up after the lookup
		require.NoError(t, AbortJudgeSubmission(7))
		assert.Equal(t, []string{"judge/sub-7"}, s.deleted)
		assert.Equal(t, []string{"sub-7"}, s.cancelled)
	})
}

// The task carries one signature per enabled judge row, so whichever agent
// dequeues it can verify it; disabled and blocked judges are left out.
func TestSignJudgeTask_OneSigPerJudgeRow(t *testing.T) {
	setupJudgeDB(t)
	require.NoError(t, db.DB.Create(&models.Judge{Name: "second", AuthKey: "key-2", Created: time.Now()}).Error)
	require.NoError(t, db.DB.Create(&models.Judge{Name: "off", AuthKey: "key-off", Created: time.Now(), IsDisabled: true}).Error)
	require.NoError(t, db.DB.Create(&models.Judge{Name: "banned", AuthKey: "key-ban", Created: time.Now(), IsBlocked: true}).Error)

	out, err := signJudgeTask([]byte(`{"name":"submission-request"}`))
	require.NoError(t, err)
	var env struct {
		Packet json.RawMessage `json:"packet"`
		Sigs   []string        `json:"sigs"`
	}
	require.NoError(t, json.Unmarshal(out, &env))
	var want []string
	for _, k := range []string{"judge-key", "key-2"} {
		m := hmac.New(sha256.New, []byte(k))
		m.Write(env.Packet)
		want = append(want, hex.EncodeToString(m.Sum(nil)))
	}
	assert.ElementsMatch(t, want, env.Sigs)

	// With an enroll key there is one more, for judges that register later.
	config.C.App.JudgeEnrollKey = strings.Repeat("k", 32)
	t.Cleanup(func() { config.C.App.JudgeEnrollKey = "" })
	out, err = signJudgeTask([]byte(`{"name":"submission-request"}`))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(out, &env))
	m := hmac.New(sha256.New, []byte(config.C.App.JudgeEnrollKey))
	m.Write(env.Packet)
	assert.ElementsMatch(t, append(want, hex.EncodeToString(m.Sum(nil))), env.Sigs)
}
