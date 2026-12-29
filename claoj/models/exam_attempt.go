package models

import "time"

const (
	ExamModePractice = "practice" // each result shows as soon as it is judged
	ExamModeExam     = "exam"     // results are held back until the attempt ends
)

// ExamAttempt is one timed sitting of an exam, or of one day of it. Its results
// are not stored: exam.Results works them out from the submissions made in it.
type ExamAttempt struct {
	ID         uint      `gorm:"primaryKey;column:id"`
	UserID     uint      `gorm:"column:user_id;not null;index:idx_exam_attempt_user,priority:1"` // holds judge_profile.id
	ExamID     uint      `gorm:"column:exam_id;not null;index"`                                  // the exam may be deleted later
	ExamName   string    `gorm:"column:exam_name;size:150;not null"`
	Day        int       `gorm:"column:day;not null;default:0"` // 0 when the exam has no days
	Mode       string    `gorm:"column:mode;size:8;not null"`
	Minutes    int       `gorm:"column:minutes;not null"`
	OwnMinutes bool      `gorm:"column:own_minutes;not null;default:0"` // chosen by the student
	StartedAt  time.Time `gorm:"column:started_at;precision:6;not null"`
	// EndsAt is moved to the present when the student finishes early.
	EndsAt time.Time `gorm:"column:ends_at;precision:6;not null;index:idx_exam_attempt_user,priority:2;index"`
	// ReleasingAt is when an API replica began to release the held results.
	ReleasingAt *time.Time `gorm:"column:releasing_at;precision:6"`

	Problems []ExamAttemptProblem `gorm:"-"` // in order; loaded by the exam package
}

func (ExamAttempt) TableName() string { return "exam_attempt" }

// ExamAttemptProblem is a problem as it was in the exam when the attempt began.
type ExamAttemptProblem struct {
	AttemptID uint    `gorm:"primaryKey;autoIncrement:false;column:attempt_id"`
	ProblemID uint    `gorm:"primaryKey;autoIncrement:false;column:problem_id;index"`
	Position  int     `gorm:"column:position;not null"`
	MaxScore  float64 `gorm:"column:max_score;not null"`
}

func (ExamAttemptProblem) TableName() string { return "exam_attempt_problem" }

// ExamHeldSubmission marks a submission whose result waits: for the end of an
// attempt in exam mode, or of a contest that shows results only at the end.
// While the row exists the bridge writes no result to judge_submission, so none
// can leak. A row with both ids waits for both.
type ExamHeldSubmission struct {
	SubmissionID    uint `gorm:"primaryKey;autoIncrement:false;column:submission_id"`
	AttemptID       uint `gorm:"column:attempt_id;not null;index"`                 // 0 when only a contest holds it
	ParticipationID uint `gorm:"column:participation_id;not null;default:0;index"` // judge_contestparticipation.id; 0 for exams
	Judged          bool `gorm:"column:judged;not null;default:0"`                 // the result waits for the end
	// ReleasingAt is when an API replica began to release it; only used for
	// contests, an attempt has its own.
	ReleasingAt *time.Time `gorm:"column:releasing_at;precision:6"`
}

// NotHeldSQL picks the test cases that may be shown.
const NotHeldSQL = "submission_id NOT IN (SELECT submission_id FROM exam_held_submission)"

func (ExamHeldSubmission) TableName() string { return "exam_held_submission" }
