package models

type SpiceLog struct {
	ID uint `gorm:"primaryKey" json:"id"`
	AgentID uint `gorm:"not null" json:"agent_id"`
	Sector string `gorm:"not null" json:"sector"`
	SpiceKg int `gorm:"not null"`
	SandwormSpotted bool `gorm:"not null"`
}