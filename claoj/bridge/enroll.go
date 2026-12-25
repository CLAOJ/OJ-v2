package bridge

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/gin-gonic/gin"
)

// RegisterHandler is POST /internal/judge/register: a judge that holds the
// enroll key creates its own judge_judge row. It sends Basic auth with its name
// and the key derived from it (jobs.EnrolledJudgeKey). Registering again is a
// no-op, so a disabled judge stays disabled.
func RegisterHandler(c *gin.Context) {
	name, key, _ := c.Request.BasicAuth()
	want, on := jobs.EnrolledJudgeKey(name)
	if !on {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if subtle.ConstantTimeCompare([]byte(want), []byte(key)) != 1 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	// The same limits as the admin judge form.
	if name == "" || name != strings.TrimSpace(name) || utf8.RuneCountInString(name) > 50 {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	find := func() (*models.Judge, error) {
		var rows []models.Judge
		err := db.DB.Where("name = ?", name).Limit(1).Find(&rows).Error
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return &rows[0], nil
	}
	judge, err := find()
	if err == nil && judge == nil {
		// GORM drops zero values and judge_judge.tier has no DB default.
		judge = &models.Judge{Name: name, AuthKey: key, Created: time.Now(), Tier: 1}
		if err = db.DB.Create(judge).Error; err != nil {
			// Lost a race against another start of the same judge?
			if other, ferr := find(); ferr == nil && other != nil {
				judge, err = other, nil
			}
		} else {
			log.Printf("bridge: judge %q registered itself from %s", name, c.ClientIP())
		}
	}
	if err != nil {
		log.Printf("bridge: register %q: %v", name, err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	if subtle.ConstantTimeCompare([]byte(judge.AuthKey), []byte(key)) != 1 {
		c.AbortWithStatus(http.StatusConflict) // the name belongs to a judge with its own key
		return
	}
	c.Status(http.StatusNoContent)
}

// ProblemHandler is GET /internal/judge/problem/:code: the problem's judge
// directory as a tar, for judges without the data mounted. They send the ETag
// of their copy before every grade and get 304 while it is current.
func ProblemHandler(c *gin.Context) {
	judge, ok := authenticateJudge(c.Request)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	code := c.Param("code")
	b, err := problemdata.OpenBundle(code)
	if errors.Is(err, os.ErrNotExist) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("bridge: problem %q for %q: %v", code, judge.Name, err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Header("ETag", b.ETag)
	if c.GetHeader("If-None-Match") == b.ETag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Type", "application/x-tar")
	// A tar cut off between two files reads as a complete one; the judge counts.
	c.Header("X-File-Count", strconv.Itoa(b.Count()))
	if err := b.WriteTar(c.Writer); err != nil {
		log.Printf("bridge: problem %q for %q: %v", code, judge.Name, err)
	}
}
