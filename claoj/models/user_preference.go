package models

// UserPreference holds a user's choices that have no column in judge_profile, a
// Django-era table. No row means every default.
type UserPreference struct {
	ProfileID uint `gorm:"primaryKey;autoIncrement:false;column:profile_id"` // judge_profile.id, not auth_user.id
	// Whether to show the themes of Vietnamese occasions on the site in English;
	// in Vietnamese they always show.
	VietnameseOccasions bool `gorm:"column:vietnamese_occasions;not null;default:0"`
}

func (UserPreference) TableName() string { return "user_preference" }
