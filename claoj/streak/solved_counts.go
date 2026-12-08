package streak

import (
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// SolvedCounts returns, per day in the profile's timezone ("2006-01-02"), how
// many currently public problems got their first AC that day: the days the
// streak counts, for the streak calendar.
func SolvedCounts(db *gorm.DB, profileID uint) (map[string]int, error) {
	var profile models.Profile
	if err := db.Select("id", "timezone").First(&profile, profileID).Error; err != nil {
		return nil, err
	}
	loc := time.UTC
	if l, err := time.LoadLocation(profile.Timezone); err == nil {
		loc = l
	}
	problems, err := loadProblemDays(db, profileID, loc)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, p := range problems {
		if p.FirstSolve != nil {
			counts[p.FirstSolve.Time().Format("2006-01-02")]++
		}
	}
	return counts, nil
}
