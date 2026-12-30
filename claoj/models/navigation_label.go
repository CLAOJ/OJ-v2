package models

// NavigationLabel is the name of a navigation bar in one language of the site.
// Without one, the label of the navigation bar itself is shown.
type NavigationLabel struct {
	NavigationID uint   `gorm:"primaryKey;autoIncrement:false;column:navigation_id"`
	Language     string `gorm:"primaryKey;column:language;size:7"`
	Label        string `gorm:"column:label;size:40;not null"`
}

func (NavigationLabel) TableName() string { return "navigation_label" }
