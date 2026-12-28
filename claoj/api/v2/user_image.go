package v2

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
)

const (
	userImagePageSize = 24
	maxUserImageName  = 100
)

// Every column an uploaded image can be shown from. An image found in one of
// them is never deleted.
var imageColumns = []struct{ table, column string }{
	{"judge_problem", "description"}, {"judge_problem", "summary"}, {"judge_problem", "og_image"},
	{"judge_problemtranslation", "description"},
	{"judge_solution", "content"}, {"judge_solution", "summary"},
	{"judge_comment", "body"}, {"judge_ticketmessage", "body"}, {"judge_ticket", "notes"},
	{"judge_blogpost", "content"}, {"judge_blogpost", "summary"}, {"judge_blogpost", "og_image"},
	{"judge_contest", "description"}, {"judge_contest", "summary"}, {"judge_contest", "og_image"}, {"judge_contest", "logo_override_image"},
	{"judge_contestannouncement", "description"},
	{"judge_contestclarification", "question"}, {"judge_contestclarification", "answer"},
	{"judge_problemclarification", "description"},
	{"judge_organization", "about"}, {"judge_organization", "logo_override_image"},
	{"judge_class", "description"},
	{"judge_profile", "about"},
	{"judge_language", "description"},
	{"judge_license", "text"}, {"judge_license", "icon"},
	{"judge_miscconfig", "value"},
	{"django_flatpage", "content"},
	{"lesson", "content"}, {"lesson_stage", "summary"},
	{"achievement", "icon"},
}

// recordUserImage remembers who uploaded an image. The upload already
// succeeded, so a failure here only leaves it out of the uploader's list.
func recordUserImage(c *gin.Context, url, name string) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		return
	}
	short := []rune(strings.TrimSpace(path.Base(strings.ReplaceAll(strings.ToValidUTF8(name, ""), `\`, "/"))))
	if len(short) > maxUserImageName {
		short = short[:maxUserImageName]
	}
	if err := db.DB.Create(&models.UserImage{ProfileID: profileID, URL: url, Name: string(short)}).Error; err != nil {
		log.Printf("user image: profile %d: %v", profileID, err)
	}
}

// UserImageList - GET /api/user/images?page=: the caller's own uploads, newest
// first, each with the problems (among those the caller can edit) that show it.
func UserImageList(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("login required"))
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	page = max(page, 1)

	var total int64
	var rows []models.UserImage
	mine := db.DB.Model(&models.UserImage{}).Where("profile_id = ?", profileID)
	if err := mine.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := db.DB.Where("profile_id = ?", profileID).Order("id DESC").
		Offset((page - 1) * userImagePageSize).Limit(userImagePageSize).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var problems []struct{ Code, Description string }
	if len(rows) > 0 {
		q := db.DB.Table("judge_problem").Select("code, description").
			Where("description LIKE ? ESCAPE '!'", db.ContainsPattern("media/")).Order("code")
		if err := auth.ScopeEditableProblems(c, q, "judge_problem.id").Scan(&problems).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}

	images := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		usedIn := []string{}
		for _, p := range problems {
			if strings.Contains(p.Description, path.Base(row.URL)) {
				usedIn = append(usedIn, p.Code)
			}
		}
		images = append(images, gin.H{"id": row.ID, "url": row.URL, "name": row.Name, "created_at": row.CreatedAt, "used_in": usedIn})
	}
	c.JSON(http.StatusOK, gin.H{"images": images, "total": total, "page": page, "page_size": userImagePageSize})
}

// UserImageDelete - DELETE /api/user/images/:id: removes one of the caller's
// own images, unless some page still shows it (409).
func UserImageDelete(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("login required"))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusNotFound, apiUserError("image not found"))
		return
	}
	var found []models.UserImage
	if err := db.DB.Where("id = ? AND profile_id = ?", id, profileID).Limit(1).Find(&found).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(found) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("image not found"))
		return
	}
	image := found[0]
	name := path.Base(image.URL)
	if !markdownMediaName.MatchString(name) {
		c.JSON(http.StatusInternalServerError, apiError("unexpected image url "+image.URL))
		return
	}

	// The name is 16 random hex digits, so finding it anywhere means it is in use.
	for _, in := range imageColumns {
		var used int
		err := db.DB.Table(in.table).Select("1").Where(in.column+" LIKE ? ESCAPE '!'", db.ContainsPattern(name)).Limit(1).Scan(&used).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if used != 0 {
			c.JSON(http.StatusConflict, apiUserError("image is still in use"))
			return
		}
	}

	// The file first: if that fails the row stays and the user can try again.
	if strings.HasPrefix(image.URL, "/api/media/") {
		err = os.Remove(filepath.Join(markdownMediaDir, name))
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	} else {
		err = storage.Delete(c.Request.Context(), storage.Public, purposeImage.prefix+name)
	}
	if err != nil {
		log.Printf("user image: delete %s: %v", name, err)
		c.JSON(http.StatusBadGateway, apiUserError("failed to delete image"))
		return
	}
	if err := db.DB.Delete(&image).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "image deleted"})
}
