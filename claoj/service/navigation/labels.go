package navigation

import (
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxTranslation = 40 // as models.NavigationLabel

// labelsOf reads the translations of the entries, all of them without ids.
func labelsOf(tx *gorm.DB, ids ...uint) (map[uint]map[string]string, error) {
	var rows []models.NavigationLabel
	q := tx.Model(&models.NavigationLabel{})
	if len(ids) > 0 {
		q = q.Where("navigation_id IN ?", ids)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uint]map[string]string{}
	for _, r := range rows {
		if out[r.NavigationID] == nil {
			out[r.NavigationID] = map[string]string{}
		}
		out[r.NavigationID][r.Language] = r.Label
	}
	return out, nil
}

// setLabels saves the translations by language; an empty one is removed, and a
// language that is not named stays as it is.
func setLabels(tx *gorm.DB, id uint, labels map[string]string) error {
	for language, label := range labels {
		label = strings.TrimSpace(label)
		if (language != "en" && language != "vi") || utf8.RuneCountInString(label) > maxTranslation {
			return ErrInvalidTranslation
		}
		row := models.NavigationLabel{NavigationID: id, Language: language, Label: label}
		var err error
		if label == "" {
			err = tx.Delete(&row).Error
		} else {
			err = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
		}
		if err != nil {
			return err
		}
	}
	return nil
}
