package models



type Agent struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Codename string `gorm:"not null;unique" json:"codename"`
	House string `gorm:"not null" json:"house"`
	PasswordHash string `gorm:"not null" json:"-"`
}

