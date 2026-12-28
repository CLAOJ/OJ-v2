package contribution

import (
	"errors"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// VoteOnPost records voterID's vote (1 or -1) on a blog post: the same vote
// again takes it back, the other one replaces it. It returns the post's authors.
func VoteOnPost(database *gorm.DB, postID, voterID uint, delta int) (authors []uint, err error) {
	err = db.InTx(database, func(tx *gorm.DB) error {
		authors = nil
		var post models.BlogPost
		// Locked first: a vote's foreign key takes a shared lock on the post, and
		// two voters holding one each would deadlock on the score.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&post, postID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("blog post not found")
			}
			return err
		}
		if err := tx.Table("judge_blogpost_authors").Where("blogpost_id = ?", post.ID).
			Pluck("profile_id", &authors).Error; err != nil {
			return err
		}
		for _, id := range authors {
			if id == voterID {
				return errors.New("you cannot vote for your own blog post")
			}
		}

		var vote models.BlogVote
		if err := tx.Where("blog_id = ? AND voter_id = ?", post.ID, voterID).Limit(1).Find(&vote).Error; err != nil {
			return err
		}
		change := delta
		switch {
		case vote.ID == 0:
			err = tx.Create(&models.BlogVote{BlogID: post.ID, VoterID: voterID, Score: delta}).Error
		case vote.Score == delta:
			change = -delta
			err = tx.Delete(&vote).Error
		default:
			change = delta - vote.Score
			err = tx.Model(&vote).Update("score", delta).Error
		}
		if err != nil {
			return err
		}
		return tx.Model(&post).UpdateColumn("score", gorm.Expr("score + ?", change)).Error
	})
	return authors, err
}
