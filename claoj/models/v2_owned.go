package models

import "gorm.io/gorm"

// V2OwnedModels lists the tables v2 creates and alters itself. Django-era
// tables are never in this list - except notification_preference, which v2
// owns (the spec's call) so its new columns live here rather than in scripts/.
var V2OwnedModels = append(append([]any{
	&RatingDecay{}, &UserStreak{}, &StreakFreezeGrant{}, &NotificationPreference{},
	&Achievement{}, &UserAchievement{}, &FeaturedAchievement{},
	&ContestRegistration{}, &JudgeRole{}, &ContestJudge{},
	&UserRestriction{}, &UserRestrictionBaseline{},
	&BurstFlag{},
	&OAuthClient{}, &OAuthGrant{}, &OAuthToken{}, &OAuthKey{},
	&LessonCourse{}, &LessonStage{}, &Lesson{}, &LessonProblem{}, &LessonCourseEnrollment{},
	&LessonRequirement{}, &LessonTrack{}, &LessonTrackItem{}, &LessonRating{},
	&UserImage{}, &UserPreference{},
	&ExamCategory{}, &Exam{}, &ExamProblem{}, &ExamSlug{}, &ExamSuggestionDismissal{},
	&ExamAttempt{}, &ExamAttemptProblem{}, &ExamHeldSubmission{},
	&ContestMode{}, &ContestParticipationState{},
	&Suggestion{}, &SuggestionFile{}, &SuggestionEvent{}, &SuggestionDraft{}, &AdminNotice{},
	&OrganizationRight{}, &NavigationLabel{}, &PermissionGroupSetting{},
	&KnownPermission{}, &PermissionMark{},
	&ProblemSolution{}, &ProblemSolutionRun{}, &ProblemSolutionRunCase{},
}, OrganizationTables...), NotificationTables...)

// MigrateV2Owned creates or updates the v2-owned tables.
func MigrateV2Owned(db *gorm.DB) error {
	return db.AutoMigrate(V2OwnedModels...)
}
