package v2

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// Comments are only readable where the page they hang off is readable
// (audit finding comment-readers-skip-page-visibility).
func TestCommentReaders_SkipInvisiblePages(t *testing.T) {
	setupVisibilityDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Comment{}, &models.Solution{}, &models.BlogPost{}, &models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{}))
	u := models.AuthUser{Username: "w", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)

	now := time.Now()
	pub := models.Problem{Code: "pub", Name: "P", IsPublic: true}
	hid := models.Problem{Code: "hid", Name: "H"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&pub).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&hid).Error)
	past := now.Add(-time.Hour)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Solution{ProblemID: pub.ID, IsPublic: false, PublishOn: &past, Content: "x"}).Error)
	ct := models.Contest{Key: "hc", Name: "C", StartTime: now, EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
	blogPub := models.BlogPost{Title: "a", Slug: "a", Content: "a", Visible: true, PublishOn: past}
	blogHid := models.BlogPost{Title: "b", Slug: "b", Content: "b", Visible: false, PublishOn: past}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&blogPub).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&blogHid).Error)

	require.NoError(t, db.DB.Create(&models.LessonCourse{ID: models.FirstCourseID, Slug: "main", Title: "Main", IsPublic: true}).Error)
	require.NoError(t, db.DB.Create(&models.LessonStage{ID: 1, Title: "One"}).Error)
	lessonPub := models.Lesson{StageID: 1, Slug: "bfs", Title: "BFS", IsPublic: true}
	lessonHid := models.Lesson{StageID: 1, Slug: "draft", Title: "D"}
	require.NoError(t, db.DB.Create(&lessonPub).Error)
	require.NoError(t, db.DB.Create(&lessonHid).Error)

	pages := []string{models.LessonCommentPage(lessonPub.ID), models.LessonCommentPage(lessonHid.ID), "p:pub", "p:hid", "s:pub", "c:hc", "b:" + itoa(blogPub.ID), "b:" + itoa(blogHid.ID)}
	for i, pg := range pages {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Comment{
			AuthorID: p.ID, Time: now.Add(time.Duration(i) * time.Second), Page: pg, Body: "body " + pg,
		}).Error)
	}

	r := gin.New()
	r.GET("/comments", CommentList)
	r.GET("/feed", CommentFeedRSS)

	var body struct {
		Results []struct{ Page string } `json:"data"`
	}
	for _, pg := range pages {
		w := getAnon(r, "/comments?page="+pg)
		require.Equal(t, 200, w.Code)
		body.Results = nil
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		visible := pg == "p:pub" || pg == pages[0] || pg == "b:"+itoa(blogPub.ID)
		require.Equal(t, visible, len(body.Results) == 1, "comments on %s", pg)
	}

	feed := getAnon(r, "/feed").Body.String()
	require.Contains(t, feed, "body p:pub")
	require.Contains(t, feed, "/learn/bfs#comment-")
	for _, pg := range []string{pages[1], "p:hid", "s:pub", "c:hc", "b:" + itoa(blogHid.ID)} {
		require.NotContains(t, feed, "body "+pg)
	}
}

func TestStripHTML(t *testing.T) {
	for in, want := range map[string]string{
		"<p>a</p><script>x</script>":  " a  x ",
		"if (a < b) c > d; e":         "if (a &lt; b) c > d; e",
		"<<b>script>alert(1)<</b>/x>": "&lt; script>alert(1)&lt; /x>",
		"<img src=x onerror=alert(1)": "&lt;img src=x onerror=alert(1)",
	} {
		require.Equal(t, want, stripHTML(in))
	}
}
