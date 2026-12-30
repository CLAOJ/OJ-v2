package announce

import (
	"fmt"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Ratings is what people saw before a contest was rated.
type Ratings struct {
	contest models.Contest
	all     []uint // the contests that are calculated
	shown   map[uint]ratedPerson
	places  map[uint]int
	rated   map[uint]bool
}

type ratedPerson struct {
	ID, UserID uint
	Rating     *int
}

// BeforeRating reads what is shown before contests are rated: contest itself, and all
// that are calculated with it. Call it in the transaction that changes the ratings.
func BeforeRating(tx *gorm.DB, contest models.Contest, all []uint) (*Ratings, error) {
	r := &Ratings{contest: contest, all: all}
	return r, r.read(tx)
}

func (r *Ratings) read(tx *gorm.DB) error {
	r.shown, r.places, r.rated = map[uint]ratedPerson{}, map[uint]int{}, map[uint]bool{}
	var people []ratedPerson
	if err := tx.Table("judge_profile p").Select("p.id, p.user_id, p.rating").
		Joins("JOIN (SELECT user_id FROM judge_contestparticipation WHERE contest_id IN ? AND virtual = 0 UNION SELECT user_id FROM judge_rating WHERE contest_id IN ?) t ON t.user_id = p.id", r.all, r.all).
		Scan(&people).Error; err != nil {
		return err
	}
	for _, p := range people {
		r.shown[p.ID] = p
	}
	var rows []models.Rating
	if err := tx.Select("user_id", "contest_id", "rank").Where("contest_id IN ?", r.all).Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		r.rated[row.UserID] = true
		if row.ContestID == r.contest.ID {
			r.places[row.UserID] = row.Rank
		}
	}
	return nil
}

// Tell stores a notification for everyone who is rated in the contest for the first
// time, and for whose rating or place is another one than before.
func (r *Ratings) Tell(tx *gorm.DB, now time.Time) error {
	after := &Ratings{contest: r.contest, all: r.all}
	if err := after.read(tx); err != nil {
		return err
	}
	willing := map[uint]bool{}
	var list []person
	if err := people(tx, "web_on_rating").Where("p.id IN (SELECT user_id FROM judge_contestparticipation WHERE contest_id IN ? AND virtual = 0)", r.all).Scan(&list).Error; err != nil {
		return err
	}
	for _, p := range list {
		willing[p.ID] = true
	}
	var rows []models.NotificationAbout
	for id, p := range after.shown {
		if !willing[id] || !r.rated[id] && !after.rated[id] {
			continue // not rated here: they only lose rating with time
		}
		old, is := r.shown[id].Rating, p.Rating
		place, isRated := after.places[id]
		oldPlace, before := r.places[id]
		params := map[string]any{"name": r.contest.Name, "place": strconv.Itoa(place)}
		key := "ratingCorrected"
		switch {
		case isRated && !before:
			key = "ratingChanged"
			if old == nil {
				key = "ratingFirst"
			}
		case same(old, is) && place == oldPlace:
			continue
		case is == nil:
			key = "ratingRemoved"
		}
		if old != nil {
			params["old"] = strconv.Itoa(*old)
		} else {
			params["old"] = "–"
		}
		if is != nil {
			params["new"] = strconv.Itoa(*is)
			if old != nil {
				params["change"] = fmt.Sprintf("%+d", *is-*old)
			}
		}
		rows = append(rows, models.NotificationAbout{Kind: models.SubjectContest, SubjectID: r.contest.ID,
			Notification: models.TemplatedNotification(p.UserID, "contest", key, params, "/contest/"+r.contest.Key+"/rank", now)})
	}
	return models.SaveNotifications(tx, rows)
}

func same(a, b *int) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
