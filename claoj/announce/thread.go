package announce

import (
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Comment tells the author of the parent of a new comment, and the authors of the
// post that it is on. link is the page of the comment.
func Comment(db *gorm.DB, comment models.Comment, link string) error {
	type recipient struct {
		profileID, subjectID uint
		kind, title, pref    string
	}
	var tell []recipient
	if comment.ParentID != nil {
		var parent models.Comment
		if err := db.Select("id", "author_id", "hidden").First(&parent, *comment.ParentID).Error; err != nil {
			return err
		}
		if !parent.Hidden && parent.AuthorID != comment.AuthorID {
			tell = append(tell, recipient{parent.AuthorID, parent.ID, models.SubjectComment, "commentReply", "web_on_comment_reply"})
		}
	}
	if id, ok := strings.CutPrefix(comment.Page, "b:"); ok {
		var post models.BlogPost
		if err := db.Preload("Authors").Where("id = ?", id).First(&post).Error; err != nil {
			return err
		}
		for _, a := range post.Authors {
			if a.ID != comment.AuthorID {
				tell = append(tell, recipient{a.ID, post.ID, models.SubjectPostComments, "postComment", "web_on_post_comment"})
			}
		}
	}
	replied := uint(0) // who was told as a reply, and so not as a comment on the post
	for _, r := range tell {
		if r.profileID == replied {
			continue
		}
		wants := false
		if err := db.Transaction(func(tx *gorm.DB) error {
			// Two comments at once become one notification.
			var profile models.Profile
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "user_id").Take(&profile, r.profileID).Error; err != nil {
				return err
			}
			var err error
			if wants, err = models.WantsNotification(tx, profile.UserID, r.pref); err != nil || !wants {
				return err
			}
			var unread []uint
			if err := tx.Table("notification_subject s").Joins("JOIN notification n ON n.id = s.notification_id").
				Where("s.user_id = ? AND s.kind = ? AND s.subject_id = ? AND n.`read` = ?", profile.UserID, r.kind, r.subjectID, false).
				Limit(1).Pluck("s.notification_id", &unread).Error; err != nil {
				return err
			}
			if len(unread) > 0 {
				if err := tx.Model(&models.NotificationSubject{}).Where("notification_id = ?", unread[0]).Updates(map[string]any{
					// Of two comments at once, the later one can come first here.
					"first_id": gorm.Expr("CASE WHEN first_id > ? THEN ? ELSE first_id END", comment.ID, comment.ID),
					"last_id":  gorm.Expr("CASE WHEN last_id < ? THEN ? ELSE last_id END", comment.ID, comment.ID),
				}).Error; err != nil {
					return err
				}
				return tx.Model(&models.Notification{}).Where("id = ?", unread[0]).Update("created_at", comment.Time).Error
			}
			// Who, how many and which one comes first is worked out when it is read.
			return models.SaveNotifications(tx, []models.NotificationAbout{{Kind: r.kind, SubjectID: r.subjectID, CommentID: comment.ID,
				Notification: models.TemplatedNotification(profile.UserID, "comment", r.title, nil, link, time.Now())}})
		}); err != nil {
			return err
		}
		if wants && r.kind == models.SubjectComment {
			replied = r.profileID
		}
	}
	return nil
}
