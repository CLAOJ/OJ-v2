package models

import "time"

// FirstCourseID is the course that existed before there were several. Rows from
// that time, and requests that name no course, belong to it.
const FirstCourseID uint = 1

// PublicLessonSQL picks the lessons that readers may see: published, in a
// published course.
const PublicLessonSQL = "lesson.is_public = 1 AND lesson.stage_id IN (SELECT lesson_stage.id FROM lesson_stage " +
	"JOIN lesson_course ON lesson_course.id = lesson_stage.course_id WHERE lesson_course.is_public = 1)"

// LessonCourse is a set of stages and tracks. Neither ever moves to another course.
type LessonCourse struct {
	ID       uint   `gorm:"primaryKey;column:id"`
	Slug     string `gorm:"column:slug;size:100;not null;uniqueIndex"`
	Title    string `gorm:"column:title;size:150;not null"`
	Summary  string `gorm:"column:summary;size:300;not null;default:''"`
	Position int    `gorm:"column:position;not null;default:0"`
	IsPublic bool   `gorm:"column:is_public;not null;default:0"`
}

func (LessonCourse) TableName() string { return "lesson_course" }

// LessonStage is one step of a course.
type LessonStage struct {
	ID       uint   `gorm:"primaryKey;column:id"`
	CourseID uint   `gorm:"column:course_id;not null;default:1;index"`
	Title    string `gorm:"column:title;size:100;not null"`
	Summary  string `gorm:"column:summary;type:text;not null"`
	Position int    `gorm:"column:position;not null;default:0"`
}

func (LessonStage) TableName() string { return "lesson_stage" }

// Lesson is one article of a stage. AuthorID is a judge_profile id.
type Lesson struct {
	ID          uint       `gorm:"primaryKey;column:id"`
	StageID     uint       `gorm:"column:stage_id;not null;index"`
	Slug        string     `gorm:"column:slug;size:100;not null;uniqueIndex"`
	Title       string     `gorm:"column:title;size:150;not null"`
	Summary     string     `gorm:"column:summary;size:300;not null;default:''"`
	Content     string     `gorm:"column:content;type:longtext;not null"`
	Position    int        `gorm:"column:position;not null;default:0"`
	AuthorID    *uint      `gorm:"column:author_id"`
	IsPublic    bool       `gorm:"column:is_public;not null;default:0"`
	PublishedAt *time.Time `gorm:"column:published_at"`               // first publish; never cleared
	Version     int        `gorm:"column:version;not null;default:1"` // +1 per content save or stage move
	CreatedAt   time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;not null"`
}

func (Lesson) TableName() string { return "lesson" }

// LessonProblem attaches a practice problem to a lesson.
type LessonProblem struct {
	ID        uint `gorm:"primaryKey;column:id"`
	LessonID  uint `gorm:"column:lesson_id;not null;uniqueIndex:idx_lesson_problem"`
	ProblemID uint `gorm:"column:problem_id;not null;uniqueIndex:idx_lesson_problem;index"`
	Position  int  `gorm:"column:position;not null;default:0"`
	// No default tag: GORM would then drop an explicit false on create.
	IsRequired bool `gorm:"column:is_required;not null"`
}

func (LessonProblem) TableName() string { return "lesson_problem" }

// LessonCourseEnrollment marks a judge_profile as taking a course. Progress
// itself comes from submissions, so leaving and joining again loses nothing.
type LessonCourseEnrollment struct {
	ProfileID uint      `gorm:"primaryKey;autoIncrement:false;column:profile_id"`
	CourseID  uint      `gorm:"primaryKey;autoIncrement:false;column:course_id;index"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	TrackID   *uint     `gorm:"column:track_id;index"` // the track they follow
}

func (LessonCourseEnrollment) TableName() string { return "lesson_course_enrollment" }

// LessonRating is one reader's 1 to 5 stars for a lesson; rating again replaces it.
type LessonRating struct {
	LessonID  uint      `gorm:"primaryKey;autoIncrement:false;column:lesson_id"`
	ProfileID uint      `gorm:"primaryKey;autoIncrement:false;column:profile_id"`
	Stars     int       `gorm:"column:stars;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (LessonRating) TableName() string { return "lesson_rating" }

// LessonRequirement says a lesson builds on another one.
type LessonRequirement struct {
	LessonID   uint `gorm:"primaryKey;autoIncrement:false;column:lesson_id"`
	RequiresID uint `gorm:"primaryKey;autoIncrement:false;column:requires_id;index"`
}

func (LessonRequirement) TableName() string { return "lesson_requirement" }

// LessonTrack is a selection of lessons for one exam or one topic. Everything
// in the course up to AfterLessonID counts as known; null starts from zero.
type LessonTrack struct {
	ID            uint   `gorm:"primaryKey;column:id"`
	CourseID      uint   `gorm:"column:course_id;not null;default:1;index"`
	Slug          string `gorm:"column:slug;size:100;not null;uniqueIndex"`
	Title         string `gorm:"column:title;size:150;not null"`
	Summary       string `gorm:"column:summary;size:300;not null;default:''"`
	Note          string `gorm:"column:note;type:text;not null"`
	Kind          string `gorm:"column:kind;size:10;not null"` // exam or topic
	AfterLessonID *uint  `gorm:"column:after_lesson_id"`
	Position      int    `gorm:"column:position;not null;default:0"`
	IsPublic      bool   `gorm:"column:is_public;not null;default:0"`
	Version       int    `gorm:"column:version;not null;default:1"` // +1 per save
}

func (LessonTrack) TableName() string { return "lesson_track" }

// LessonTrackItem puts a lesson in a track from Level (1 to 3) up.
type LessonTrackItem struct {
	TrackID  uint `gorm:"primaryKey;autoIncrement:false;column:track_id"`
	LessonID uint `gorm:"primaryKey;autoIncrement:false;column:lesson_id;index"`
	Level    int  `gorm:"column:level;not null"`
}

func (LessonTrackItem) TableName() string { return "lesson_track_item" }
