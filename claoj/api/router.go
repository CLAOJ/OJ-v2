// Package api wires the Gin HTTP engine and attaches all route groups.
package api

import (
	"net/http"
	"strings"

	v2 "github.com/CLAOJ/claoj/api/v2"
	adminHandlers "github.com/CLAOJ/claoj/api/v2/admin"
	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	contestHandlers "github.com/CLAOJ/claoj/api/v2/contest"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/bridge"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/csrf"
	"github.com/CLAOJ/claoj/events"
	"github.com/CLAOJ/claoj/middleware"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// maxJSONBody bounds any non-multipart request body.
const maxJSONBody = 8 << 20

// NewRouter creates and returns the fully configured Gin engine.
func NewRouter() *gin.Engine {
	r := gin.New()

	// ClientIP drives lockout, rate limits and audit logs. Only the in-network
	// nginx may name the client, through the single X-Real-IP value it sets;
	// a forwarding header from any other peer is ignored.
	_ = r.SetTrustedProxies([]string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1/128", "fc00::/7"})
	r.RemoteIPHeaders = []string{"X-Real-IP"}

	// JSON bodies are buffered whole (and amplified) by binding, which reads
	// the body whatever the Content-Type says, so cap every non-multipart body
	// before any handler or the audit middleware reads it. Uploads are
	// multipart and keep their own per-route limits.
	r.Use(func(c *gin.Context) {
		if !strings.HasPrefix(c.ContentType(), "multipart/") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
		}
		c.Next()
	})

	// Recovery middleware - recovers from panics
	r.Use(middleware.RecoveryMiddleware())

	// Logger middleware
	r.Use(gin.Logger())

	// Error handler middleware
	r.Use(middleware.ErrorHandlerMiddleware())

	// CORS middleware - only allow configured origins
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = config.SiteOrigins()
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Authorization", "Content-Type", "X-Requested-With", "X-CSRFToken", "X-CSRF-Token"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Prometheus metrics middleware
	r.Use(middleware.Metrics())

	// Health-check endpoint
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// Prometheus metrics endpoint (public - can be restricted by network config)
	r.GET("/metrics", func(c *gin.Context) {
		promhttp.Handler().ServeHTTP(c.Writer, c.Request)
	})

	// Judge agents POST grading packets here. Deliberately outside /api/:
	// the public nginx/ingress only forwards /api/ to the backend.
	r.POST("/internal/judge/event", bridge.EventHandler)
	r.GET("/internal/judge/queues", bridge.QueuesHandler)
	r.POST("/internal/judge/register", bridge.RegisterHandler)
	r.GET("/internal/judge/problem/:code", bridge.ProblemHandler)

	apiv2 := r.Group("/api")
	{
		// Public Auth
		apiv2.POST("/auth/login", authHandlers.Login)
		apiv2.POST("/auth/logout", authHandlers.Logout)
		apiv2.POST("/auth/refresh", authHandlers.Refresh)
		apiv2.POST("/auth/register", v2.Register)
		apiv2.POST("/auth/password/reset", authHandlers.PasswordResetRequest)
		apiv2.POST("/auth/password/reset/confirm", authHandlers.PasswordResetConfirm)
		// Email verification
		apiv2.POST("/auth/verify-email", v2.VerifyEmail)
		apiv2.POST("/auth/resend-verification", v2.ResendVerification)
		// TOTP/2FA - login-completion steps only. These run pre-session (the
		// user has passed the password step but has no access token yet), so
		// they must stay public. The management routes (status/setup/confirm/
		// disable/backup-codes) require an authenticated session and live in
		// the protected group below.
		apiv2.POST("/auth/totp/verify", v2.TotpVerify)
		apiv2.POST("/auth/totp/verify-backup", v2.TotpBackupVerify)
		// WebAuthn/2FA
		apiv2.POST("/auth/webauthn/login/begin", v2.WebAuthnBeginLogin)
		apiv2.POST("/auth/webauthn/login/finish", v2.WebAuthnFinishLogin)
		// WebAuthn Credentials (Protected)
		// OAuth. The start and callback routes must parse an optional session:
		// mode=link binds the flow to the signed-in account, and the callback
		// compares the session to the state's link_uid. They sit before
		// apiv2.Use(auth.OptionalMiddleware()) below, so the middleware is
		// attached per route.
		apiv2.GET("/auth/oauth-providers", authHandlers.OAuthProviders)
		apiv2.GET("/auth/oauth/:provider", auth.OptionalMiddleware(), authHandlers.OAuthStart)
		apiv2.POST("/auth/oauth/:provider/callback", auth.OptionalMiddleware(), authHandlers.OAuthCallback)

		// "Sign in with CLAOJ" for other sites and claoj-mcp. Apps call these with
		// their own credentials, so they sit before the session middleware.
		oidcprovider.Mount(apiv2)

		// Optional Auth (for user-specific logic on public pages like problem solved status)
		// We'll apply this globally to the main apiv2 group since it doesn't block unauthenticated requests.
		apiv2.Use(auth.OptionalMiddleware())
		apiv2.Use(csrf.Plant(csrf.DefaultConfig()))

		// =======================================================
		// PROBLEM EDITOR ROUTES (v1 site views: ProblemCreate, ProblemEdit,
		// problem data/statement, ProblemClone, submission diff). v1 gates
		// these on a permission or is_editable_by, not is_staff, so problem
		// setters who are not staff can use them. Same CSRF + audit as admin.
		// =======================================================
		editor := apiv2.Group("")
		editor.Use(auth.ActiveUserRequiredMiddleware())
		// A timed full blocks the editor writes too, not only the protected group.
		editor.Use(auth.BlockTimedFull())
		editor.Use(csrf.Middleware(csrf.DefaultConfig()))
		editor.Use(middleware.Audit())
		{
			editor.GET("/admin/problems", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminProblemList)
			editor.GET("/admin/problem/:code", auth.RequireProblemDraftEdit(), v2.AdminProblemDetail)
			editor.POST("/admin/problems", auth.RequirePerm("judge.add_problem"), v2.AdminProblemCreate)
			// An import uploads a checker, which needs the right to edit the problem.
			editor.POST("/admin/problems/import-polygon/chunk", auth.RequirePerm("judge.add_problem"), auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem"), adminHandlers.AdminPolygonChunk)
			editor.POST("/admin/problems/import-polygon/preview", auth.RequirePerm("judge.add_problem"), auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem"), adminHandlers.AdminPolygonPreview)
			editor.POST("/admin/problems/import-polygon", auth.RequirePerm("judge.add_problem"), auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem"), adminHandlers.AdminPolygonImport)
			editor.PATCH("/admin/problem/:code", auth.RequireProblemDraftEdit(), v2.AdminProblemUpdate)
			editor.POST("/admin/problem/:code/clone", auth.RequirePerm("judge.clone_problem"), v2.AdminProblemClone)
			editor.GET("/admin/problem/:code/data", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemData)
			editor.POST("/admin/problem/:code/data", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataUpload)
			editor.POST("/admin/problem/:code/data/chunk", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataChunk)
			editor.DELETE("/admin/problem/:code/data/testcases", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataDeleteAllTestCases)
			editor.DELETE("/admin/problem/:code/data/testcase/:id", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataDeleteTestCase)
			editor.POST("/admin/problem/:code/pdf", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemPdfUpload)
			editor.POST("/admin/problem/:code/pdf/commit", auth.RequireProblemDraftEdit(), v2.AdminProblemPdfCommit)
			editor.DELETE("/admin/problem/:code/pdf", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemPdfDelete)
			editor.POST("/admin/problem/:code/data/sync", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataSync)
			editor.PATCH("/admin/problem/:code/data/reorder", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataReorder)
			editor.GET("/admin/problem/:code/data/download", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataDownload)
			editor.GET("/admin/problem/:code/data/files", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataFiles)
			editor.GET("/admin/problem/:code/data/file/*path", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataFileContent)
			editor.DELETE("/admin/problem/:code/data/file/*path", auth.RequireProblemEdit(), adminHandlers.AdminProblemDataFileDelete)
			editor.GET("/admin/problem/:code/data/testcase/:id/content", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataTestCaseContent)
			editor.PATCH("/admin/problem/:code/data/testcase/:id", auth.RequireProblemDraftEdit(), adminHandlers.AdminProblemDataTestCaseUpdate)
			editor.GET("/admin/problem/:code/diff", auth.RequireProblemEdit(), v2.AdminProblemSubmissionDiff)
			// v1 site views: contest create/edit/clone/MOSS/announce/disqualify,
			// the ProblemEdit formsets, problem_manage rejudge/rescore, comment_hide,
			// martor image upload and TicketMixin status/notes.
			editor.POST("/admin/contests", auth.RequirePerm("judge.add_contest"), v2.AdminContestCreate)
			editor.POST("/admin/contest/:key/clone", auth.RequireContestEdit(), auth.RequirePerm("judge.clone_contest"), v2.AdminContestClone)
			editor.GET("/admin/contest/:key/plagiarism", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestMossList)
			editor.POST("/admin/contest/:key/plagiarism", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestMossRun)
			editor.DELETE("/admin/contest/:key/plagiarism", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestMossDelete)
			editor.GET("/admin/contest/:key/plagiarism/report/*path", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestMossReport)
			editor.GET("/admin/contest/:key/plagiarism/references", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestRefList)
			editor.POST("/admin/contest/:key/plagiarism/references", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestRefAdd)
			editor.DELETE("/admin/contest/:key/plagiarism/references/:id", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestRefDelete)
			editor.DELETE("/admin/contest/:key/plagiarism/references", auth.RequireContestEdit(), auth.RequirePerm("judge.moss_contest"), v2.AdminContestRefRegenerate)
			editor.POST("/admin/contest/:key/tags/:tagId", auth.RequireContestEdit(), v2.AdminContestAddTag)
			editor.DELETE("/admin/contest/:key/tags/:tagId", auth.RequireContestEdit(), v2.AdminContestRemoveTag)
			editor.GET("/admin/solutions", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminSolutionList)
			editor.GET("/admin/solution/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminSolutionDetail)
			editor.POST("/admin/solutions", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminSolutionCreate)
			editor.PATCH("/admin/solution/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminSolutionUpdate)
			editor.DELETE("/admin/solution/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminSolutionDelete)
			editor.POST("/admin/submissions/batch-rejudge", auth.RequirePerm("judge.rejudge_submission_lot"), auth.RequirePerm("judge.rejudge_submission"), v2.AdminSubmissionBatchRejudge)
			editor.POST("/admin/submissions/batch-rescore", auth.RequirePerm("judge.rejudge_submission_lot"), auth.RequirePerm("judge.rejudge_submission"), v2.AdminSubmissionBatchRescore)
			editor.POST("/admin/problem/:code/rescore-all", auth.RequireProblemEdit(), auth.RequirePerm("judge.rejudge_submission_lot"), v2.AdminProblemRescoreAll)
			editor.POST("/admin/comment/:id/hide", auth.RequirePerm("judge.change_comment"), v2.CommentHide)
			editor.GET("/admin/language-limits", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminLanguageLimitList)
			editor.GET("/admin/language-limit/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminLanguageLimitDetail)
			editor.POST("/admin/language-limits", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminLanguageLimitCreate)
			editor.PATCH("/admin/language-limit/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminLanguageLimitUpdate)
			editor.DELETE("/admin/language-limit/:id", auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"), v2.AdminLanguageLimitDelete)
			// Lesson authoring; a PATCH of a live lesson needs publish (checked in the handler).
			editor.GET("/admin/courses", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminCourseList)
			editor.POST("/admin/courses", auth.RequirePerm("judge.publish_lesson"), v2.AdminCourseCreate)
			editor.PATCH("/admin/course/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminCourseUpdate)
			editor.DELETE("/admin/course/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminCourseDelete)
			editor.GET("/admin/lessons", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonList)
			editor.GET("/admin/lesson-stats", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonStats)
			editor.GET("/admin/lesson/:id", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonDetail)
			editor.POST("/admin/lessons", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonCreate)
			editor.PATCH("/admin/lesson/:id", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonUpdate)
			editor.POST("/admin/lesson/:id/publish", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonPublish)
			editor.POST("/admin/lesson/:id/unpublish", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonUnpublish)
			editor.DELETE("/admin/lesson/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonDelete)
			editor.POST("/admin/lesson-stages", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonStageCreate)
			editor.PATCH("/admin/lesson-stage/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonStageUpdate)
			editor.DELETE("/admin/lesson-stage/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonStageDelete)
			editor.GET("/admin/lesson-tracks", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonTrackList)
			editor.POST("/admin/lesson-tracks", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonTrackCreate)
			editor.PATCH("/admin/lesson-track/:id", auth.RequireAnyPerm("judge.edit_lesson", "judge.publish_lesson"), v2.AdminLessonTrackUpdate)
			editor.DELETE("/admin/lesson-track/:id", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonTrackDelete)
			editor.PUT("/admin/lesson-order", auth.RequirePerm("judge.publish_lesson"), v2.AdminLessonOrder)
			// Exam library; saving a published exam needs publish (checked in the handler).
			editor.GET("/admin/exams", auth.RequireAnyPerm("judge.edit_exam", "judge.publish_exam"), v2.AdminExamList)
			editor.POST("/admin/exams", auth.RequireAnyPerm("judge.edit_exam", "judge.publish_exam"), v2.AdminExamCreate)
			editor.GET("/admin/exam/:id", auth.RequireExamEdit(), v2.AdminExamDetail)
			editor.PATCH("/admin/exam/:id", auth.RequireExamEdit(), v2.AdminExamUpdate)
			editor.DELETE("/admin/exam/:id", auth.RequirePerm("judge.publish_exam"), v2.AdminExamDelete)
			editor.POST("/admin/exam-categories", auth.RequirePerm("judge.publish_exam"), v2.AdminExamCategoryCreate)
			editor.PATCH("/admin/exam-category/:id", auth.RequirePerm("judge.publish_exam"), v2.AdminExamCategoryUpdate)
			editor.DELETE("/admin/exam-category/:id", auth.RequirePerm("judge.publish_exam"), v2.AdminExamCategoryDelete)
			editor.PUT("/admin/exam-category-order", auth.RequirePerm("judge.publish_exam"), v2.AdminExamCategoryOrder)
			// What waits for the viewer; each kind checks its own permission.
			editor.GET("/admin/overview", v2.AdminOverview)
			editor.GET("/admin/suggestions", v2.AdminSuggestionList)
			editor.POST("/admin/suggestion/:id/decision", v2.AdminSuggestionDecide)
			editor.POST("/admin/suggestion/:id/accept", v2.AdminSuggestionAccept)
			editor.GET("/admin/exam-suggestions", auth.RequireAnyPerm("judge.edit_exam", "judge.publish_exam"), v2.AdminExamSuggestions)
			editor.POST("/admin/exam-suggestions/dismiss", auth.RequireAnyPerm("judge.edit_exam", "judge.publish_exam"), v2.AdminExamSuggestionDismiss)
			editor.POST("/admin/exam-suggestions/restore", auth.RequireAnyPerm("judge.edit_exam", "judge.publish_exam"), v2.AdminExamSuggestionRestore)
			editor.POST("/admin/markdown/image", auth.RequireImageUpload(), v2.AdminMarkdownImageUpload)
			editor.POST("/admin/uploads/sign", v2.AdminUploadSign)
			editor.POST("/admin/markdown/image/commit", auth.RequireImageUpload(), v2.AdminMarkdownImageCommit)
			editor.POST("/admin/ticket/:id/toggle", v2.RequireTicketAccess(), v2.AdminTicketToggleOpen)
			editor.POST("/admin/ticket/:id/set-contributive", v2.RequireTicketAccess(), v2.AdminTicketSetContributive)
			editor.POST("/admin/ticket/:id/status", v2.RequireTicketAccess(), v2.AdminTicketSetStatus)
			editor.PATCH("/admin/ticket/:id/notes", v2.RequireTicketAccess(), v2.AdminTicketUpdateNotes)
			// v1 EditContest is a site view gated on Contest.is_editable_by, not
			// is_staff; field-level perms are enforced in the handlers.
			editor.GET("/admin/contests", auth.RequireAnyPerm("judge.edit_own_contest", "judge.edit_all_contest"), v2.AdminContestList)
			editor.GET("/admin/contest/:key", auth.RequireContestEdit(), v2.AdminContestDetail)
			editor.PATCH("/admin/contest/:key", auth.RequireContestEdit(), v2.AdminContestUpdate)
			editor.POST("/admin/contest/:key/participation/:id/disqualify", auth.RequireContestEdit(), v2.AdminContestParticipationDisqualify)
			editor.POST("/admin/contest/:key/participation/:id/undisqualify", auth.RequireContestEdit(), v2.AdminContestParticipationUndisqualify)
			editor.GET("/admin/contest/:key/announcements", auth.RequireContestEdit(), v2.AdminContestAnnouncementList)
			editor.POST("/admin/contest/:key/announcements", auth.RequireContestEdit(), v2.AdminContestAnnouncementCreate)
			editor.PATCH("/admin/contest/:key/announcements/:id", auth.RequireContestEdit(), v2.AdminContestAnnouncementUpdate)
			editor.DELETE("/admin/contest/:key/announcements/:id", auth.RequireContestEdit(), v2.AdminContestAnnouncementDelete)
		}

		// =======================================================
		// ADMIN ROUTES (Admin Required)
		// =======================================================
		admin := apiv2.Group("")
		admin.Use(auth.AdminRequiredMiddleware())
		admin.Use(auth.BlockTimedFull())
		// Session cookies are SameSite=None, so without this an admin write
		// is forgeable cross-site. The web client echoes the csrf_token
		// cookie in X-CSRF-Token on every non-GET request.
		admin.Use(csrf.Middleware(csrf.DefaultConfig()))
		admin.Use(middleware.Audit()) // Audit logging for all admin actions
		{
			// Users
			admin.GET("/admin/users", auth.RequireAnyPerm("judge.view_profile", "judge.change_profile", "auth.view_user", "auth.change_user"), v2.AdminUserList)
			admin.GET("/admin/user/:id", auth.RequireAnyPerm("judge.view_profile", "judge.change_profile", "auth.view_user", "auth.change_user"), v2.AdminUserDetail)
			admin.PATCH("/admin/user/:id", auth.RequireAnyPerm("judge.change_profile", "auth.change_user"), v2.AdminUserUpdate)
			admin.DELETE("/admin/user/:id", auth.RequireAnyPerm("judge.deactivate_users", "auth.change_user"), v2.AdminUserDelete)
			admin.POST("/admin/user/:id/ban", auth.RequireAnyPerm("judge.deactivate_users", "auth.change_user"), v2.AdminUserBan)
			admin.POST("/admin/user/:id/unban", auth.RequireAnyPerm("judge.deactivate_users", "auth.change_user"), v2.AdminUserUnban)
			// Restrictions: see, add and lift per-kind or full, timed or not.
			admin.GET("/admin/user/:id/restrictions", auth.RequirePerm("judge.restrict_user"), v2.AdminRestrictionList)
			admin.POST("/admin/user/:id/restrictions", auth.RequirePerm("judge.restrict_user"), v2.AdminRestrictionCreate)
			admin.POST("/admin/restriction/:id/lift", auth.RequirePerm("judge.restrict_user"), v2.AdminRestrictionLift)
			// Practice solve bursts (plan 2): list, decide, archive.
			admin.GET("/admin/burst-flags", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagList)
			admin.GET("/admin/burst-flag/:id", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagDetail)
			admin.POST("/admin/burst-flag/:id/decision", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagDecision)
			admin.POST("/admin/burst-flag/:id/archive", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagArchive)
			admin.POST("/admin/burst-flag/:id/reference-check", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagReferenceCheck)
			admin.GET("/admin/burst-flag/:id/report/*path", auth.RequirePerm("judge.restrict_user"), v2.AdminBurstFlagReport)
			// Impersonation start lives in the CSRF-protected group below:
			// it mutates the session, so it must carry the double-submit
			// token. The admin gate + audit are re-applied per route there.
			admin.POST("/admin/users", auth.RequirePerm("auth.add_user"), v2.AdminUserCreate)
			admin.POST("/admin/user/:id/password", auth.RequirePerm("auth.change_user"), v2.AdminUserSetPassword)

			// Registrations / account activation (v1 registration profiles +
			// v2 email-verification tokens). Mutations are superuser-only
			// inside the handlers.
			admin.GET("/admin/registrations", auth.RequireAnyPerm("auth.view_user", "auth.change_user"), v2.AdminRegistrationList)
			admin.POST("/admin/registration/:userId/activate", v2.AdminRegistrationActivate)
			admin.POST("/admin/registration/:userId/resend", v2.AdminRegistrationResend)

			// Django group (role) management - writes rows in Django's own auth tables
			admin.GET("/admin/groups", auth.RequireAnyPerm("auth.view_group", "auth.change_group"), v2.AdminGroupList)
			admin.GET("/admin/group/:id", auth.RequireAnyPerm("auth.view_group", "auth.change_group"), v2.AdminGroupDetail)
			admin.POST("/admin/groups", v2.AdminGroupCreate)
			admin.PATCH("/admin/group/:id", v2.AdminGroupUpdate)
			admin.DELETE("/admin/group/:id", v2.AdminGroupDelete)
			admin.GET("/admin/group/:id/members", auth.RequireAnyPerm("auth.view_group", "auth.change_group"), v2.AdminGroupMembers)
			admin.POST("/admin/group/:id/members", v2.AdminGroupAddMember)
			admin.DELETE("/admin/group/:id/members/:userId", v2.AdminGroupRemoveMember)
			admin.GET("/admin/group/:id/deletion", v2.AdminGroupDeletion)
			admin.PUT("/admin/group-order", v2.AdminGroupOrder)
			admin.PUT("/admin/user/:id/access", v2.AdminUserSaveAccess)
			admin.PUT("/admin/name-style/:key/groups", v2.AdminNameStyleGroups)
			admin.GET("/admin/permissions", auth.RequireAnyPerm("auth.view_group", "auth.view_permission", "auth.change_group"), v2.AdminPermissionList)
			admin.POST("/admin/user/:id/groups", v2.AdminUserAddGroup)
			admin.DELETE("/admin/user/:id/groups/:groupId", v2.AdminUserRemoveGroup)
			admin.PUT("/admin/user/:id/groups", v2.AdminUserReplaceGroups)
			admin.PUT("/admin/user/:id/permissions", v2.AdminUserReplacePermissions)
			admin.POST("/admin/user/:id/security", v2.AdminUserSecurity)

			// Contests
			admin.DELETE("/admin/contest/:key", auth.RequireContestEdit(), auth.RequirePerm("judge.delete_contest"), v2.AdminContestDelete)
			admin.POST("/admin/contest/:key/lock", auth.RequireContestEdit(), auth.RequirePerm("judge.lock_contest"), v2.AdminContestLock)
			admin.POST("/admin/contest/:key/rate", auth.RequireContestEdit(), auth.RequirePerm("judge.contest_rating"), v2.AdminContestRate)

			// Contest plagiarism check (compare50; was /moss)

			// Contest Tags
			// These lists let in whoever may do anything with the object: who may only delete must find what.
			admin.GET("/admin/contest-tags", auth.RequireAnyPerm("judge.view_contesttag", "judge.add_contesttag", "judge.change_contesttag", "judge.delete_contesttag"), v2.AdminContestTagList)
			admin.GET("/admin/contest-tag/:id", auth.RequireAnyPerm("judge.view_contesttag", "judge.add_contesttag", "judge.change_contesttag", "judge.delete_contesttag"), v2.AdminContestTagDetail)
			admin.POST("/admin/contest-tags", auth.RequirePerm("judge.add_contesttag"), v2.AdminContestTagCreate)
			admin.PATCH("/admin/contest-tag/:id", auth.RequirePerm("judge.change_contesttag"), v2.AdminContestTagUpdate)
			admin.DELETE("/admin/contest-tag/:id", auth.RequirePerm("judge.delete_contesttag"), v2.AdminContestTagDelete)

			// Problems
			admin.DELETE("/admin/problem/:code", auth.RequireProblemEdit(), auth.RequirePerm("judge.delete_problem"), v2.AdminProblemDelete)
			// Problem Clone
			// Problem Clarifications
			admin.POST("/admin/problem/:code/clarification", auth.RequireProblemEdit(), v2.ProblemClarificationCreate)
			admin.DELETE("/admin/problem/clarification/:id", v2.ProblemClarificationDelete)
			admin.PATCH("/admin/problem/clarification/:id", v2.ProblemClarificationUpdate)
			// Problem Translations
			admin.GET("/admin/problem/:code/translations", auth.RequireProblemEdit(), v2.ProblemTranslationList)
			admin.POST("/admin/problem/:code/translations", auth.RequireProblemEdit(), auth.RequireFullMarkupForTranslations(), v2.ProblemTranslationCreate)
			admin.PATCH("/admin/problem/:code/translations/:id", auth.RequireProblemEdit(), auth.RequireFullMarkupForTranslations(), v2.ProblemTranslationUpdate)
			admin.DELETE("/admin/problem/:code/translations/:id", auth.RequireProblemEdit(), auth.RequireFullMarkupForTranslations(), v2.ProblemTranslationDelete)
			// Problem Data
			// Problem PDF
			// Problem Data - Reorder & File Operations
			// Problem Submission Diff Matrix

			// Solutions

			// Judges
			admin.GET("/admin/judges", auth.RequireAnyPerm("judge.view_judge", "judge.change_judge"), v2.AdminJudgeList)
			admin.GET("/admin/judge/:id", auth.RequireAnyPerm("judge.view_judge", "judge.change_judge"), v2.AdminJudgeDetail)
			admin.POST("/admin/judge/:id/block", auth.RequirePerm("judge.change_judge"), v2.AdminJudgeBlock)
			admin.POST("/admin/judge/:id/unblock", auth.RequirePerm("judge.change_judge"), v2.AdminJudgeUnblock)
			admin.POST("/admin/judge/:id/enable", auth.RequirePerm("judge.change_judge"), v2.AdminJudgeEnable)
			admin.POST("/admin/judge/:id/disable", auth.RequirePerm("judge.change_judge"), v2.AdminJudgeDisable)
			admin.PATCH("/admin/judge/:id", auth.RequirePerm("judge.change_judge"), v2.AdminJudgeUpdate)
			admin.POST("/admin/judges", auth.RequirePerm("judge.add_judge"), v2.AdminJudgeCreate)
			admin.DELETE("/admin/judge/:id", auth.RequirePerm("judge.delete_judge"), v2.AdminJudgeDelete)

			// Organizations
			admin.GET("/admin/organizations", auth.RequireAnyPerm("judge.view_organization", "judge.change_organization", "judge.edit_all_organization"), v2.AdminOrganizationList)
			admin.GET("/admin/classes", auth.RequireAnyPerm("judge.view_class", "judge.change_class"), v2.AdminClassList)
			admin.GET("/admin/class/:id", auth.RequireAnyPerm("judge.view_class", "judge.change_class"), v2.AdminClassDetail)
			admin.POST("/admin/classes", auth.RequirePerm("judge.add_class"), v2.AdminClassCreate)
			admin.PATCH("/admin/class/:id", auth.RequirePerm("judge.change_class"), v2.AdminClassUpdate)
			admin.DELETE("/admin/class/:id", auth.RequirePerm("judge.delete_class"), v2.AdminClassDelete)
			// Read-only (v1 OrganizationRequestAdmin)
			admin.GET("/admin/organization-requests", auth.RequireAnyPerm("judge.view_organizationrequest", "judge.change_organizationrequest"), v2.AdminOrganizationRequestList)
			// Comment locks (v1 judge_commentlock)
			admin.GET("/admin/comment-locks", auth.RequireAnyPerm("judge.view_commentlock", "judge.change_commentlock"), v2.AdminCommentLockList)
			admin.POST("/admin/comment-locks", auth.RequirePerm("judge.add_commentlock"), v2.AdminCommentLockCreate)
			admin.PATCH("/admin/comment-lock/:id", auth.RequirePerm("judge.change_commentlock"), v2.AdminCommentLockUpdate)
			admin.DELETE("/admin/comment-lock/:id", auth.RequirePerm("judge.delete_commentlock"), v2.AdminCommentLockDelete)
			admin.GET("/admin/organizations/dissolved", auth.RequirePerm("judge.edit_all_organization"), v2.AdminDissolvedOrganizations)
			admin.POST("/admin/organization/:id/restore", auth.RequirePerm("judge.edit_all_organization"), v2.AdminOrganizationRestore)
			admin.GET("/admin/organization/:id", auth.RequireAnyPerm("judge.view_organization", "judge.change_organization", "judge.edit_all_organization"), v2.AdminOrganizationDetail)
			admin.POST("/admin/organizations", auth.RequirePerm("judge.add_organization"), v2.AdminOrganizationCreate)
			admin.PATCH("/admin/organization/:id", auth.RequireOrgEdit(), v2.AdminOrganizationUpdate)
			admin.POST("/admin/organization/:id/recalculate", auth.RequireOrgEdit(), v2.AdminOrganizationRecalculate)
			admin.DELETE("/admin/organization/:id", auth.RequirePerm("judge.edit_all_organization"), v2.AdminOrganizationDelete)

			// Submissions
			admin.GET("/admin/submissions", auth.RequireAnyPerm("judge.view_all_submission", "judge.edit_own_problem"), v2.AdminSubmissionList)
			admin.GET("/admin/submission/:id", auth.RequireAnyPerm("judge.view_all_submission", "judge.edit_own_problem"), v2.AdminSubmissionDetail)
			admin.PATCH("/admin/submission/:id", auth.RequirePerm("judge.change_submission"), v2.AdminSubmissionUpdate)
			admin.POST("/admin/submission/:id/rejudge", v2.AdminSubmissionRejudge)
			admin.POST("/admin/submission/:id/abort", v2.AdminSubmissionAbort)
			admin.DELETE("/admin/submission/:id", auth.RequirePerm("judge.delete_submission"), v2.AdminSubmissionDelete)
			admin.POST("/admin/submissions/bulk-delete", auth.RequirePerm("judge.delete_submission"), v2.AdminSubmissionBulkDelete)
			admin.POST("/admin/submission/:id/rescore", v2.AdminSubmissionRescore)
			admin.POST("/admin/recalculate-points", v2.AdminRecalculatePoints)

			// Comments Admin
			admin.GET("/admin/comments", auth.RequireAnyPerm("judge.view_comment", "judge.change_comment"), v2.AdminCommentList)
			admin.POST("/admin/comments/bulk-hide", v2.AdminCommentBulkHide)
			admin.PATCH("/admin/comment/:id", v2.AdminCommentUpdate)
			admin.DELETE("/admin/comment/:id", v2.AdminCommentDelete)

			// Languages Admin
			admin.GET("/admin/languages", auth.RequireAnyPerm("judge.view_language", "judge.add_language", "judge.change_language", "judge.delete_language"), v2.AdminLanguageList)
			admin.GET("/admin/language/:id", auth.RequireAnyPerm("judge.view_language", "judge.add_language", "judge.change_language", "judge.delete_language"), v2.AdminLanguageDetail)
			admin.POST("/admin/languages", v2.AdminLanguageCreate)
			admin.PATCH("/admin/language/:id", v2.AdminLanguageUpdate)
			admin.DELETE("/admin/language/:id", v2.AdminLanguageDelete)

			// Language Limits Admin

			// Blog Posts Admin
			admin.GET("/admin/updates", auth.RequirePerm("judge.edit_all_post"), v2.AdminSiteUpdateList)
			admin.POST("/admin/updates", auth.RequirePerm("judge.edit_all_post"), v2.AdminSiteUpdateSave)
			admin.PATCH("/admin/update/:id", auth.RequirePerm("judge.edit_all_post"), v2.AdminSiteUpdateSave)
			admin.DELETE("/admin/update/:id", auth.RequirePerm("judge.edit_all_post"), v2.AdminSiteUpdateDelete)
			admin.GET("/admin/blog-posts", auth.RequireAnyPerm("judge.view_blogpost", "judge.change_blogpost", "judge.edit_all_post"), v2.AdminBlogPostList)
			admin.GET("/admin/blog-post/:id", auth.RequireAnyPerm("judge.view_blogpost", "judge.change_blogpost", "judge.edit_all_post"), v2.AdminBlogPostDetail)
			admin.POST("/admin/blog-posts", v2.AdminBlogPostCreate)
			admin.PATCH("/admin/blog-post/:id", v2.AdminBlogPostUpdate)
			admin.DELETE("/admin/blog-post/:id", v2.AdminBlogPostDelete)

			// Shared markdown image upload (blog posts, license text)
			// Direct-to-R2 uploads: sign, browser PUTs to R2, then commit.

			// Licenses Admin
			admin.GET("/admin/licenses", auth.RequireAnyPerm("judge.view_license", "judge.add_license", "judge.change_license", "judge.delete_license"), v2.AdminLicenseList)
			admin.GET("/admin/license/:id", auth.RequireAnyPerm("judge.view_license", "judge.add_license", "judge.change_license", "judge.delete_license"), v2.AdminLicenseDetail)
			admin.POST("/admin/licenses", v2.AdminLicenseCreate)
			admin.PATCH("/admin/license/:id", v2.AdminLicenseUpdate)
			admin.DELETE("/admin/license/:id", v2.AdminLicenseDelete)

			// Problem Taxonomy Admin
			admin.GET("/admin/problem-groups", auth.RequireAnyPerm("judge.view_problemgroup", "judge.add_problemgroup", "judge.change_problemgroup", "judge.delete_problemgroup"), v2.AdminProblemGroupList)
			admin.GET("/admin/problem-group/:id", auth.RequireAnyPerm("judge.view_problemgroup", "judge.add_problemgroup", "judge.change_problemgroup", "judge.delete_problemgroup"), v2.AdminProblemGroupDetail)
			admin.POST("/admin/problem-groups", v2.AdminProblemGroupCreate)
			admin.PATCH("/admin/problem-group/:id", v2.AdminProblemGroupUpdate)
			admin.DELETE("/admin/problem-group/:id", v2.AdminProblemGroupDelete)
			admin.GET("/admin/problem-types", auth.RequireAnyPerm("judge.view_problemtype", "judge.add_problemtype", "judge.change_problemtype", "judge.delete_problemtype"), v2.AdminProblemTypeList)
			admin.GET("/admin/problem-type/:id", auth.RequireAnyPerm("judge.view_problemtype", "judge.add_problemtype", "judge.change_problemtype", "judge.delete_problemtype"), v2.AdminProblemTypeDetail)
			admin.POST("/admin/problem-types", v2.AdminProblemTypeCreate)
			admin.PATCH("/admin/problem-type/:id", v2.AdminProblemTypeUpdate)
			admin.DELETE("/admin/problem-type/:id", v2.AdminProblemTypeDelete)

			// Tickets (Admin)
			admin.GET("/admin/tickets", auth.RequireAnyPerm("judge.view_ticket", "judge.change_ticket"), v2.AdminTicketList)
			admin.GET("/admin/ticket/:id", auth.RequireAnyPerm("judge.view_ticket", "judge.change_ticket"), v2.AdminTicketDetail)
			admin.POST("/admin/ticket/:id/assign", auth.RequirePerm("judge.change_ticket"), v2.AdminTicketAssign)
			admin.PATCH("/admin/ticket/:id", auth.RequirePerm("judge.change_ticket"), v2.AdminTicketUpdate)
			admin.PATCH("/admin/ticket/:id/message/:messageId", auth.RequirePerm("judge.change_ticket"), v2.AdminTicketMessageUpdate)
			admin.DELETE("/admin/ticket/:id/message/:messageId", auth.RequirePerm("judge.change_ticket"), v2.AdminTicketMessageDelete)
			admin.DELETE("/admin/ticket/:id", auth.RequirePerm("judge.delete_ticket"), v2.AdminTicketDelete)

			// Navigation Bars (v1 admin gates the whole model with
			// judge.change_navigationbar; HasPerm lets superusers pass)
			admin.GET("/admin/navigation-bars", auth.RequireAnyPerm("judge.view_navigationbar", "judge.change_navigationbar"), v2.AdminNavigationBarList)
			admin.GET("/admin/navigation-bar/:id", auth.RequireAnyPerm("judge.view_navigationbar", "judge.change_navigationbar"), v2.AdminNavigationBarDetail)
			admin.POST("/admin/navigation-bars", auth.RequirePerm("judge.change_navigationbar"), v2.AdminNavigationBarCreate)
			admin.PUT("/admin/navigation-bars/order", auth.RequirePerm("judge.change_navigationbar"), v2.AdminNavigationBarOrder)
			admin.PATCH("/admin/navigation-bar/:id", auth.RequirePerm("judge.change_navigationbar"), v2.AdminNavigationBarUpdate)
			admin.DELETE("/admin/navigation-bar/:id", auth.RequirePerm("judge.change_navigationbar"), v2.AdminNavigationBarDelete)

			// Flat pages + redirects (Django contrib tables, single site), with the
			// codenames v1's Django admin checks.
			admin.GET("/admin/flat-pages", auth.RequireAnyPerm("flatpages.view_flatpage", "flatpages.change_flatpage"), v2.AdminFlatPageList)
			admin.GET("/admin/flat-page/:id", auth.RequireAnyPerm("flatpages.view_flatpage", "flatpages.change_flatpage"), v2.AdminFlatPageDetail)
			admin.POST("/admin/flat-pages", auth.RequirePerm("flatpages.change_flatpage"), v2.AdminFlatPageCreate)
			admin.PATCH("/admin/flat-page/:id", auth.RequirePerm("flatpages.change_flatpage"), v2.AdminFlatPageUpdate)
			admin.DELETE("/admin/flat-page/:id", auth.RequirePerm("flatpages.change_flatpage"), v2.AdminFlatPageDelete)
			admin.GET("/admin/redirects", auth.RequireAnyPerm("redirects.view_redirect", "redirects.change_redirect"), v2.AdminRedirectList)
			admin.GET("/admin/redirect/:id", auth.RequireAnyPerm("redirects.view_redirect", "redirects.change_redirect"), v2.AdminRedirectDetail)
			admin.POST("/admin/redirects", auth.RequirePerm("redirects.change_redirect"), v2.AdminRedirectCreate)
			admin.PATCH("/admin/redirect/:id", auth.RequirePerm("redirects.change_redirect"), v2.AdminRedirectUpdate)
			admin.DELETE("/admin/redirect/:id", auth.RequirePerm("redirects.change_redirect"), v2.AdminRedirectDelete)

			// Apps that offer "Sign in with CLAOJ".
			admin.GET("/admin/stats/judges", v2.RequireStatsAdmin, v2.JudgeStats)
			admin.GET("/admin/stats/submissions", v2.RequireStatsAdmin, v2.SubmissionTimeline)
			admin.GET("/admin/stats/users", v2.RequireStatsAdmin, v2.UserStats)
			admin.GET("/admin/oauth-apps", v2.RequireOAuthAppAdmin, v2.AdminOAuthAppList)
			admin.POST("/admin/oauth-apps", v2.RequireOAuthAppAdmin, v2.AdminOAuthAppCreate)
			admin.PATCH("/admin/oauth-apps/:id", v2.RequireOAuthAppAdmin, v2.AdminOAuthAppUpdate)
			admin.DELETE("/admin/oauth-apps/:id", v2.RequireOAuthAppAdmin, v2.AdminOAuthAppDelete)
			admin.POST("/admin/oauth-apps/:id/secret", v2.RequireOAuthAppAdmin, v2.AdminOAuthAppSecret)

			// Misc Configs
			admin.GET("/admin/misc-configs", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminMiscConfigList)
			admin.GET("/admin/misc-config/:id", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminMiscConfigDetail)
			admin.POST("/admin/misc-configs", auth.RequirePerm("judge.add_miscconfig"), v2.AdminMiscConfigCreate)
			admin.PATCH("/admin/misc-config/:id", auth.RequirePerm("judge.change_miscconfig"), v2.AdminMiscConfigUpdate)
			admin.DELETE("/admin/misc-config/:id", auth.RequirePerm("judge.delete_miscconfig"), v2.AdminMiscConfigDelete)
			admin.GET("/admin/rating-decay", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminRatingDecayGet)
			admin.PUT("/admin/rating-decay", auth.RequirePerm("judge.change_miscconfig"), v2.AdminRatingDecayUpdate)
			admin.GET("/admin/contribution-values", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminContributionValuesGet)
			admin.PUT("/admin/contribution-values", auth.RequirePerm("judge.change_miscconfig"), v2.AdminContributionValuesUpdate)
			admin.POST("/admin/contribution-values/recalculate", auth.RequirePerm("judge.change_miscconfig"), v2.AdminContributionRecalculate)
			admin.PUT("/admin/name-styles", auth.RequirePerm("judge.change_miscconfig"), v2.AdminNameStylesUpdate)
			admin.GET("/admin/site-theme", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminSiteThemeGet)
			admin.PUT("/admin/site-theme", auth.RequirePerm("judge.change_miscconfig"), v2.AdminSiteThemeUpdate)
			admin.POST("/admin/site-theme/preview", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminSiteThemePreview)
			// Streak freeze giveaways (streak_freeze_grant)
			admin.GET("/admin/streak-freezes", auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig"), v2.AdminStreakFreezeList)
			admin.POST("/admin/streak-freezes", auth.RequirePerm("judge.change_miscconfig"), v2.AdminStreakFreezeCreate)
			admin.DELETE("/admin/streak-freeze/:id", auth.RequirePerm("judge.change_miscconfig"), v2.AdminStreakFreezeDelete)

			// Audit Logs
			admin.GET("/audit-logs", auth.RequireAnyPerm("admin.view_logentry"), v2.AdminAuditLogList)
			admin.GET("/audit-log/:id", auth.RequireAnyPerm("admin.view_logentry"), v2.AdminAuditLogDetail)

			// Achievements: built-ins are seeded; admins create custom badges.
			admin.GET("/admin/achievements", auth.RequirePerm("judge.manage_achievements"), v2.AdminAchievementList)
			admin.POST("/admin/achievements", auth.RequirePerm("judge.manage_achievements"), v2.AdminAchievementCreate)
			admin.PATCH("/admin/achievements/:id", auth.RequirePerm("judge.manage_achievements"), v2.AdminAchievementUpdate)
			admin.POST("/admin/achievements/:id/award", auth.RequirePerm("judge.manage_achievements"), v2.AdminAchievementAward)
			admin.DELETE("/admin/achievements/:id/award", auth.RequirePerm("judge.manage_achievements"), v2.AdminAchievementRevoke)
		}

		apiv2.GET("/problems", v2.ProblemList)
		apiv2.GET("/problems/random", v2.RandomProblem)
		apiv2.GET("/problems/trending", v2.TrendingProblems)
		// Suggestions awaiting review (judge.suggest_new_problem), and the
		// public taxonomy the problem-list filters are built from.
		apiv2.GET("/problems/suggest", v2.SuggestProblemList)
		apiv2.GET("/suggestions/eligibility", v2.SuggestionEligibility)
		apiv2.GET("/license/:key", v2.PublicLicenseDetail)
		// Public navbar (v1 judge_navigationbar) that drives the site header.
		apiv2.GET("/navigation", v2.PublicNavigation)
		apiv2.GET("/problem-groups", v2.ProblemGroupList)
		apiv2.GET("/problem-types", v2.ProblemTypeList)
		apiv2.GET("/licenses", v2.LicenseList)
		apiv2.GET("/problem/:code", v2.ProblemDetail)
		apiv2.GET("/problem/:code/stats", v2.ProblemStats)
		apiv2.GET("/problem/:code/solution", v2.ProblemSolution)
		apiv2.GET("/problem/:code/solution/exists", v2.ProblemSolutionExists)
		// Problem PDF Statement
		apiv2.GET("/problem/:code/pdf", v2.ProblemStatementPDF)
		// Problem Feeds
		apiv2.GET("/problems/feed/rss", v2.ProblemFeedRSS)
		apiv2.GET("/problems/feed/atom", v2.ProblemFeedAtom)
		// Problem Language Limits
		apiv2.GET("/problem/:code/language-limits", v2.ProblemLanguageLimits)
		// Problem Clarifications (public read)
		apiv2.GET("/problem/:code/clarifications", v2.ProblemClarificationList)

		apiv2.GET("/events", events.ServeWS)

		apiv2.GET("/contests", contestHandlers.ContestList)
		apiv2.GET("/contest-tags", v2.ContestTagList)
		apiv2.GET("/contests/calendar", v2.ContestCalendar)
		apiv2.GET("/contest/:key", contestHandlers.ContestDetail)
		apiv2.GET("/contest/:key/ranking", v2.ContestRanking)
		apiv2.GET("/contest/:key/ranking/pdf", v2.ContestRankingPDF)
		apiv2.GET("/contest/:key/rank/:problem", v2.ContestProblemRank)
		apiv2.GET("/contest/:key/stats", contestHandlers.ContestStats)
		apiv2.GET("/contest/:key/stats/public", contestHandlers.ContestPublicStats)
		apiv2.GET("/contest/:key/participations", contestHandlers.ParticipationList)

		apiv2.GET("/submissions", v2.SubmissionList)
		apiv2.GET("/submissions/stats", v2.SubmissionResultStats)
		apiv2.GET("/submission/:id", v2.SubmissionDetail)
		apiv2.GET("/submissions/:id1/diff/:id2", v2.SubmissionDiff)

		apiv2.GET("/users", v2.UserList)
		apiv2.GET("/user/:user", v2.UserDetail)
		apiv2.GET("/user/:user/solved", v2.UserSolvedProblems)
		apiv2.GET("/user/:user/rating", v2.UserRatingHistory)
		apiv2.GET("/user/:user/rating-detail", v2.UserRatingDetail)
		apiv2.GET("/user/:user/analytics", v2.UserAnalytics)
		apiv2.GET("/user/:user/solved-stats", v2.UserSolvedStats)
		apiv2.GET("/user/:user/pp-breakdown", v2.UserPPBreakdown)
		apiv2.GET("/user/:user/streak", v2.UserStreak)
		apiv2.GET("/user/:user/achievements", v2.UserAchievements)

		// Ratings leaderboard
		apiv2.GET("/ratings/leaderboard", v2.RatingLeaderboard)
		apiv2.GET("/streaks/leaderboard", v2.StreakLeaderboard)

		apiv2.GET("/organizations", v2.OrganizationList)
		apiv2.GET("/organization/:id", v2.OrganizationDetail)
		apiv2.GET("/organization/:id/problems", v2.OrganizationProblemList)
		apiv2.GET("/organization/:id/contests", v2.OrganizationContestList)
		apiv2.GET("/organization/:id/submissions", v2.OrganizationSubmissionList)
		apiv2.GET("/languages", v2.LanguageList)
		apiv2.GET("/judges", v2.JudgeList)
		// v1 /runtimes + /runtimes/matrix (public; non-staff see only runtimes
		// reported by online judges)
		apiv2.GET("/runtimes", v2.RuntimeList)
		apiv2.GET("/runtimes/matrix", v2.RuntimeMatrix)

		// Stats
		apiv2.GET("/stats/overall", v2.OverallStats)
		apiv2.GET("/stats/problems", v2.ProblemStatsList)
		apiv2.GET("/stats/contests", v2.ContestStatsList)

		// Comments
		apiv2.GET("/updates", v2.SiteUpdateList)
		apiv2.GET("/updates/:id", v2.SiteUpdateDetail)
		apiv2.GET("/comments", v2.CommentList)
		apiv2.GET("/comments/feed/rss", v2.CommentFeedRSS)
		apiv2.GET("/comments/feed/atom", v2.CommentFeedAtom)

		// Contest clarifications (public read)
		apiv2.GET("/contest/:key/clarifications", contestHandlers.ContestClarificationList)

		// Blogs
		apiv2.GET("/blogs", v2.BlogList)
		// Guided lessons
		apiv2.GET("/courses", v2.Courses)
		apiv2.GET("/lessons", v2.LessonPath)
		apiv2.GET("/lesson/:slug", v2.LessonDetail)
		apiv2.GET("/lesson-tracks", v2.LessonTracks)
		apiv2.GET("/exams", v2.ExamList)
		apiv2.GET("/exam/:slug", v2.ExamDetail)
		apiv2.GET("/exam/:slug/topics", v2.ExamTopics)
		apiv2.GET("/problem/:code/exams", v2.ProblemExams)
		apiv2.GET("/lesson-stats", v2.LessonStats)
		apiv2.GET("/name-styles", v2.NameStyles)
		apiv2.GET("/site-theme", v2.SiteTheme)
		apiv2.GET("/blog/:id", v2.BlogDetail)
		apiv2.GET("/blogs/feed/rss", v2.BlogFeedRSS)
		apiv2.GET("/blogs/feed/atom", v2.BlogFeedAtom)

		// Uploaded markdown images (blog posts, license text)
		apiv2.GET("/media/:name", v2.MarkdownMediaServe)

		// Uploaded submission files for file-only languages. The judge agent
		// fetches SiteFullURL + SubmissionSource.source, i.e. this route.
		apiv2.GET("/submission-file/:name", v2.SubmissionFileServe)

		// Flat pages + redirects (v1 contrib tables). /page feeds the web
		// catch-all route, /redirects-map feeds the web proxy's path redirects.
		apiv2.GET("/page", v2.FlatPageLookup)
		apiv2.GET("/redirects-map", v2.RedirectMap)

		// Sitemap (public)
		apiv2.GET("/sitemap.xml", v2.SitemapIndex)
		apiv2.GET("/sitemap-static.xml", v2.SitemapStatic)
		apiv2.GET("/sitemap-problems.xml", v2.SitemapProblems)
		apiv2.GET("/sitemap-editorials.xml", v2.SitemapEditorials)
		apiv2.GET("/sitemap-contests.xml", v2.SitemapContests)
		apiv2.GET("/sitemap-lessons.xml", v2.SitemapLessons)
		apiv2.GET("/sitemap-exams.xml", v2.SitemapExams)
		apiv2.GET("/sitemap-users.xml", v2.SitemapUsers)
		apiv2.GET("/sitemap-blog-posts.xml", v2.SitemapBlogPosts)
		apiv2.GET("/sitemap-organizations.xml", v2.SitemapOrganizations)
		apiv2.GET("/legacy-pdf/:file", v2.LegacyPDFRedirect)

		// Protected endpoints with CSRF protection
		protected := apiv2.Group("")
		protected.Use(auth.RequiredMiddleware())
		protected.Use(csrf.Middleware(csrf.DefaultConfig()))
		// A timed full blocks every write except the appeal/security allowlist.
		protected.Use(auth.BlockTimedFull())
		{
			protected.POST("/auth/revoke-all-sessions", authHandlers.RevokeAllSessions)
			// Logged-in password change (the settings page). Distinct from the
			// public /auth/password/reset* pair, which is the forgot-password
			// flow for users who can't sign in.
			protected.POST("/auth/password/change", authHandlers.PasswordChange)
			// Self-service account deactivation (settings → Danger zone).
			// Deactivates and anonymizes the account; rows that rankings and
			// problem stats depend on are kept.
			protected.POST("/auth/account/delete", authHandlers.DeleteAccount)
			// Connected provider accounts (Settings → OAuth): list and unlink.
			// Linking starts at GET /auth/oauth/:provider?mode=link.
			protected.GET("/auth/oauth/links", authHandlers.OAuthLinksList)
			protected.DELETE("/auth/oauth/links/:provider", authHandlers.OAuthUnlink)
			// The Allow page of "Sign in with CLAOJ".
			protected.GET("/oauth/requests/:id", auth.ActiveUserRequiredMiddleware(), oidcprovider.GetRequest)
			protected.POST("/oauth/requests/:id", auth.ActiveUserRequiredMiddleware(), oidcprovider.AnswerRequest)
			// Settings, Connected apps: what the user allowed, and taking it back.
			protected.GET("/oauth/grants", v2.OAuthGrantList)
			protected.DELETE("/oauth/grants/:id", v2.OAuthGrantDelete)
			// Self-service email change (settings Account tab): start mails a
			// one-time link, confirm redeems it for the logged-in account.
			protected.POST("/auth/email/change", v2.EmailChangeStart)
			protected.POST("/auth/email/change/confirm", v2.EmailChangeConfirm)
			// Hidden problem suggestions (v1 ProblemSuggest form).
			protected.POST("/problems/suggest", auth.RequirePerm("judge.suggest_new_problem"), auth.RequireUnrestricted(restriction.KindPost), v2.SuggestProblemCreate)

			// TOTP/2FA management (requires an authenticated session).
			// Previously mis-registered in the public group before the auth
			// middleware, so these ran with user_id=0 - setup returned "user
			// not found" and 2FA could never be enabled.
			protected.GET("/auth/totp/status", v2.TotpStatus)
			protected.POST("/auth/totp/setup", v2.TotpSetup)
			protected.POST("/auth/totp/confirm", v2.TotpConfirm)
			protected.POST("/auth/totp/disable", v2.TotpDisable)
			protected.POST("/auth/totp/backup-codes", v2.TotpBackupCodesGenerate)
			// WebAuthn Credential Management
			// Status and registration act on the signed-in user (they read user_id).
			protected.GET("/auth/webauthn/status", v2.WebAuthnStatus)
			protected.POST("/auth/webauthn/register/begin", v2.WebAuthnBeginRegistration)
			protected.POST("/auth/webauthn/register/finish", v2.WebAuthnFinishRegistration)
			protected.GET("/auth/webauthn/credentials", v2.WebAuthnCredentialsList)
			protected.PATCH("/auth/webauthn/credentials/:id", v2.WebAuthnCredentialUpdate)
			protected.DELETE("/auth/webauthn/credentials/:id", v2.WebAuthnCredentialDelete)
			protected.POST("/problem/:code/submit", v2.Submit)
			protected.GET("/user/me", v2.CurrentUser)
			protected.PATCH("/user/me", v2.UpdateProfile)
			// Markdown images (comments, blog posts): any signed-in user, as
			// v1's martor upload. ponytail: only BunkerWeb's per-IP request
			// limit caps volume; add a per-user quota if uploads get abused.
			protected.POST("/user/uploads/image/sign", v2.UserImageUploadSign)
			protected.POST("/user/markdown/image/commit", v2.AdminMarkdownImageCommit)
			protected.POST("/user/markdown/image", v2.AdminMarkdownImageUpload)
			protected.GET("/user/images", v2.UserImageList)
			protected.DELETE("/user/images/:id", v2.UserImageDelete)
			protected.POST("/user/avatar/sign", v2.AvatarUploadSign)
			protected.PUT("/user/avatar", v2.AvatarSet)
			protected.DELETE("/user/avatar", v2.AvatarDelete)
			protected.POST("/admin/impersonate/:userId", auth.AdminRequiredMiddleware(), middleware.Audit(), v2.AdminImpersonateStart)
			protected.POST("/admin/impersonate/exit", v2.AdminImpersonateExit)

			// API Token Management
			protected.GET("/user/api-token", v2.GetAPIToken)
			protected.POST("/user/api-token", v2.GenerateAPIToken)
			protected.DELETE("/user/api-token", v2.RevokeAPIToken)

			// User Data Export
			// Restrictions: the user's appeal of an active one (allowed under a timed
			// full ban, see auth.BlockTimedFull's allowlist).
			protected.POST("/me/restrictions/:id/appeal", v2.RestrictionAppeal)
			protected.POST("/user/export/request", v2.UserExportRequest)
			protected.GET("/user/export/status", v2.UserExportStatus)
			protected.GET("/user/export/download/:export_id", v2.UserExportDownload)

			protected.POST("/contest/:key/join", v2.ContestJoin)
			protected.POST("/contest/:key/leave", v2.ContestLeave)
			protected.POST("/contest/:key/register", v2.ContestRegister)
			protected.DELETE("/contest/:key/register", v2.ContestUnregister)
			protected.POST("/submission/:id/abort", v2.SubmissionAbort)
			// v1 /problem/<p>/resubmit/<submission>: prefill from an earlier
			// submission (owner, or judge.resubmit_other).
			protected.GET("/submission/:id/resubmit", v2.SubmissionResubmitSource)
			protected.GET("/user/contests", contestHandlers.UserParticipationList)

			// Tickets
			protected.GET("/tickets", v2.TicketList)
			protected.POST("/tickets", v2.TicketCreate)
			protected.GET("/ticket/:id", v2.TicketDetail)
			protected.POST("/ticket/:id/message", v2.TicketReply)

			// Comments
			protected.POST("/comments", v2.CommentCreate)
			protected.POST("/comment/:id/vote", v2.CommentVote)
			protected.PATCH("/comment/:id", v2.CommentUpdate)
			protected.DELETE("/comment/:id", v2.CommentDelete)
			protected.GET("/comment/:id/revisions", v2.CommentRevisionList)

			// Contest clarifications (protected write)
			protected.POST("/contest/:key/clarifications", auth.RequireUnrestricted(restriction.KindComment), contestHandlers.ContestClarificationCreate)
			protected.POST("/contest/:key/clarification/:id/answer", contestHandlers.ContestClarificationAnswer)
			protected.DELETE("/contest/:key/clarification/:id", contestHandlers.ContestClarificationDelete)

			// Blogs
			protected.POST("/blog/:id/vote", v2.BlogVoteHandler)
			// Public blog authoring (v1 /post/new, /post/<id>/edit).
			protected.POST("/blogs", auth.RequireUnrestricted(restriction.KindPost), v2.PublicBlogPostCreate)
			protected.PATCH("/blog/:id", auth.RequireUnrestricted(restriction.KindPost), v2.PublicBlogPostUpdate)
			protected.DELETE("/blog/:id", v2.OrganizationPostDelete)

			// Organizations
			// Suggestions of problems, exams and organizations. Handlers answer 404
			// to everyone but the author and the reviewers.
			protected.GET("/exam-choices", v2.ExamChoices)
			protected.GET("/suggestions", v2.SuggestionMine)
			protected.POST("/suggestions", auth.RequireUnrestricted(restriction.KindPost), v2.SuggestionCreate)
			protected.POST("/suggestions/files", auth.RequireUnrestricted(restriction.KindPost), v2.SuggestionFileCreate)
			protected.POST("/suggestions/files/chunk", auth.RequireUnrestricted(restriction.KindPost), v2.SuggestionFileChunk)
			protected.GET("/suggestions/file/:id", v2.SuggestionFileGet)
			protected.GET("/suggestions/slug/:slug", v2.SuggestionSlug)
			protected.GET("/suggestion/:id", v2.SuggestionDetail)
			protected.PATCH("/suggestion/:id", auth.RequireUnrestricted(restriction.KindPost), v2.SuggestionUpdate)
			protected.POST("/suggestion/:id/withdraw", v2.SuggestionWithdraw)

			protected.POST("/organizations", auth.RequireUnrestricted(restriction.KindPost), v2.PublicOrganizationCreate)
			protected.PATCH("/organization/:id", v2.UpdateOrganization)
			protected.GET("/organization/:id/overview", auth.RequireOrgStaff(), v2.OrganizationOverview)
			protected.POST("/organization/:id/join", v2.JoinOrganization)
			protected.POST("/organization/:id/leave", v2.LeaveOrganization)
			protected.POST("/organization/:id/request", v2.RequestJoinOrganization)
			protected.DELETE("/organization/:id/request", v2.WithdrawOrganizationRequest)
			protected.GET("/organization/:id/requests", v2.OrganizationRequestList)
			protected.PUT("/organization/:id/role", v2.OrganizationSetRole)
			protected.GET("/organization/:id/dissolve", v2.OrganizationLoss)
			protected.POST("/organization/:id/dissolve", v2.OrganizationDissolve)
			protected.GET("/organization/:id/invitations", v2.OrganizationInvitationList)
			protected.POST("/organization/:id/invitations", v2.OrganizationInvite)
			protected.DELETE("/organization/:id/invitation/:iid", v2.OrganizationInvitationWithdraw)
			protected.POST("/organization/:id/invitation", v2.OrganizationInvitationAnswer)
			protected.GET("/organization/:id/posting", v2.OrganizationPosting)
			protected.PATCH("/organization/:id/posting", v2.OrganizationPostingUpdate)
			protected.GET("/me/badges", v2.Badges)
			protected.GET("/organization/:id/privacy", v2.OrganizationPrivacy)
			protected.PATCH("/organization/:id/privacy", v2.OrganizationPrivacyUpdate)
			protected.GET("/me/organizations/pending", v2.OrganizationsPending)
			protected.POST("/organization/request/:rid/handle", v2.HandleOrganizationRequest)
			protected.POST("/organization/:id/kick", v2.KickUser)
			// Org-admin scoped content creation (v1 *CreateOrganization views):
			// create permission + org-admin membership, organization forced.
			protected.POST("/organization/:id/problems", auth.RequireUnrestricted(restriction.KindPost), v2.OrganizationProblemCreate)
			protected.POST("/organization/:id/contests", auth.RequireUnrestricted(restriction.KindPost), v2.OrganizationContestCreate)
			protected.POST("/organization/:id/blog-posts", auth.RequireUnrestricted(restriction.KindPost), v2.OrganizationBlogPostCreate)

			// Notifications
			protected.GET("/notifications", v2.NotificationList)
			protected.GET("/notifications/unread-count", v2.NotificationUnreadCount)
			protected.POST("/notifications/:id/read", v2.NotificationMarkRead)
			protected.POST("/notifications/read-all", v2.NotificationMarkAllRead)
			protected.DELETE("/notifications/:id", v2.NotificationDelete)
			protected.GET("/notifications/preferences", v2.NotificationPreferencesGet)
			protected.PATCH("/notifications/preferences", v2.NotificationPreferencesUpdate)

			// Featured achievement badges (profile header).
			protected.PUT("/me/featured-achievements", v2.FeaturedAchievementsUpdate)
			protected.GET("/me/achievements/new", v2.MyNewAchievements)
			protected.POST("/me/achievements/seen", v2.MarkAchievementsSeen)

			// Join or leave the learning path.
			// Mock exams.
			protected.POST("/exam/:slug/attempts", v2.ExamAttemptStart)
			protected.GET("/me/contest", v2.MyContest)
			protected.GET("/me/exam-attempt", v2.MyExamAttempt)
			protected.POST("/me/exam-attempt/:id/finish", v2.ExamAttemptFinish)
			protected.GET("/me/exam-attempts", v2.MyExamAttempts)
			protected.GET("/exam-attempt/:id", v2.ExamAttemptDetail)
			protected.POST("/me/learn", v2.LessonEnroll)
			protected.DELETE("/me/learn", v2.LessonUnenroll)
			protected.PUT("/me/learn/track", v2.LessonTrackFollow)
			protected.DELETE("/me/learn/track", v2.LessonTrackUnfollow)
			protected.PUT("/me/lesson/:slug/rating", v2.LessonRate)
		}
	}

	return r
}
