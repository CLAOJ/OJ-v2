package auth

import (
	"net/http"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PermManageSuggestions lets its holder see and decide on every problem and exam
// suggestion, and edit the drafts made from them.
const PermManageSuggestions = "judge.manage_suggestions"

const permSuggest = "judge.suggest_new_problem"

// The current rating needed to suggest a problem or exam (cyan), and to request
// an organization without a teacher's proof (blue).
const (
	SuggestRating      = 1400
	OrganizationRating = 1600
)

// SeedSuggestionPermission creates judge.manage_suggestions if it is missing.
func SeedSuggestionPermission(database *gorm.DB) error {
	_, err := models.SeedPermissions(database, "suggestion",
		models.AuthPermission{Codename: "manage_suggestions", Name: "Can manage suggestions"})
	return err
}

// ReviewPerm is the permission that decides on suggestions of a kind.
func ReviewPerm(kind string) string {
	if kind == models.SuggestOrganization || kind == models.SuggestRight {
		return "judge.add_organization"
	}
	return PermManageSuggestions
}

// Standing is what the site knows of a person who wants to suggest something.
type Standing struct {
	Rating  int  // 0 when unrated
	Rated   bool // took part in a rated contest
	Trusted bool // holds the permission to suggest problems, or to review
}

// SuggesterStanding reads the viewer's standing.
func SuggesterStanding(c *gin.Context, profileID uint) (Standing, error) {
	s := Standing{Trusted: HasPerm(c, permSuggest) || HasPerm(c, PermManageSuggestions)}
	var profile models.Profile
	if err := db.DB.Select("id", "rating").First(&profile, profileID).Error; err != nil {
		return s, err
	}
	if profile.Rating != nil {
		s.Rating = *profile.Rating
	}
	var one []uint
	err := db.DB.Model(&models.Rating{}).Where("user_id = ?", profileID).Limit(1).Pluck("id", &one).Error
	s.Rated = len(one) > 0
	return s, err
}

// MaySuggest is the rule for problems and exams.
func (s Standing) MaySuggest() bool {
	return s.Trusted || (s.Rated && s.Rating >= SuggestRating)
}

// NeedsProof reports whether an organization request must carry a proof.
func (s Standing) NeedsProof() bool { return s.Rating < OrganizationRating }

// OrganizationNeedsProof is NeedsProof for somebody who may not be the viewer.
func OrganizationNeedsProof(tx *gorm.DB, profileID uint) (bool, error) {
	var profile models.Profile
	err := tx.Select("id", "rating").Where("id = ?", profileID).Take(&profile).Error
	s := Standing{}
	if profile.Rating != nil {
		s.Rating = *profile.Rating
	}
	return s.NeedsProof(), err
}

// ownsDraft reports whether the viewer suggested the unpublished problem or exam.
func ownsDraft(c *gin.Context, kind string, id uint) bool {
	if !GetAccess(c).IsActive {
		return false
	}
	profileID, ok := CurrentProfileID(c)
	if !ok {
		return false
	}
	var draft models.SuggestionDraft
	err := db.DB.Where("kind = ? AND object_id = ?", kind, id).Limit(1).Find(&draft).Error
	return err == nil && draft.ObjectID != 0 && draft.AuthorID == profileID
}

func isDraft(kind string, id uint) bool {
	var draft models.SuggestionDraft
	return db.DB.Where("kind = ? AND object_id = ?", kind, id).Limit(1).Find(&draft).Error == nil && draft.ObjectID != 0
}

// draftOnlyKey is set on a request that may edit a problem only as the suggester
// of its draft.
const draftOnlyKey = "draft_suggester_only"

// DraftSuggesterOnly reports whether RequireProblemDraftEdit let the request in
// only as the suggester of an unpublished draft. Such a person does not choose
// what runs on the judges, who else works on the problem, or its visibility.
func DraftSuggesterOnly(c *gin.Context) bool { return c.GetBool(draftOnlyKey) }

// LimitedAuthor also holds for an administrator of the problem's organization.
func LimitedAuthor(c *gin.Context) bool { return DraftSuggesterOnly(c) || OrganizationOnly(c) }

// RequireExamEdit aborts unless the viewer may edit exams, or this one as an
// unpublished draft from a suggestion. Handlers check publishing themselves.
func RequireExamEdit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if HasPerm(c, "judge.edit_exam") || HasPerm(c, "judge.publish_exam") {
			c.Next()
			return
		}
		var exam models.Exam
		if err := db.DB.Select("id").Where("id = ? AND is_public = ?", c.Param("id"), false).Limit(1).Find(&exam).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if exam.ID == 0 || !(ownsDraft(c, models.SuggestExam, exam.ID) || (HasPerm(c, PermManageSuggestions) && isDraft(models.SuggestExam, exam.ID))) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		c.Next()
	}
}

// UsersWithPerm lists the auth_user ids of the active users who hold a
// permission, directly, through a group or as a superuser.
func UsersWithPerm(database *gorm.DB, appLabel, codename string) ([]uint, error) {
	var ids []uint
	err := database.Raw(`SELECT u.id FROM auth_user u WHERE u.is_active = ? AND (u.is_superuser = ? OR
		EXISTS (SELECT 1 FROM auth_user_user_permissions up JOIN auth_permission p ON p.id = up.permission_id
			JOIN django_content_type ct ON ct.id = p.content_type_id
			WHERE up.user_id = u.id AND ct.app_label = ? AND p.codename = ?) OR
		EXISTS (SELECT 1 FROM auth_user_groups ug JOIN auth_group_permissions gp ON gp.group_id = ug.group_id
			JOIN auth_permission p ON p.id = gp.permission_id
			JOIN django_content_type ct ON ct.id = p.content_type_id
			WHERE ug.user_id = u.id AND ct.app_label = ? AND p.codename = ?))`,
		true, true, appLabel, codename, appLabel, codename).Scan(&ids).Error
	return ids, err
}
