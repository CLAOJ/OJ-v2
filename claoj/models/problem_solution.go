package models

import "time"

// What a solution is expected to do on the tests.
const (
	ExpectAccepted = "AC"
	ExpectWrong    = "WA"  // at least one wrong result other than too slow
	ExpectSlow     = "TLE" // at least one test over the time limit
)

// ProblemSolution is a code that the setters keep with a problem to prove its tests:
// the sample code, or a check code that should do as Expected says. Only they see it.
type ProblemSolution struct {
	ID         uint   `gorm:"primaryKey;column:id"`
	ProblemID  uint   `gorm:"column:problem_id;not null;index"`
	IsMain     bool   `gorm:"column:is_main;not null;default:0"` // the sample code; at most one per problem
	Name       string `gorm:"column:name;size:60;not null;default:''"`
	LanguageID uint   `gorm:"column:language_id;not null"`
	Source     string `gorm:"column:source;type:longtext;not null"`
	Expected   string `gorm:"column:expected;size:3;not null"`
	// Version counts the saves, so that two editors do not overwrite each other.
	Version   int       `gorm:"column:version;not null;default:1"`
	SavedByID uint      `gorm:"column:saved_by_id;not null"` // holds judge_profile.id
	UpdatedAt time.Time `gorm:"column:updated_at;precision:6;not null"`
}

func (ProblemSolution) TableName() string { return "problem_solution" }

// ProblemSolutionRun is the last judging of a solution. It is no submission: nothing
// that counts, lists or compares submissions ever sees it.
type ProblemSolutionRun struct {
	ID         uint   `gorm:"primaryKey;column:id"`
	SolutionID uint   `gorm:"column:solution_id;not null;index"`
	Status     string `gorm:"column:status;size:2;not null;index"` // QU, P, G, then D, CE, IE or AB
	// Fingerprint is what it was queued with (service/solution); "" once the code changed.
	Fingerprint string     `gorm:"column:fingerprint;size:64;not null;default:''"`
	Error       string     `gorm:"column:error;type:longtext;not null"`
	CreatedAt   time.Time  `gorm:"column:created_at;precision:6;not null"`
	FinishedAt  *time.Time `gorm:"column:finished_at;precision:6"`
}

func (ProblemSolutionRun) TableName() string { return "problem_solution_run" }

// ProblemSolutionRunCase is one test of a run.
type ProblemSolutionRunCase struct {
	RunID    uint    `gorm:"primaryKey;autoIncrement:false;column:run_id"`
	Case     int     `gorm:"primaryKey;autoIncrement:false;column:case"`
	Batch    *int    `gorm:"column:batch"`
	Status   string  `gorm:"column:status;size:3;not null"`
	Time     float64 `gorm:"column:time;not null"`
	Memory   float64 `gorm:"column:memory;not null"` // KB
	Feedback string  `gorm:"column:feedback;size:50;not null;default:''"`
}

func (ProblemSolutionRunCase) TableName() string { return "problem_solution_run_case" }

// ResultOrder ranks the results of tests; the worst is the result of the whole.
var ResultOrder = map[string]int{"AC": 0, "SC": 1, "WA": 2, "MLE": 3, "TLE": 4, "IR": 5, "RTE": 6, "OLE": 7}
