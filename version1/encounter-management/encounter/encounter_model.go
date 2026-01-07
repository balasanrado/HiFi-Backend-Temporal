package encounter

import (
	"time"
)

type EncounterModel struct {
	EncounterId     uint      `gorm:"column:encounter_id"`
	EncounterStatus string    `gorm:"column:encounter_status"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}
