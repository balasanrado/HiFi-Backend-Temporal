package encounter

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type EncounterActivity struct {
	DB *gorm.DB
}

// 🔹 Minimal read-only / update activity
func (a *EncounterActivity) UpdateEncounterStatusToCompleted(
	ctx context.Context,
	encounterId uint,
) error {

	var encounter EncounterModel

	err := a.DB.Table("encounters").
		Where("encounter_id = ?", encounterId).
		First(&encounter).Error

	if err != nil {
		return err
	}

	// 🔒 Concurrency-safe update
	if encounter.EncounterStatus != "registered" {
		return nil
	}

	err = a.DB.Table("encounters").
		Where(
			"encounter_id = ? AND encounter_status = ?",
			encounterId,
			"registered",
		).
		Update("encounter_status", "completed").Error

	if err != nil {
		return err
	}

	// ✅ OUTPUT (optional, for debug)
	fmt.Println("================================")
	fmt.Println("EncounterID:", encounter.EncounterId)
	fmt.Println("EncounterStatus:", "completed")
	fmt.Println("================================")

	return nil
}
